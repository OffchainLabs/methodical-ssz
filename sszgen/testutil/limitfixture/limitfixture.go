package limitfixture

import bitfield "github.com/OffchainLabs/go-bitfield"

type Limits struct {
	Zero     []uint64 `ssz-max:"0"`
	ZeroVar  [][]byte `ssz-max:"0,8"`
	Four     []uint64 `ssz-max:"4"`
	None     []uint64 `ssz-max:"0"`
	Bits     bitfield.Bitlist
	BitsZero bitfield.Bitlist `ssz-max:"0"`
	Bytes    []byte           `ssz-max:"8"`
}
