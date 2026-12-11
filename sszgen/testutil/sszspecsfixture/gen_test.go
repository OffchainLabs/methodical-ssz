package sszspecsfixture

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/OffchainLabs/methodical-ssz/sszgen"
	"github.com/OffchainLabs/methodical-ssz/sszgen/config"
	"github.com/OffchainLabs/methodical-ssz/sszgen/render"
	gentypes "github.com/OffchainLabs/methodical-ssz/sszgen/types"
)

var update = flag.Bool("update", false, "rewrite the generated files")

const specVersion = "0.2.0"

// The generator needs an ssz-max tag to parse a progressive list, and also checks it on decode.
const placeholderLimit = 1 << 20

var goBitvectors = []int{4, 8, 16, 32, 64, 128, 256, 512, 1024}

type descriptor struct {
	Kind         string      `json:"kind"`
	Length       int         `json:"length"`
	Limit        *int        `json:"limit"`
	ElementType  *descriptor `json:"elementType"`
	Fields       []namedType `json:"fields"`
	ActiveFields []int       `json:"activeFields"`
}

type namedType struct {
	Name string     `json:"name"`
	Type descriptor `json:"type"`
}

type dim struct {
	list bool
	n    int
}

type shape struct {
	goType string
	dims   []dim
	config string
}

type goField struct {
	name, goType, tag, config string
}

type goStruct struct {
	name     string
	fields   []goField
	inactive []int
	progress bool
}

type generator struct {
	structs []goStruct
	names   map[string]bool
}

var errUnsupported = errors.New("unsupported")

func unsupported(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errUnsupported}, args...)...)
}

func goName(s string) string {
	var b strings.Builder
	for _, p := range strings.Split(s, "_") {
		if p != "" {
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

func (g *generator) uniqueName(base string) string {
	name := base
	for i := 2; g.names[name]; i++ {
		name = fmt.Sprintf("%s%d", base, i)
	}
	g.names[name] = true
	return name
}

func (g *generator) shape(t *descriptor, hint string, fieldLevel, nested bool) (shape, error) {
	switch t.Kind {
	case "Boolean":
		return shape{goType: "bool"}, nil
	case "Byte":
		return shape{goType: "byte"}, nil
	case "Uint8", "Uint16", "Uint32", "Uint64":
		return shape{goType: strings.ToLower(t.Kind)}, nil
	case "Uint256":
		return shape{goType: "uint256.Int"}, nil
	case "Uint128":
		return shape{}, unsupported("the generator has no uint128 type")
	case "CompatibleUnion":
		return shape{}, unsupported("the generator has no CompatibleUnion type")
	case "ByteVector":
		return shape{goType: "[]byte", dims: []dim{{false, t.Length}}}, nil
	case "ByteList":
		return shape{goType: "[]byte", dims: []dim{{true, *t.Limit}}}, nil
	case "BitVector":
		bytesLen := (t.Length + 7) / 8
		if fieldLevel && slices.Contains(goBitvectors, t.Length) {
			return shape{goType: "bitfield.Bitvector" + strconv.Itoa(t.Length), dims: []dim{{false, bytesLen}}}, nil
		}
		return shape{goType: "[]byte", dims: []dim{{false, bytesLen}}}, nil
	case "BitList":
		if !fieldLevel {
			return shape{}, unsupported("a bitlist element has no Go type")
		}
		return shape{goType: "bitfield.Bitlist", dims: []dim{{true, *t.Limit}}}, nil
	case "ProgressiveBitList":
		if !fieldLevel {
			return shape{}, unsupported("a progressive bitlist element has no Go type")
		}
		s := shape{goType: "bitfield.Bitlist", config: `{type: "ProgressiveBitlist"}`}
		if t.Limit != nil {
			s.dims = []dim{{true, *t.Limit}}
		} else if nested {
			// A nested type's field config is not applied, so an untagged field fails to parse.
			s.dims = []dim{{true, placeholderLimit}}
		}
		return s, nil
	case "Vector", "List", "ProgressiveList":
		elem, err := g.shape(t.ElementType, hint+"Elem", false, nested)
		if err != nil {
			return shape{}, err
		}
		d := dim{list: t.Kind != "Vector", n: t.Length}
		if t.Kind == "List" {
			d.n = *t.Limit
		}
		s := shape{goType: "[]" + elem.goType, dims: append([]dim{d}, elem.dims...)}
		if t.Kind != "ProgressiveList" {
			if elem.config != "" {
				return shape{}, unsupported("a progressive element in a %s has no config", t.Kind)
			}
			return s, nil
		}
		s.dims[0].n = placeholderLimit
		if t.Limit != nil {
			s.dims[0].n = *t.Limit
		}
		switch {
		case elem.goType == "byte" || elem.goType == "uint8":
			s.config = `{type: "ProgressiveByteList"}`
		case elem.config != "":
			s.config = `{type: "ProgressiveList", element: ` + elem.config + `}`
		default:
			s.config = `{type: "ProgressiveList"}`
		}
		return s, nil
	case "Container", "ProgressiveContainer":
		name, err := g.addStruct(t, hint, true)
		if err != nil {
			return shape{}, err
		}
		return shape{goType: "*" + name}, nil
	}
	return shape{}, unsupported("unknown kind %s", t.Kind)
}

func tag(dims []dim) string {
	if len(dims) == 0 {
		return ""
	}
	var sizes, maxes []string
	hasVector, hasList := false, false
	for _, d := range dims {
		n := strconv.Itoa(d.n)
		if d.list {
			hasList = true
			sizes, maxes = append(sizes, "?"), append(maxes, n)
		} else {
			hasVector = true
			sizes, maxes = append(sizes, n), append(maxes, "?")
		}
	}
	if !hasVector {
		return fmt.Sprintf("`ssz-max:%q`", strings.Join(maxes, ","))
	}
	if !hasList {
		return fmt.Sprintf("`ssz-size:%q`", strings.Join(sizes, ","))
	}
	return fmt.Sprintf("`ssz-size:%q ssz-max:%q`", strings.Join(sizes, ","), strings.Join(maxes, ","))
}

func (g *generator) addStruct(t *descriptor, base string, nested bool) (string, error) {
	name := g.uniqueName(base)
	s := goStruct{name: name, progress: t.Kind == "ProgressiveContainer"}
	if s.progress {
		active := 0
		for i, a := range t.ActiveFields {
			if a == 0 {
				s.inactive = append(s.inactive, i)
			} else {
				active++
			}
		}
		if active != len(t.Fields) {
			return "", unsupported("active fields do not match the field count")
		}
	}
	for _, f := range t.Fields {
		fn := goName(f.Name)
		sh, err := g.shape(&f.Type, name+fn, true, nested)
		if err != nil {
			return "", err
		}
		s.fields = append(s.fields, goField{name: fn, goType: sh.goType, tag: tag(sh.dims), config: sh.config})
	}
	g.structs = append(g.structs, s)
	return name, nil
}

func variableSize(t *descriptor) bool {
	switch t.Kind {
	case "List", "ByteList", "BitList", "ProgressiveList", "ProgressiveBitList", "CompatibleUnion":
		return true
	case "Vector":
		return variableSize(t.ElementType)
	case "Container", "ProgressiveContainer":
		for _, f := range t.Fields {
			if variableSize(&f.Type) {
				return true
			}
		}
	}
	return false
}

type vectorFile struct {
	TypeName       string     `json:"typeName"`
	TypeDescriptor descriptor `json:"typeDescriptor"`
	Serialized     string     `json:"serialized"`
	Valid          bool       `json:"valid"`
	Root           string     `json:"root"`
}

func readVectors(dir string) (map[string]string, map[string]vectorFile, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*", "*", "*.json"))
	if err != nil {
		return nil, nil, err
	}
	if len(paths) == 0 {
		return nil, nil, os.ErrNotExist
	}
	rel := make(map[string]string)
	vectors := make(map[string]vectorFile)
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, nil, err
		}
		var v vectorFile
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", p, err)
		}
		r, _ := filepath.Rel(dir, p)
		rel[r] = v.TypeName
		vectors[r] = v
	}
	return rel, vectors, nil
}

func generate(vectors map[string]vectorFile) (types, cfg []byte, err error) {
	byName := make(map[string]descriptor)
	for _, v := range vectors {
		byName[v.TypeName] = v.TypeDescriptor
	}
	names := make([]string, 0, len(byName))
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	g := &generator{names: make(map[string]bool)}
	for _, n := range names {
		g.names[n] = true
	}
	var reg, skip bytes.Buffer
	for _, n := range names {
		t := byName[n]
		top := t
		if t.Kind != "Container" && t.Kind != "ProgressiveContainer" {
			top = descriptor{Kind: "Container", Fields: []namedType{{Name: "a", Type: t}}}
		}
		saved := len(g.structs)
		delete(g.names, n)
		_, err := g.addStruct(&top, n, false)
		if errors.Is(err, errUnsupported) {
			g.structs = g.structs[:saved]
			fmt.Fprintf(&skip, "\t%q: %q,\n", n, strings.TrimPrefix(err.Error(), errUnsupported.Error()+": "))
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		wrapped := top.Kind != t.Kind && variableSize(&t)
		fmt.Fprintf(&reg, "\t%q: {func() any { return new(%s) }, %v},\n", n, n, wrapped)
	}
	sort.Slice(g.structs, func(i, j int) bool { return g.structs[i].name < g.structs[j].name })

	var src, yml bytes.Buffer
	fmt.Fprintf(&src, "var registry = map[string]struct {\n\tnew     func() any\n\twrapped bool\n}{\n%s}\n\n", reg.String())
	fmt.Fprintf(&src, "var unsupportedTypes = map[string]string{\n%s}\n\n", skip.String())
	yml.WriteString("package: github.com/OffchainLabs/methodical-ssz/sszgen/testutil/sszspecsfixture\ntypes:\n")
	for _, s := range g.structs {
		fmt.Fprintf(&src, "type %s struct {\n", s.name)
		fmt.Fprintf(&yml, "  - name: %s\n", s.name)
		if s.progress {
			if len(s.inactive) == 0 {
				yml.WriteString("    progressive: {}\n")
			} else {
				ints := make([]string, len(s.inactive))
				for i, v := range s.inactive {
					ints[i] = strconv.Itoa(v)
				}
				fmt.Fprintf(&yml, "    progressive: {inactive_indices: [%s]}\n", strings.Join(ints, ", "))
			}
		}
		header := false
		for _, f := range s.fields {
			fmt.Fprintf(&src, "\t%s %s %s\n", f.name, f.goType, f.tag)
			if f.config != "" {
				if !header {
					yml.WriteString("    fields:\n")
					header = true
				}
				fmt.Fprintf(&yml, "      %s: %s\n", f.name, f.config)
			}
		}
		src.WriteString("}\n\n")
	}
	head := "// Package sszspecsfixture holds Go types built from the ethereum/ssz-specs vector type descriptors.\npackage sszspecsfixture\n\nimport (\n"
	for _, imp := range [][2]string{{"bitfield.", "github.com/OffchainLabs/go-bitfield"}, {"uint256.", "github.com/holiman/uint256"}} {
		if bytes.Contains(src.Bytes(), []byte(imp[0])) {
			head += fmt.Sprintf("\t%q\n", imp[1])
		}
	}
	types, err = format.Source(append([]byte(head+")\n\n"), src.Bytes()...))
	return types, yml.Bytes(), err
}

func checkSpecVersion(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(vectorDir(), "..", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		SpecVersion string `json:"specVersion"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m.SpecVersion != specVersion {
		t.Fatalf("vectors are ssz-specs %s, but specVersion is %s: update specVersion, then run TestTypesAreCurrent and TestGeneratedCodeIsCurrent with -update", m.SpecVersion, specVersion)
	}
}

func vectorDir() string {
	if d := os.Getenv("SSZ_SPECS_DIR"); d != "" {
		return d
	}
	return "../../../ssz-specs-fixtures/fixtures/ssz"
}

func TestTypesAreCurrent(t *testing.T) {
	_, vectors, err := readVectors(vectorDir())
	if err != nil {
		t.Skipf("no ssz-specs vectors (fetch them as the CI test job does, or set SSZ_SPECS_DIR): %v", err)
	}
	checkSpecVersion(t)
	types, cfg, err := generate(vectors)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"types.go": types, "sszspecsfixture.yaml": cfg}
	if *update {
		files["sszspecsfixture.ssz.go"] = []byte("package sszspecsfixture\n")
		for name, b := range files {
			if err := os.WriteFile(name, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		t.Log("now run: go test ./sszgen/testutil/sszspecsfixture -run TestGeneratedCodeIsCurrent -update")
		return
	}
	for name, want := range files {
		got, err := os.ReadFile(name)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s is stale: run go test ./sszgen/testutil/sszspecsfixture -run TestTypesAreCurrent -update", name)
		}
	}
}

func TestGeneratedCodeIsCurrent(t *testing.T) {
	got, err := generateCode("sszspecsfixture.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile("sszspecsfixture.ssz.go", got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("sszspecsfixture.ssz.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("sszspecsfixture.ssz.go is stale: run go test ./sszgen/testutil/sszspecsfixture -run TestGeneratedCodeIsCurrent -update")
	}
}

func generateCode(cfgPath string) ([]byte, error) {
	cfg, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}
	gc, err := config.ParseGeneratorConfig(cfg)
	if err != nil {
		return nil, err
	}
	ps, err := sszgen.NewGoPathScoper(gc.Package, gc)
	if err != nil {
		return nil, err
	}
	defs, err := sszgen.TypeDefs(ps, gc.TypeNames()...)
	if err != nil {
		return nil, err
	}
	vrs := make([]gentypes.ValRep, 0, len(defs))
	for _, d := range defs {
		vr, err := sszgen.ParseTypeDef(d)
		if err != nil {
			return nil, err
		}
		vrs = append(vrs, vr)
	}
	return render.Render(gc.Package, "", vrs)
}
