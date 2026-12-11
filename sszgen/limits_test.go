package sszgen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OffchainLabs/methodical-ssz/sszgen/config"
	"github.com/OffchainLabs/methodical-ssz/sszgen/render"
	gentypes "github.com/OffchainLabs/methodical-ssz/sszgen/types"
)

const limitFixturePkg = "github.com/OffchainLabs/methodical-ssz/sszgen/testutil/limitfixture"

func limitsFields() map[string]config.FieldConfig {
	return map[string]config.FieldConfig{
		"Zero":     {Type: config.FieldTypeProgressiveList},
		"ZeroVar":  {Type: config.FieldTypeProgressiveList},
		"Four":     {Type: config.FieldTypeProgressiveList},
		"None":     {Type: config.FieldTypeProgressiveList, Unbounded: true},
		"Bits":     {Type: config.FieldTypeProgressiveBitlist},
		"BitsZero": {Type: config.FieldTypeProgressiveBitlist},
		"Bytes":    {Type: config.FieldTypeProgressiveList},
	}
}

func parseLimitsWith(fields map[string]config.FieldConfig) (gentypes.ValRep, error) {
	gc := &config.GeneratorConfig{
		Package: limitFixturePkg,
		Types:   []config.TypeConfig{{Name: "Limits", Fields: fields}},
	}
	gc.TypeMap = map[string]config.TypeConfig{gc.Types[0].Name: gc.Types[0]}
	ps, err := NewGoPathScoper(limitFixturePkg, gc)
	if err != nil {
		return nil, err
	}
	defs, err := TypeDefs(ps, "Limits")
	if err != nil {
		return nil, err
	}
	return ParseTypeDef(defs[0])
}

func parseLimits(t *testing.T) *gentypes.ValueContainer {
	t.Helper()
	rep, err := parseLimitsWith(limitsFields())
	if err != nil {
		t.Fatal(err)
	}
	return rep.(*gentypes.ValueContainer)
}

func TestUnboundedRequiresProgressiveList(t *testing.T) {
	for _, tc := range []struct {
		field, typ, want string
	}{
		{"Bits", "", "unbounded is only valid on a ProgressiveList"},
		{"Bits", config.FieldTypeProgressiveBitlist, "unbounded is only valid on a ProgressiveList"},
		{"Bits", config.FieldTypeProgressiveByteList, "unbounded is only valid on a ProgressiveList"},
		{"Bytes", config.FieldTypeProgressiveList, "unbounded is not valid on a list of bytes"},
	} {
		fields := limitsFields()
		fields[tc.field] = config.FieldConfig{Type: tc.typ, Unbounded: true}
		if _, err := parseLimitsWith(fields); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s type %q: want error %q, got %v", tc.field, tc.typ, tc.want, err)
		}
	}
	elem := &config.FieldConfig{Type: config.FieldTypeProgressiveList, Unbounded: true}
	got, err := applyElementConfig("f", &gentypes.ValueList{ElementValue: &gentypes.ValueUint{Size: 64}}, elem)
	if err != nil || !got.(*gentypes.ValueList).Unbounded {
		t.Errorf("element ProgressiveList unbounded: got %v, %v", got, err)
	}
	if _, err := applyElementConfig("f", &gentypes.ValueList{ElementValue: &gentypes.ValueByte{Name: "byte"}}, elem); err == nil || !strings.Contains(err.Error(), "element unbounded is not valid on a list of bytes") {
		t.Errorf("element ProgressiveList of bytes unbounded: want error, got %v", err)
	}
	elem.Type = config.FieldTypeProgressiveByteList
	if _, err := applyElementConfig("f", &gentypes.ValueList{ElementValue: &gentypes.ValueByte{Name: "byte"}}, elem); err == nil || !strings.Contains(err.Error(), "element unbounded is only valid on a ProgressiveList") {
		t.Errorf("element ProgressiveByteList unbounded: want error, got %v", err)
	}
}

const limitsDecodeTest = `package limitfixture

import (
	"strings"
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/OffchainLabs/methodical-ssz/ssz"
)

func TestDecodeLimits(t *testing.T) {
	tooBig := ssz.ErrListTooBig.Error()
	empty, one := bitfield.NewBitlist(0), bitfield.NewBitlist(1)
	for _, tc := range []struct {
		name string
		v    Limits
		want string
	}{
		{"empty lists", Limits{Bits: one, BitsZero: empty}, ""},
		{"limit 0 fixed, one element", Limits{Zero: []uint64{1}, Bits: one, BitsZero: empty}, tooBig},
		{"limit 0 variable, one element", Limits{ZeroVar: [][]byte{{1}}, Bits: one, BitsZero: empty}, tooBig},
		{"limit 4, four elements", Limits{Four: make([]uint64, 4), Bits: one, BitsZero: empty}, ""},
		{"limit 4, five elements", Limits{Four: make([]uint64, 5), Bits: one, BitsZero: empty}, tooBig},
		{"unbounded, large list", Limits{None: make([]uint64, 1<<16), Bits: one, BitsZero: empty}, ""},
		{"no limit, large bitlist", Limits{Bits: bitfield.NewBitlist(1 << 16), BitsZero: empty}, ""},
		{"bitlist limit 0, one bit", Limits{Bits: one, BitsZero: one}, "BitsZero: too many bits"},
	} {
		enc, err := tc.v.MarshalSSZ()
		if err != nil {
			t.Fatalf("%s: marshal: %v", tc.name, err)
		}
		err = new(Limits).UnmarshalSSZ(enc)
		if (tc.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: unmarshal error %v, want %q", tc.name, err, tc.want)
		}
	}
}
`

func TestProgressiveListLimitsDecode(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go test on generated code")
	}
	got, err := render.Render(limitFixturePkg, "", []gentypes.ValRep{parseLimits(t)})
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("testutil/limitfixture/limitfixture.go")
	if err != nil {
		t.Fatal(err)
	}
	// generated/ is gitignored and inside the module, so imports resolve
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(repoRoot, "generated", "limitfixture")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(outDir)
	for name, b := range map[string][]byte{
		"limitfixture.go":      src,
		"limitfixture.ssz.go":  got,
		"limitfixture_test.go": []byte(limitsDecodeTest),
	} {
		if err := os.WriteFile(filepath.Join(outDir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "./generated/limitfixture/")
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated decode test failed: %v\n%s", err, out)
	}
}
