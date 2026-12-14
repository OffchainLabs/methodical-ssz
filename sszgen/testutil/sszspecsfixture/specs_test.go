package sszspecsfixture

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var wrapperOffset = []byte{4, 0, 0, 0}

const (
	bitvectorPadding     = "a bitvector type has no bit length, so set padding bits decode"
	byteListLimit        = "the decoder does not check ssz-max on a byte list"
	bitlistEncodeLimit   = "the encoder compares the bitlist byte length with the limit in bits"
	progressiveLimitZero = "ssz-max:\"0\" on a progressive list means no limit"
)

var knownFailures = map[string]string{
	"bit_list/valid/zero_capacity-bitlist0-delimiter_only.json":                        bitlistEncodeLimit,
	"bit_vector/invalid/bitvector12-invalid-padding_bit_set.json":                      bitvectorPadding,
	"bit_vector/invalid/bitvector4-invalid-padding_bit_set.json":                       bitvectorPadding,
	"bit_vector/invalid/padding-bitvector12-invalid-all_padding_bits.json":             bitvectorPadding,
	"bit_vector/invalid/padding-bitvector4-invalid-all_padding_bits.json":              bitvectorPadding,
	"bit_vector/invalid/padding-bitvector4-invalid-highest_padding_bit.json":           bitvectorPadding,
	"bit_vector/invalid/padding-bitvector7-invalid-only_padding_bit.json":              bitvectorPadding,
	"bit_vector/invalid/padding-bitvector9-invalid-all_padding_bits.json":              bitvectorPadding,
	"bit_vector/invalid/padding-bitvector9-invalid-highest_padding_bit.json":           bitvectorPadding,
	"byte_list/invalid/byte_list33-invalid-over_limit.json":                            byteListLimit,
	"byte_list/invalid/bytelist4-invalid-over_limit.json":                              byteListLimit,
	"container/invalid/padding-tagged_bits-invalid-element_highest_padding_bit.json":   bitvectorPadding,
	"progressive_list/invalid/progressive_limit-uint64_list0-invalid-one_element.json": progressiveLimitZero,
}

func TestSSZSpecs(t *testing.T) {
	_, vectors, err := readVectors(vectorDir())
	if err != nil {
		t.Skipf("no ssz-specs vectors (fetch them as the CI test job does, or set SSZ_SPECS_DIR): %v", err)
	}
	checkSpecVersion(t)
	paths := make([]string, 0, len(vectors))
	for p := range vectors {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		v := vectors[p]
		t.Run(strings.TrimSuffix(filepath.ToSlash(p), ".json"), func(t *testing.T) {
			if reason, ok := unsupportedTypes[v.TypeName]; ok {
				t.Skip(reason)
			}
			entry, ok := registry[v.TypeName]
			if !ok {
				t.Fatalf("no Go type for %s: run TestTypesAreCurrent with -update", v.TypeName)
			}
			ser, err := hex.DecodeString(strings.TrimPrefix(v.Serialized, "0x"))
			if err != nil {
				t.Fatal(err)
			}
			if entry.wrapped {
				ser = append(append([]byte{}, wrapperOffset...), ser...)
			}
			err = check(entry.new().(object), ser, v.Valid, v.Root)
			if cause, known := knownFailures[filepath.ToSlash(p)]; known {
				if err == nil {
					t.Fatalf("known failure now passes, remove it from knownFailures: %s", cause)
				}
				t.Logf("known failure (%s): %v", cause, err)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

type object interface {
	SizeSSZ() int
	MarshalSSZ() ([]byte, error)
	UnmarshalSSZ([]byte) error
	HashTreeRoot() ([32]byte, error)
}

func check(obj object, ser []byte, valid bool, root string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	uerr := obj.UnmarshalSSZ(ser)
	if !valid {
		if uerr == nil {
			return fmt.Errorf("invalid input decoded without error")
		}
		return nil
	}
	if uerr != nil {
		return fmt.Errorf("decode: %w", uerr)
	}
	enc, err := obj.MarshalSSZ()
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	if !bytes.Equal(enc, ser) {
		return fmt.Errorf("encode: got %x, want %x", enc, ser)
	}
	if size := obj.SizeSSZ(); size != len(ser) {
		return fmt.Errorf("size: got %d, want %d", size, len(ser))
	}
	got, err := obj.HashTreeRoot()
	if err != nil {
		return fmt.Errorf("hash tree root: %w", err)
	}
	if g := "0x" + hex.EncodeToString(got[:]); g != root {
		return fmt.Errorf("root: got %s, want %s", g, root)
	}
	return nil
}
