package sszspecsfixture

import (
	binary "encoding/binary"
	"fmt"
	go_bitfield "github.com/OffchainLabs/go-bitfield"
	ssz "github.com/OffchainLabs/methodical-ssz/ssz"
	uint256 "github.com/holiman/uint256"
)

func (c *BitsStruct) SizeSSZ() int {
	size := 11
	size += len(c.HeadBits)
	size += len(c.TailBits)
	return size
}

func (c *BitsStruct) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BitsStruct) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 11

	// Field 0: HeadBits
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.HeadBits)

	// Field 1: Pair
	if len(c.Pair) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.Pair...)

	// Field 2: Single
	if len(c.Single) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.Single...)

	// Field 3: TailBits
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.TailBits)

	// Field 4: Octet
	if len([]byte(c.Octet)) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, []byte(c.Octet)...)

	// Field 0: HeadBits
	if len(c.HeadBits) > 5 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.HeadBits...)

	// Field 3: TailBits
	if len(c.TailBits) > 6 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.TailBits...)
	return dst, err
}

func (c *BitsStruct) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 11 {
		return ssz.ErrSize
	}

	sszSlice1 := buf[4:5]   // c.Pair
	sszSlice2 := buf[5:6]   // c.Single
	sszSlice4 := buf[10:11] // c.Octet

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.HeadBits
	if sszVarOffset0 != 11 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszVarOffset3 := ssz.ReadOffset(buf[6:10]) // c.TailBits
	if sszVarOffset3 > size || sszVarOffset3 < sszVarOffset0 {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:sszVarOffset3] // c.HeadBits
	sszSlice3 := buf[sszVarOffset3:]              // c.TailBits

	// Field 0: HeadBits
	if err = ssz.ValidateBitlist(sszSlice0, 5); err != nil {
		return fmt.Errorf("HeadBits: %w", err)
	}
	c.HeadBits = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)

	// Field 1: Pair
	c.Pair = make([]byte, 0, 1)
	c.Pair = append(c.Pair, sszSlice1...)

	// Field 2: Single
	c.Single = make([]byte, 0, 1)
	c.Single = append(c.Single, sszSlice2...)

	// Field 3: TailBits
	if err = ssz.ValidateBitlist(sszSlice3, 6); err != nil {
		return fmt.Errorf("TailBits: %w", err)
	}
	c.TailBits = append([]byte{}, go_bitfield.Bitlist(sszSlice3)...)

	// Field 4: Octet
	c.Octet = make([]byte, 0, 1)
	c.Octet = append(c.Octet, go_bitfield.Bitvector8(sszSlice4)...)
	return err
}

func (c *BitsStruct) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BitsStruct) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: HeadBits
	if len(c.HeadBits) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.HeadBits, 5)
	// Field 1: Pair
	if len(c.Pair) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.Pair)
	// Field 2: Single
	if len(c.Single) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.Single)
	// Field 3: TailBits
	if len(c.TailBits) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.TailBits, 6)
	// Field 4: Octet
	if len([]byte(c.Octet)) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes([]byte(c.Octet))
	hh.Merkleize(indx)
	return nil
}

func (c *Boolean) SizeSSZ() int {
	size := 1

	return size
}

func (c *Boolean) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Boolean) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if c.A {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	return dst, err
}

func (c *Boolean) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	if sszSlice0[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice0[0] == 1 {
		c.A = true
	} else {
		c.A = false
	}
	return err
}

func (c *Boolean) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Boolean) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutBool(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *BooleanVector3) SizeSSZ() int {
	size := 3

	return size
}

func (c *BooleanVector3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BooleanVector3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 3 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		if o {
			dst = append(dst, 1)
		} else {
			dst = append(dst, 0)
		}
	}

	return dst, err
}

func (c *BooleanVector3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:3] // c.A

	// Field 0: A
	{
		c.A = make([]bool, 3)
		for i := 0; i < 3; i++ {
			var tmp bool

			tmpSlice := sszSlice0[i*1 : (1+i)*1]
			if tmpSlice[0] > 1 {
				return ssz.ErrInvalidSerialization
			}
			if tmpSlice[0] == 1 {
				tmp = true
			} else {
				tmp = false
			}
			c.A[i] = tmp
		}
	}
	return err
}

func (c *BooleanVector3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BooleanVector3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 3 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendBool(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *BoundaryBitList256) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *BoundaryBitList256) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundaryBitList256) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 256 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *BoundaryBitList256) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 256); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *BoundaryBitList256) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundaryBitList256) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 256)
	hh.Merkleize(indx)
	return nil
}

func (c *BoundaryBitVector1) SizeSSZ() int {
	size := 1

	return size
}

func (c *BoundaryBitVector1) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundaryBitVector1) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *BoundaryBitVector1) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 1)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *BoundaryBitVector1) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundaryBitVector1) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *BoundaryBitVector255) SizeSSZ() int {
	size := 32

	return size
}

func (c *BoundaryBitVector255) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundaryBitVector255) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 32 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *BoundaryBitVector255) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 32)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *BoundaryBitVector255) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundaryBitVector255) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 32 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *BoundaryBitVector256) SizeSSZ() int {
	size := 32

	return size
}

func (c *BoundaryBitVector256) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundaryBitVector256) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len([]byte(c.A)) != 32 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, []byte(c.A)...)

	return dst, err
}

func (c *BoundaryBitVector256) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 32)
	c.A = append(c.A, go_bitfield.Bitvector256(sszSlice0)...)
	return err
}

func (c *BoundaryBitVector256) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundaryBitVector256) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len([]byte(c.A)) != 32 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes([]byte(c.A))
	hh.Merkleize(indx)
	return nil
}

func (c *BoundaryBitVector257) SizeSSZ() int {
	size := 33

	return size
}

func (c *BoundaryBitVector257) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundaryBitVector257) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 33 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *BoundaryBitVector257) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 33 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:33] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 33)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *BoundaryBitVector257) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundaryBitVector257) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 33 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *BoundaryBitVector7) SizeSSZ() int {
	size := 1

	return size
}

func (c *BoundaryBitVector7) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundaryBitVector7) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *BoundaryBitVector7) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 1)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *BoundaryBitVector7) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundaryBitVector7) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *BoundaryBitVector9) SizeSSZ() int {
	size := 2

	return size
}

func (c *BoundaryBitVector9) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundaryBitVector9) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 2 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *BoundaryBitVector9) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 2 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 2)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *BoundaryBitVector9) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundaryBitVector9) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 2 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *BoundaryUint64List32) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *BoundaryUint64List32) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundaryUint64List32) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 32 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *BoundaryUint64List32) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 32 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 32: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *BoundaryUint64List32) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundaryUint64List32) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 32 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(32, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *BoundedProgressiveBitList) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *BoundedProgressiveBitList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundedProgressiveBitList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	dst = append(dst, c.A...)
	return dst, err
}

func (c *BoundedProgressiveBitList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 4); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *BoundedProgressiveBitList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundedProgressiveBitList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutProgressiveBitlist(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *BoundedUint64ProgressiveList) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *BoundedUint64ProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundedUint64ProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *BoundedUint64ProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 3 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 3: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *BoundedUint64ProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundedUint64ProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *BoundedVariableProgressiveList) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o) * 2
	}
	return size
}

func (c *BoundedVariableProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BoundedVariableProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o) * 2
	}

	// Field 0: A
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o) * 2
		}
	}
	for _, o := range c.A {
		if len(o) > 4 {
			return nil, ssz.ErrListTooBig
		}
		for _, oo := range o {
			dst = binary.LittleEndian.AppendUint16(dst, oo)
		}
	}
	return dst, err
}

func (c *BoundedVariableProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 2 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 2: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]uint16, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp []uint16

				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				{
					if len(tmpSlice)%2 != 0 {
						return fmt.Errorf("misaligned bytes: tmp length is %d, which is not a multiple of 2: %w", len(tmpSlice), ssz.ErrIncorrectListSize)
					}
					numElem := len(tmpSlice) / 2
					if numElem > 4 {
						return fmt.Errorf("ssz-max exceeded: tmp has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
					}
					tmp = make([]uint16, numElem)
					for i := 0; i < numElem; i++ {
						var tmp2 uint16

						tmpSlice2 := tmpSlice[i*2 : (1+i)*2]
						tmp2 = binary.LittleEndian.Uint16(tmpSlice2)
						tmp[i] = tmp2
					}
				}
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]uint16, 0)
		}
	}
	return err
}

func (c *BoundedVariableProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BoundedVariableProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			{
				if len(o) > 4 {
					return ssz.ErrListTooBig
				}
				subIndx := hh.Index()
				for _, oo := range o {
					hh.AppendUint16(oo)
				}
				hh.FillUpTo32()
				numItems := uint64(len(o))
				hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
			}
		}
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *BudgetByteList33) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *BudgetByteList33) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BudgetByteList33) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 33 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *BudgetByteList33) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *BudgetByteList33) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BudgetByteList33) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 33 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (33*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *BudgetFixedPair) SizeSSZ() int {
	size := 6

	return size
}

func (c *BudgetFixedPair) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BudgetFixedPair) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: First
	dst = binary.LittleEndian.AppendUint32(dst, c.First)

	// Field 1: Second
	dst = binary.LittleEndian.AppendUint16(dst, c.Second)

	return dst, err
}

func (c *BudgetFixedPair) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 6 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:4] // c.First
	sszSlice1 := buf[4:6] // c.Second

	// Field 0: First
	c.First = binary.LittleEndian.Uint32(sszSlice0)

	// Field 1: Second
	c.Second = binary.LittleEndian.Uint16(sszSlice1)
	return err
}

func (c *BudgetFixedPair) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BudgetFixedPair) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: First
	hh.PutUint32(c.First)
	// Field 1: Second
	hh.PutUint16(c.Second)
	hh.Merkleize(indx)
	return nil
}

func (c *BudgetUint16List8) SizeSSZ() int {
	size := 4
	size += len(c.A) * 2
	return size
}

func (c *BudgetUint16List8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BudgetUint16List8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 2

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *BudgetUint16List8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 2: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 2
		if numElem > 8 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 8: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice0[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *BudgetUint16List8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BudgetUint16List8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 8 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(8, numItems, 2))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *BudgetUint16Vector4) SizeSSZ() int {
	size := 8

	return size
}

func (c *BudgetUint16Vector4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BudgetUint16Vector4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 4 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}

	return dst, err
}

func (c *BudgetUint16Vector4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 8 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.A

	// Field 0: A
	{
		c.A = make([]uint16, 4)
		for i := 0; i < 4; i++ {
			var tmp uint16

			tmpSlice := sszSlice0[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *BudgetUint16Vector4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BudgetUint16Vector4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 4 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint16(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *BudgetUint32List3) SizeSSZ() int {
	size := 4
	size += len(c.A) * 4
	return size
}

func (c *BudgetUint32List3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BudgetUint32List3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 4

	// Field 0: A
	if len(c.A) > 3 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint32(dst, o)
	}
	return dst, err
}

func (c *BudgetUint32List3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%4 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 4: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 4
		if numElem > 3 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 3: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint32, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint32

			tmpSlice := sszSlice0[i*4 : (1+i)*4]
			tmp = binary.LittleEndian.Uint32(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *BudgetUint32List3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BudgetUint32List3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 3 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint32(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(3, numItems, 4))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *BudgetUint64List4) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *BudgetUint64List4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *BudgetUint64List4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *BudgetUint64List4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *BudgetUint64List4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *BudgetUint64List4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *Byte) SizeSSZ() int {
	size := 1

	return size
}

func (c *Byte) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Byte) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = append(dst, c.A)

	return dst, err
}

func (c *Byte) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = sszSlice0[0]
	return err
}

func (c *Byte) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Byte) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint8(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ByteList4) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ByteList4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ByteList4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 4 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ByteList4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *ByteList4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ByteList4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 4 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (4*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *ByteList512KiB) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ByteList512KiB) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ByteList512KiB) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 524288 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ByteList512KiB) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *ByteList512KiB) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ByteList512KiB) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 524288 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (524288*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *Bytes32) SizeSSZ() int {
	size := 32

	return size
}

func (c *Bytes32) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Bytes32) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 32 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *Bytes32) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 32)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *Bytes32) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Bytes32) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 32 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *Bytes4) SizeSSZ() int {
	size := 4

	return size
}

func (c *Bytes4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Bytes4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 4 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *Bytes4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 4 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:4] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 4)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *Bytes4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Bytes4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 4 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *Bytes52) SizeSSZ() int {
	size := 52

	return size
}

func (c *Bytes52) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Bytes52) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 52 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *Bytes52) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 52 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:52] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 52)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *Bytes52) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Bytes52) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 52 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *Bytes64) SizeSSZ() int {
	size := 64

	return size
}

func (c *Bytes64) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Bytes64) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 64 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *Bytes64) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 64 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:64] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 64)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *Bytes64) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Bytes64) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 64 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ChunkEdgeBitList512) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ChunkEdgeBitList512) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ChunkEdgeBitList512) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 512 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ChunkEdgeBitList512) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 512); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *ChunkEdgeBitList512) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ChunkEdgeBitList512) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 512)
	hh.Merkleize(indx)
	return nil
}

func (c *ChunkEdgeBitList640) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ChunkEdgeBitList640) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ChunkEdgeBitList640) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 640 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ChunkEdgeBitList640) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 640); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *ChunkEdgeBitList640) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ChunkEdgeBitList640) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 640)
	hh.Merkleize(indx)
	return nil
}

func (c *ChunkEdgeBitVector513) SizeSSZ() int {
	size := 65

	return size
}

func (c *ChunkEdgeBitVector513) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ChunkEdgeBitVector513) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 65 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ChunkEdgeBitVector513) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 65 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:65] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 65)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ChunkEdgeBitVector513) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ChunkEdgeBitVector513) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 65 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ChunkEdgeByteList96) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ChunkEdgeByteList96) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ChunkEdgeByteList96) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 96 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ChunkEdgeByteList96) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *ChunkEdgeByteList96) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ChunkEdgeByteList96) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 96 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (96*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *ChunkEdgeBytes1) SizeSSZ() int {
	size := 1

	return size
}

func (c *ChunkEdgeBytes1) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ChunkEdgeBytes1) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ChunkEdgeBytes1) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 1)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ChunkEdgeBytes1) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ChunkEdgeBytes1) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ChunkEdgeBytes31) SizeSSZ() int {
	size := 31

	return size
}

func (c *ChunkEdgeBytes31) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ChunkEdgeBytes31) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 31 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ChunkEdgeBytes31) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 31 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:31] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 31)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ChunkEdgeBytes31) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ChunkEdgeBytes31) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 31 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ChunkEdgeBytes33) SizeSSZ() int {
	size := 33

	return size
}

func (c *ChunkEdgeBytes33) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ChunkEdgeBytes33) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 33 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ChunkEdgeBytes33) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 33 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:33] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 33)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ChunkEdgeBytes33) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ChunkEdgeBytes33) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 33 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ChunkEdgeBytes96) SizeSSZ() int {
	size := 96

	return size
}

func (c *ChunkEdgeBytes96) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ChunkEdgeBytes96) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 96 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ChunkEdgeBytes96) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 96 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:96] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 96)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ChunkEdgeBytes96) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ChunkEdgeBytes96) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 96 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ConversionBitList2048) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ConversionBitList2048) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ConversionBitList2048) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 2048 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ConversionBitList2048) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 2048); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *ConversionBitList2048) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ConversionBitList2048) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 2048)
	hh.Merkleize(indx)
	return nil
}

func (c *ConversionBodyBounded) SizeSSZ() int {
	size := 16
	size += len(c.AttestingIndices) * 8
	size += len(c.AggregationBits)
	return size
}

func (c *ConversionBodyBounded) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ConversionBodyBounded) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 16

	// Field 0: Slot
	dst = binary.LittleEndian.AppendUint64(dst, c.Slot)

	// Field 1: AttestingIndices
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.AttestingIndices) * 8

	// Field 2: AggregationBits
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.AggregationBits)

	// Field 1: AttestingIndices
	if len(c.AttestingIndices) > 16 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.AttestingIndices {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}

	// Field 2: AggregationBits
	if len(c.AggregationBits) > 2048 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.AggregationBits...)
	return dst, err
}

func (c *ConversionBodyBounded) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 16 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.Slot

	sszVarOffset1 := ssz.ReadOffset(buf[8:12]) // c.AttestingIndices
	if sszVarOffset1 != 16 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszVarOffset2 := ssz.ReadOffset(buf[12:16]) // c.AggregationBits
	if sszVarOffset2 > size || sszVarOffset2 < sszVarOffset1 {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:sszVarOffset2] // c.AttestingIndices
	sszSlice2 := buf[sszVarOffset2:]              // c.AggregationBits

	// Field 0: Slot
	c.Slot = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: AttestingIndices
	{
		if len(sszSlice1)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.AttestingIndices length is %d, which is not a multiple of 8: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 8
		if numElem > 16 {
			return fmt.Errorf("ssz-max exceeded: c.AttestingIndices has %d elements, ssz-max is 16: %w", numElem, ssz.ErrListTooBig)
		}
		c.AttestingIndices = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice1[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.AttestingIndices[i] = tmp
		}
	}

	// Field 2: AggregationBits
	if err = ssz.ValidateBitlist(sszSlice2, 2048); err != nil {
		return fmt.Errorf("AggregationBits: %w", err)
	}
	c.AggregationBits = append([]byte{}, go_bitfield.Bitlist(sszSlice2)...)
	return err
}

func (c *ConversionBodyBounded) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ConversionBodyBounded) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Slot
	hh.PutUint64(c.Slot)
	// Field 1: AttestingIndices
	{
		if len(c.AttestingIndices) > 16 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.AttestingIndices {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.AttestingIndices))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(16, numItems, 8))
	}
	// Field 2: AggregationBits
	if len(c.AggregationBits) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.AggregationBits, 2048)
	hh.Merkleize(indx)
	return nil
}

func (c *ConversionBodyProgressive) SizeSSZ() int {
	size := 16
	size += len(c.AttestingIndices) * 8
	size += len(c.AggregationBits)
	return size
}

func (c *ConversionBodyProgressive) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ConversionBodyProgressive) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 16

	// Field 0: Slot
	dst = binary.LittleEndian.AppendUint64(dst, c.Slot)

	// Field 1: AttestingIndices
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.AttestingIndices) * 8

	// Field 2: AggregationBits
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.AggregationBits)

	// Field 1: AttestingIndices
	for _, o := range c.AttestingIndices {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}

	// Field 2: AggregationBits
	dst = append(dst, c.AggregationBits...)
	return dst, err
}

func (c *ConversionBodyProgressive) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 16 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.Slot

	sszVarOffset1 := ssz.ReadOffset(buf[8:12]) // c.AttestingIndices
	if sszVarOffset1 != 16 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszVarOffset2 := ssz.ReadOffset(buf[12:16]) // c.AggregationBits
	if sszVarOffset2 > size || sszVarOffset2 < sszVarOffset1 {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:sszVarOffset2] // c.AttestingIndices
	sszSlice2 := buf[sszVarOffset2:]              // c.AggregationBits

	// Field 0: Slot
	c.Slot = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: AttestingIndices
	{
		if len(sszSlice1)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.AttestingIndices length is %d, which is not a multiple of 8: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 8
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.AttestingIndices has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.AttestingIndices = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice1[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.AttestingIndices[i] = tmp
		}
	}

	// Field 2: AggregationBits
	if err = ssz.ValidateProgressiveBitlist(sszSlice2); err != nil {
		return fmt.Errorf("AggregationBits: %w", err)
	}
	c.AggregationBits = append([]byte{}, go_bitfield.Bitlist(sszSlice2)...)
	return err
}

func (c *ConversionBodyProgressive) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ConversionBodyProgressive) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Slot
	hh.PutUint64(c.Slot)
	// Field 1: AttestingIndices
	{
		subIndx := hh.Index()
		for _, o := range c.AttestingIndices {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.AttestingIndices)))
	}
	// Field 2: AggregationBits
	if len(c.AggregationBits) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutProgressiveBitlist(c.AggregationBits)
	hh.Merkleize(indx)
	return nil
}

func (c *ConversionNestedList4) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o) * 2
	}
	return size
}

func (c *ConversionNestedList4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ConversionNestedList4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o) * 2
	}

	// Field 0: A
	if len(c.A) > 4 {
		return nil, ssz.ErrListTooBig
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o) * 2
		}
	}
	for _, o := range c.A {
		if len(o) > 4 {
			return nil, ssz.ErrListTooBig
		}
		for _, oo := range o {
			dst = binary.LittleEndian.AppendUint16(dst, oo)
		}
	}
	return dst, err
}

func (c *ConversionNestedList4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 4 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 4: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]uint16, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp []uint16

				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				{
					if len(tmpSlice)%2 != 0 {
						return fmt.Errorf("misaligned bytes: tmp length is %d, which is not a multiple of 2: %w", len(tmpSlice), ssz.ErrIncorrectListSize)
					}
					numElem := len(tmpSlice) / 2
					if numElem > 4 {
						return fmt.Errorf("ssz-max exceeded: tmp has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
					}
					tmp = make([]uint16, numElem)
					for i := 0; i < numElem; i++ {
						var tmp2 uint16

						tmpSlice2 := tmpSlice[i*2 : (1+i)*2]
						tmp2 = binary.LittleEndian.Uint16(tmpSlice2)
						tmp[i] = tmp2
					}
				}
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]uint16, 0)
		}
	}
	return err
}

func (c *ConversionNestedList4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ConversionNestedList4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			{
				if len(o) > 4 {
					return ssz.ErrListTooBig
				}
				subIndx := hh.Index()
				for _, oo := range o {
					hh.AppendUint16(oo)
				}
				hh.FillUpTo32()
				numItems := uint64(len(o))
				hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
			}
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 4)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ConversionNestedProgressiveList) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o) * 2
	}
	return size
}

func (c *ConversionNestedProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ConversionNestedProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o) * 2
	}

	// Field 0: A
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o) * 2
		}
	}
	for _, o := range c.A {
		if len(o) > 4 {
			return nil, ssz.ErrListTooBig
		}
		for _, oo := range o {
			dst = binary.LittleEndian.AppendUint16(dst, oo)
		}
	}
	return dst, err
}

func (c *ConversionNestedProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 1048576 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 1048576: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]uint16, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp []uint16

				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				{
					if len(tmpSlice)%2 != 0 {
						return fmt.Errorf("misaligned bytes: tmp length is %d, which is not a multiple of 2: %w", len(tmpSlice), ssz.ErrIncorrectListSize)
					}
					numElem := len(tmpSlice) / 2
					if numElem > 4 {
						return fmt.Errorf("ssz-max exceeded: tmp has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
					}
					tmp = make([]uint16, numElem)
					for i := 0; i < numElem; i++ {
						var tmp2 uint16

						tmpSlice2 := tmpSlice[i*2 : (1+i)*2]
						tmp2 = binary.LittleEndian.Uint16(tmpSlice2)
						tmp[i] = tmp2
					}
				}
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]uint16, 0)
		}
	}
	return err
}

func (c *ConversionNestedProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ConversionNestedProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			{
				if len(o) > 4 {
					return ssz.ErrListTooBig
				}
				subIndx := hh.Index()
				for _, oo := range o {
					hh.AppendUint16(oo)
				}
				hh.FillUpTo32()
				numItems := uint64(len(o))
				hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
			}
		}
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ConversionUint64List16) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *ConversionUint64List16) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ConversionUint64List16) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 16 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *ConversionUint64List16) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 16 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 16: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ConversionUint64List16) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ConversionUint64List16) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 16 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(16, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ConversionUint64List8) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *ConversionUint64List8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ConversionUint64List8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *ConversionUint64List8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 8 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 8: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ConversionUint64List8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ConversionUint64List8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 8 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(8, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ConversionUint64ProgressiveList) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *ConversionUint64ProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ConversionUint64ProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *ConversionUint64ProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ConversionUint64ProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ConversionUint64ProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *DensityUint16Vector16) SizeSSZ() int {
	size := 32

	return size
}

func (c *DensityUint16Vector16) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *DensityUint16Vector16) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 16 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}

	return dst, err
}

func (c *DensityUint16Vector16) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	{
		c.A = make([]uint16, 16)
		for i := 0; i < 16; i++ {
			var tmp uint16

			tmpSlice := sszSlice0[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *DensityUint16Vector16) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *DensityUint16Vector16) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 16 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint16(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *DensityUint32Vector8) SizeSSZ() int {
	size := 32

	return size
}

func (c *DensityUint32Vector8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *DensityUint32Vector8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 8 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint32(dst, o)
	}

	return dst, err
}

func (c *DensityUint32Vector8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	{
		c.A = make([]uint32, 8)
		for i := 0; i < 8; i++ {
			var tmp uint32

			tmpSlice := sszSlice0[i*4 : (1+i)*4]
			tmp = binary.LittleEndian.Uint32(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *DensityUint32Vector8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *DensityUint32Vector8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 8 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint32(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *EmptyBytes4) SizeSSZ() int {
	size := 4

	return size
}

func (c *EmptyBytes4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *EmptyBytes4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 4 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *EmptyBytes4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 4 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:4] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 4)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *EmptyBytes4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *EmptyBytes4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 4 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *EmptyFixedPair) SizeSSZ() int {
	size := 9

	return size
}

func (c *EmptyFixedPair) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *EmptyFixedPair) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Head
	dst = append(dst, c.Head)

	// Field 1: Tail
	dst = binary.LittleEndian.AppendUint64(dst, c.Tail)

	return dst, err
}

func (c *EmptyFixedPair) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 9 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Head
	sszSlice1 := buf[1:9] // c.Tail

	// Field 0: Head
	c.Head = sszSlice0[0]

	// Field 1: Tail
	c.Tail = binary.LittleEndian.Uint64(sszSlice1)
	return err
}

func (c *EmptyFixedPair) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *EmptyFixedPair) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head
	hh.PutUint8(c.Head)
	// Field 1: Tail
	hh.PutUint64(c.Tail)
	hh.Merkleize(indx)
	return nil
}

func (c *EmptyUint64List4) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *EmptyUint64List4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *EmptyUint64List4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *EmptyUint64List4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *EmptyUint64List4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *EmptyUint64List4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *EmptyUint64Vector2) SizeSSZ() int {
	size := 16

	return size
}

func (c *EmptyUint64Vector2) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *EmptyUint64Vector2) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 2 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}

	return dst, err
}

func (c *EmptyUint64Vector2) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 16 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:16] // c.A

	// Field 0: A
	{
		c.A = make([]uint64, 2)
		for i := 0; i < 2; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *EmptyUint64Vector2) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *EmptyUint64Vector2) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 2 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *FreeUint64ProgressiveList) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *FreeUint64ProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *FreeUint64ProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *FreeUint64ProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *FreeUint64ProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *FreeUint64ProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *InteriorPairList4) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += o.SizeSSZ()
	}
	return size
}

func (c *InteriorPairList4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *InteriorPairList4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += o.SizeSSZ()
	}

	// Field 0: A
	if len(c.A) > 4 {
		return nil, ssz.ErrListTooBig
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += o.SizeSSZ()
		}
	}
	for _, o := range c.A {
		if dst, err = o.MarshalSSZTo(dst); err != nil {
			return nil, fmt.Errorf("A: %w", err)
		}
	}
	return dst, err
}

func (c *InteriorPairList4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 4 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 4: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([]*InteriorPairList4AElem, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp *InteriorPairList4AElem
				tmp = new(InteriorPairList4AElem)
				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				if err = tmp.UnmarshalSSZ(tmpSlice); err != nil {
					return fmt.Errorf("A: %w", err)
				}
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([]*InteriorPairList4AElem, 0)
		}
	}
	return err
}

func (c *InteriorPairList4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *InteriorPairList4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if err := o.HashTreeRootWith(hh); err != nil {
				return fmt.Errorf("A: %w", err)
			}
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 4)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *InteriorPairList4AElem) SizeSSZ() int {
	size := 8
	size += len(c.Head)
	size += len(c.Tail)
	return size
}

func (c *InteriorPairList4AElem) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *InteriorPairList4AElem) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 8

	// Field 0: Head
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Head)

	// Field 1: Tail
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Tail)

	// Field 0: Head
	if len(c.Head) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Head...)

	// Field 1: Tail
	if len(c.Tail) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Tail...)
	return dst, err
}

func (c *InteriorPairList4AElem) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 8 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.Head
	if sszVarOffset0 != 8 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszVarOffset1 := ssz.ReadOffset(buf[4:8]) // c.Tail
	if sszVarOffset1 > size || sszVarOffset1 < sszVarOffset0 {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:sszVarOffset1] // c.Head
	sszSlice1 := buf[sszVarOffset1:]              // c.Tail

	// Field 0: Head
	c.Head = append([]byte{}, sszSlice0...)

	// Field 1: Tail
	c.Tail = append([]byte{}, sszSlice1...)
	return err
}

func (c *InteriorPairList4AElem) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *InteriorPairList4AElem) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head

	{
		if len(c.Head) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Head)
		numItems := uint64(len(c.Head))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	// Field 1: Tail

	{
		if len(c.Tail) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Tail)
		numItems := uint64(len(c.Tail))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *InteriorTriple) SizeSSZ() int {
	size := 12
	if c.First == nil {
		c.First = new(InteriorTripleFirst)
	}
	size += c.First.SizeSSZ()
	if c.Middle == nil {
		c.Middle = new(InteriorTripleMiddle)
	}
	size += c.Middle.SizeSSZ()
	if c.Last == nil {
		c.Last = new(InteriorTripleLast)
	}
	size += c.Last.SizeSSZ()
	return size
}

func (c *InteriorTriple) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *InteriorTriple) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 12

	// Field 0: First
	if c.First == nil {
		c.First = new(InteriorTripleFirst)
	}
	dst = ssz.WriteOffset(dst, offset)
	offset += c.First.SizeSSZ()

	// Field 1: Middle
	if c.Middle == nil {
		c.Middle = new(InteriorTripleMiddle)
	}
	dst = ssz.WriteOffset(dst, offset)
	offset += c.Middle.SizeSSZ()

	// Field 2: Last
	if c.Last == nil {
		c.Last = new(InteriorTripleLast)
	}
	dst = ssz.WriteOffset(dst, offset)
	offset += c.Last.SizeSSZ()

	// Field 0: First
	if dst, err = c.First.MarshalSSZTo(dst); err != nil {
		return nil, fmt.Errorf("First: %w", err)
	}

	// Field 1: Middle
	if dst, err = c.Middle.MarshalSSZTo(dst); err != nil {
		return nil, fmt.Errorf("Middle: %w", err)
	}

	// Field 2: Last
	if dst, err = c.Last.MarshalSSZTo(dst); err != nil {
		return nil, fmt.Errorf("Last: %w", err)
	}
	return dst, err
}

func (c *InteriorTriple) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 12 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.First
	if sszVarOffset0 != 12 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszVarOffset1 := ssz.ReadOffset(buf[4:8]) // c.Middle
	if sszVarOffset1 > size || sszVarOffset1 < sszVarOffset0 {
		return ssz.ErrOffset
	}
	sszVarOffset2 := ssz.ReadOffset(buf[8:12]) // c.Last
	if sszVarOffset2 > size || sszVarOffset2 < sszVarOffset1 {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:sszVarOffset1] // c.First
	sszSlice1 := buf[sszVarOffset1:sszVarOffset2] // c.Middle
	sszSlice2 := buf[sszVarOffset2:]              // c.Last

	// Field 0: First
	c.First = new(InteriorTripleFirst)
	if err = c.First.UnmarshalSSZ(sszSlice0); err != nil {
		return fmt.Errorf("First: %w", err)
	}

	// Field 1: Middle
	c.Middle = new(InteriorTripleMiddle)
	if err = c.Middle.UnmarshalSSZ(sszSlice1); err != nil {
		return fmt.Errorf("Middle: %w", err)
	}

	// Field 2: Last
	c.Last = new(InteriorTripleLast)
	if err = c.Last.UnmarshalSSZ(sszSlice2); err != nil {
		return fmt.Errorf("Last: %w", err)
	}
	return err
}

func (c *InteriorTriple) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *InteriorTriple) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: First
	if err := c.First.HashTreeRootWith(hh); err != nil {
		return fmt.Errorf("First: %w", err)
	}
	// Field 1: Middle
	if err := c.Middle.HashTreeRootWith(hh); err != nil {
		return fmt.Errorf("Middle: %w", err)
	}
	// Field 2: Last
	if err := c.Last.HashTreeRootWith(hh); err != nil {
		return fmt.Errorf("Last: %w", err)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *InteriorTripleFirst) SizeSSZ() int {
	size := 8
	size += len(c.Head)
	size += len(c.Tail)
	return size
}

func (c *InteriorTripleFirst) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *InteriorTripleFirst) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 8

	// Field 0: Head
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Head)

	// Field 1: Tail
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Tail)

	// Field 0: Head
	if len(c.Head) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Head...)

	// Field 1: Tail
	if len(c.Tail) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Tail...)
	return dst, err
}

func (c *InteriorTripleFirst) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 8 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.Head
	if sszVarOffset0 != 8 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszVarOffset1 := ssz.ReadOffset(buf[4:8]) // c.Tail
	if sszVarOffset1 > size || sszVarOffset1 < sszVarOffset0 {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:sszVarOffset1] // c.Head
	sszSlice1 := buf[sszVarOffset1:]              // c.Tail

	// Field 0: Head
	c.Head = append([]byte{}, sszSlice0...)

	// Field 1: Tail
	c.Tail = append([]byte{}, sszSlice1...)
	return err
}

func (c *InteriorTripleFirst) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *InteriorTripleFirst) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head

	{
		if len(c.Head) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Head)
		numItems := uint64(len(c.Head))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	// Field 1: Tail

	{
		if len(c.Tail) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Tail)
		numItems := uint64(len(c.Tail))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *InteriorTripleLast) SizeSSZ() int {
	size := 8
	size += len(c.Head)
	size += len(c.Tail)
	return size
}

func (c *InteriorTripleLast) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *InteriorTripleLast) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 8

	// Field 0: Head
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Head)

	// Field 1: Tail
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Tail)

	// Field 0: Head
	if len(c.Head) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Head...)

	// Field 1: Tail
	if len(c.Tail) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Tail...)
	return dst, err
}

func (c *InteriorTripleLast) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 8 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.Head
	if sszVarOffset0 != 8 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszVarOffset1 := ssz.ReadOffset(buf[4:8]) // c.Tail
	if sszVarOffset1 > size || sszVarOffset1 < sszVarOffset0 {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:sszVarOffset1] // c.Head
	sszSlice1 := buf[sszVarOffset1:]              // c.Tail

	// Field 0: Head
	c.Head = append([]byte{}, sszSlice0...)

	// Field 1: Tail
	c.Tail = append([]byte{}, sszSlice1...)
	return err
}

func (c *InteriorTripleLast) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *InteriorTripleLast) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head

	{
		if len(c.Head) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Head)
		numItems := uint64(len(c.Head))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	// Field 1: Tail

	{
		if len(c.Tail) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Tail)
		numItems := uint64(len(c.Tail))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *InteriorTripleMiddle) SizeSSZ() int {
	size := 8
	size += len(c.Head)
	size += len(c.Tail)
	return size
}

func (c *InteriorTripleMiddle) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *InteriorTripleMiddle) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 8

	// Field 0: Head
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Head)

	// Field 1: Tail
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Tail)

	// Field 0: Head
	if len(c.Head) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Head...)

	// Field 1: Tail
	if len(c.Tail) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Tail...)
	return dst, err
}

func (c *InteriorTripleMiddle) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 8 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.Head
	if sszVarOffset0 != 8 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszVarOffset1 := ssz.ReadOffset(buf[4:8]) // c.Tail
	if sszVarOffset1 > size || sszVarOffset1 < sszVarOffset0 {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:sszVarOffset1] // c.Head
	sszSlice1 := buf[sszVarOffset1:]              // c.Tail

	// Field 0: Head
	c.Head = append([]byte{}, sszSlice0...)

	// Field 1: Tail
	c.Tail = append([]byte{}, sszSlice1...)
	return err
}

func (c *InteriorTripleMiddle) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *InteriorTripleMiddle) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head

	{
		if len(c.Head) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Head)
		numItems := uint64(len(c.Head))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	// Field 1: Tail

	{
		if len(c.Tail) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Tail)
		numItems := uint64(len(c.Tail))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *LayoutGapAtTwo) SizeSSZ() int {
	size := 10

	return size
}

func (c *LayoutGapAtTwo) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *LayoutGapAtTwo) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Slot
	dst = binary.LittleEndian.AppendUint64(dst, c.Slot)

	// Field 1: Slashed
	if c.Slashed {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	// Field 2: Tail
	dst = append(dst, c.Tail)

	return dst, err
}

func (c *LayoutGapAtTwo) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 10 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]  // c.Slot
	sszSlice1 := buf[8:9]  // c.Slashed
	sszSlice2 := buf[9:10] // c.Tail

	// Field 0: Slot
	c.Slot = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Slashed
	if sszSlice1[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice1[0] == 1 {
		c.Slashed = true
	} else {
		c.Slashed = false
	}

	// Field 2: Tail
	c.Tail = sszSlice2[0]
	return err
}

func (c *LayoutGapAtTwo) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *LayoutGapAtTwo) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsLayoutGapAtTwo = []byte{0b00001011}

func (c *LayoutGapAtTwo) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *LayoutGapAtTwo) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Slot
	hh.PutUint64(c.Slot)
	// Position 1: Slashed
	hh.PutBool(c.Slashed)
	// Position 2: inactive (zero chunk)
	hh.PutBool(false)
	// Position 3: Tail
	hh.PutUint8(c.Tail)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsLayoutGapAtTwo)
	return nil
}

func (c *LayoutHeadLast) SizeSSZ() int {
	size := 12
	size += len(c.Tail) * 2
	return size
}

func (c *LayoutHeadLast) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *LayoutHeadLast) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 12

	// Field 0: Tail
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Tail) * 2

	// Field 1: Head
	dst = binary.LittleEndian.AppendUint64(dst, c.Head)

	// Field 0: Tail
	if len(c.Tail) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Tail {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *LayoutHeadLast) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 12 {
		return ssz.ErrSize
	}

	sszSlice1 := buf[4:12] // c.Head

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.Tail
	if sszVarOffset0 != 12 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.Tail

	// Field 0: Tail
	{
		if len(sszSlice0)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Tail length is %d, which is not a multiple of 2: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.Tail has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.Tail = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice0[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Tail[i] = tmp
		}
	}

	// Field 1: Head
	c.Head = binary.LittleEndian.Uint64(sszSlice1)
	return err
}

func (c *LayoutHeadLast) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *LayoutHeadLast) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsLayoutHeadLast = []byte{0b00000110}

func (c *LayoutHeadLast) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *LayoutHeadLast) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: inactive (zero chunk)
	hh.PutBool(false)
	// Position 1: Tail
	{
		if len(c.Tail) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Tail {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Tail))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
	}
	// Position 2: Head
	hh.PutUint64(c.Head)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsLayoutHeadLast)
	return nil
}

func (c *LayoutNarrowCollision) SizeSSZ() int {
	size := 5
	size += len(c.Values) * 2
	return size
}

func (c *LayoutNarrowCollision) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *LayoutNarrowCollision) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 5

	// Field 0: Tag
	dst = append(dst, c.Tag)

	// Field 1: Values
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Values) * 2

	// Field 1: Values
	if len(c.Values) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Values {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *LayoutNarrowCollision) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 5 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Tag

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.Values
	if sszVarOffset1 != 5 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Values

	// Field 0: Tag
	c.Tag = sszSlice0[0]

	// Field 1: Values
	{
		if len(sszSlice1)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Values length is %d, which is not a multiple of 2: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.Values has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.Values = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice1[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Values[i] = tmp
		}
	}
	return err
}

func (c *LayoutNarrowCollision) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *LayoutNarrowCollision) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsLayoutNarrowCollision = []byte{0b00000101}

func (c *LayoutNarrowCollision) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *LayoutNarrowCollision) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Tag
	hh.PutUint8(c.Tag)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Values
	{
		if len(c.Values) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Values {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Values))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
	}
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsLayoutNarrowCollision)
	return nil
}

func (c *LayoutShapeV1) SizeSSZ() int {
	size := 9

	return size
}

func (c *LayoutShapeV1) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *LayoutShapeV1) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Slot
	dst = binary.LittleEndian.AppendUint64(dst, c.Slot)

	// Field 1: Slashed
	if c.Slashed {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	return dst, err
}

func (c *LayoutShapeV1) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 9 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.Slot
	sszSlice1 := buf[8:9] // c.Slashed

	// Field 0: Slot
	c.Slot = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Slashed
	if sszSlice1[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice1[0] == 1 {
		c.Slashed = true
	} else {
		c.Slashed = false
	}
	return err
}

func (c *LayoutShapeV1) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *LayoutShapeV1) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsLayoutShapeV1 = []byte{0b00000011}

func (c *LayoutShapeV1) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *LayoutShapeV1) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Slot
	hh.PutUint64(c.Slot)
	// Position 1: Slashed
	hh.PutBool(c.Slashed)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsLayoutShapeV1)
	return nil
}

func (c *LayoutShapeV2) SizeSSZ() int {
	size := 17

	return size
}

func (c *LayoutShapeV2) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *LayoutShapeV2) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Slot
	dst = binary.LittleEndian.AppendUint64(dst, c.Slot)

	// Field 1: Slashed
	if c.Slashed {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	// Field 2: Index
	dst = binary.LittleEndian.AppendUint64(dst, c.Index)

	return dst, err
}

func (c *LayoutShapeV2) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 17 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]  // c.Slot
	sszSlice1 := buf[8:9]  // c.Slashed
	sszSlice2 := buf[9:17] // c.Index

	// Field 0: Slot
	c.Slot = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Slashed
	if sszSlice1[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice1[0] == 1 {
		c.Slashed = true
	} else {
		c.Slashed = false
	}

	// Field 2: Index
	c.Index = binary.LittleEndian.Uint64(sszSlice2)
	return err
}

func (c *LayoutShapeV2) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *LayoutShapeV2) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsLayoutShapeV2 = []byte{0b00000111}

func (c *LayoutShapeV2) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *LayoutShapeV2) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Slot
	hh.PutUint64(c.Slot)
	// Position 1: Slashed
	hh.PutBool(c.Slashed)
	// Position 2: Index
	hh.PutUint64(c.Index)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsLayoutShapeV2)
	return nil
}

func (c *LayoutShapeV3) SizeSSZ() int {
	size := 16

	return size
}

func (c *LayoutShapeV3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *LayoutShapeV3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Slot
	dst = binary.LittleEndian.AppendUint64(dst, c.Slot)

	// Field 1: Index
	dst = binary.LittleEndian.AppendUint64(dst, c.Index)

	return dst, err
}

func (c *LayoutShapeV3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 16 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]  // c.Slot
	sszSlice1 := buf[8:16] // c.Index

	// Field 0: Slot
	c.Slot = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Index
	c.Index = binary.LittleEndian.Uint64(sszSlice1)
	return err
}

func (c *LayoutShapeV3) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *LayoutShapeV3) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsLayoutShapeV3 = []byte{0b00000101}

func (c *LayoutShapeV3) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *LayoutShapeV3) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Slot
	hh.PutUint64(c.Slot)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Index
	hh.PutUint64(c.Index)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsLayoutShapeV3)
	return nil
}

func (c *LayoutTwoTails) SizeSSZ() int {
	size := 16
	size += len(c.First) * 2
	size += len(c.Second) * 2
	return size
}

func (c *LayoutTwoTails) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *LayoutTwoTails) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 16

	// Field 0: Head
	dst = binary.LittleEndian.AppendUint64(dst, c.Head)

	// Field 1: First
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.First) * 2

	// Field 2: Second
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Second) * 2

	// Field 1: First
	if len(c.First) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.First {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}

	// Field 2: Second
	if len(c.Second) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Second {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *LayoutTwoTails) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 16 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.Head

	sszVarOffset1 := ssz.ReadOffset(buf[8:12]) // c.First
	if sszVarOffset1 != 16 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszVarOffset2 := ssz.ReadOffset(buf[12:16]) // c.Second
	if sszVarOffset2 > size || sszVarOffset2 < sszVarOffset1 {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:sszVarOffset2] // c.First
	sszSlice2 := buf[sszVarOffset2:]              // c.Second

	// Field 0: Head
	c.Head = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: First
	{
		if len(sszSlice1)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.First length is %d, which is not a multiple of 2: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.First has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.First = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice1[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.First[i] = tmp
		}
	}

	// Field 2: Second
	{
		if len(sszSlice2)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Second length is %d, which is not a multiple of 2: %w", len(sszSlice2), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice2) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.Second has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.Second = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice2[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Second[i] = tmp
		}
	}
	return err
}

func (c *LayoutTwoTails) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *LayoutTwoTails) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsLayoutTwoTails = []byte{0b00001101}

func (c *LayoutTwoTails) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *LayoutTwoTails) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Head
	hh.PutUint64(c.Head)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: First
	{
		if len(c.First) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.First {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.First))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
	}
	// Position 3: Second
	{
		if len(c.Second) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Second {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Second))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
	}
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsLayoutTwoTails)
	return nil
}

func (c *LayoutWideCollision) SizeSSZ() int {
	size := 5
	size += len(c.Values) * 2
	return size
}

func (c *LayoutWideCollision) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *LayoutWideCollision) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 5

	// Field 0: Tag
	dst = append(dst, c.Tag)

	// Field 1: Values
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Values) * 2

	// Field 1: Values
	if len(c.Values) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Values {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *LayoutWideCollision) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 5 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Tag

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.Values
	if sszVarOffset1 != 5 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Values

	// Field 0: Tag
	c.Tag = sszSlice0[0]

	// Field 1: Values
	{
		if len(sszSlice1)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Values length is %d, which is not a multiple of 2: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.Values has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.Values = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice1[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Values[i] = tmp
		}
	}
	return err
}

func (c *LayoutWideCollision) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *LayoutWideCollision) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsLayoutWideCollision = []byte{0b00001010}

func (c *LayoutWideCollision) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *LayoutWideCollision) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: inactive (zero chunk)
	hh.PutBool(false)
	// Position 1: Tag
	hh.PutUint8(c.Tag)
	// Position 2: inactive (zero chunk)
	hh.PutBool(false)
	// Position 3: Values
	{
		if len(c.Values) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Values {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Values))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
	}
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsLayoutWideCollision)
	return nil
}

func (c *OffsetTableList4) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o)
	}
	return size
}

func (c *OffsetTableList4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *OffsetTableList4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o)
	}

	// Field 0: A
	if len(c.A) > 4 {
		return nil, ssz.ErrListTooBig
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o)
		}
	}
	for _, o := range c.A {
		if len(o) > 8 {
			return nil, ssz.ErrListTooBig
		}
		dst = append(dst, o...)
	}
	return dst, err
}

func (c *OffsetTableList4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 4 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 4: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]byte, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp []byte

				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				tmp = append([]byte{}, tmpSlice...)
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]byte, 0)
		}
	}
	return err
}

func (c *OffsetTableList4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *OffsetTableList4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {

			{
				if len(o) > 8 {
					return ssz.ErrBytesLength
				}
				subIndx := hh.Index()
				hh.AppendBytes32(o)
				numItems := uint64(len(o))
				hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
			}

		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 4)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *PaddingBitList1) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *PaddingBitList1) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *PaddingBitList1) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 1 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *PaddingBitList1) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 1); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *PaddingBitList1) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *PaddingBitList1) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 1)
	hh.Merkleize(indx)
	return nil
}

func (c *PaddingBitVector12) SizeSSZ() int {
	size := 2

	return size
}

func (c *PaddingBitVector12) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *PaddingBitVector12) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 2 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *PaddingBitVector12) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 2 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 2)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *PaddingBitVector12) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *PaddingBitVector12) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 2 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *PaddingBitVector4) SizeSSZ() int {
	size := 1

	return size
}

func (c *PaddingBitVector4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *PaddingBitVector4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len([]byte(c.A)) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, []byte(c.A)...)

	return dst, err
}

func (c *PaddingBitVector4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 1)
	c.A = append(c.A, go_bitfield.Bitvector4(sszSlice0)...)
	return err
}

func (c *PaddingBitVector4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *PaddingBitVector4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len([]byte(c.A)) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes([]byte(c.A))
	hh.Merkleize(indx)
	return nil
}

func (c *PaddingBitVector7) SizeSSZ() int {
	size := 1

	return size
}

func (c *PaddingBitVector7) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *PaddingBitVector7) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *PaddingBitVector7) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 1)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *PaddingBitVector7) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *PaddingBitVector7) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *PaddingBitVector9) SizeSSZ() int {
	size := 2

	return size
}

func (c *PaddingBitVector9) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *PaddingBitVector9) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 2 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *PaddingBitVector9) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 2 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 2)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *PaddingBitVector9) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *PaddingBitVector9) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 2 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *PaddingTaggedBits) SizeSSZ() int {
	size := 5
	size += len(c.Bits) * 2
	return size
}

func (c *PaddingTaggedBits) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *PaddingTaggedBits) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 5

	// Field 0: Tag
	dst = append(dst, c.Tag)

	// Field 1: Bits
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Bits) * 2

	// Field 1: Bits
	if len(c.Bits) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Bits {
		if len(o) != 2 {
			return nil, ssz.ErrBytesLength
		}
		dst = append(dst, o...)
	}
	return dst, err
}

func (c *PaddingTaggedBits) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 5 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Tag

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.Bits
	if sszVarOffset1 != 5 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Bits

	// Field 0: Tag
	c.Tag = sszSlice0[0]

	// Field 1: Bits
	{
		if len(sszSlice1)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Bits length is %d, which is not a multiple of 2: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.Bits has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.Bits = make([][]byte, numElem)
		for i := 0; i < numElem; i++ {
			var tmp []byte

			tmpSlice := sszSlice1[i*2 : (1+i)*2]
			tmp = make([]byte, 0, 2)
			tmp = append(tmp, tmpSlice...)
			c.Bits[i] = tmp
		}
	}
	return err
}

func (c *PaddingTaggedBits) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *PaddingTaggedBits) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Tag
	hh.PutUint8(c.Tag)
	// Field 1: Bits
	{
		if len(c.Bits) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Bits {
			if len(o) != 2 {
				return ssz.ErrBytesLength
			}
			hh.PutBytes(o)
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.Bits)), 4)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ProgressiveBitList) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ProgressiveBitList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ProgressiveBitList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ProgressiveBitList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateProgressiveBitlist(sszSlice0); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *ProgressiveBitList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ProgressiveBitList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutProgressiveBitlist(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleAliasByteElementList8) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *SampleAliasByteElementList8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleAliasByteElementList8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *SampleAliasByteElementList8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *SampleAliasByteElementList8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleAliasByteElementList8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *SampleAliasByteList8) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *SampleAliasByteList8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleAliasByteList8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *SampleAliasByteList8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *SampleAliasByteList8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleAliasByteList8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *SampleBeaconStateShape) SizeSSZ() int {
	size := 336

	return size
}

func (c *SampleBeaconStateShape) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBeaconStateShape) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: P00
	dst = binary.LittleEndian.AppendUint64(dst, c.P00)

	// Field 1: P01
	dst = binary.LittleEndian.AppendUint64(dst, c.P01)

	// Field 2: P02
	dst = binary.LittleEndian.AppendUint64(dst, c.P02)

	// Field 3: P03
	dst = binary.LittleEndian.AppendUint64(dst, c.P03)

	// Field 4: P04
	dst = binary.LittleEndian.AppendUint64(dst, c.P04)

	// Field 5: P05
	dst = binary.LittleEndian.AppendUint64(dst, c.P05)

	// Field 6: P06
	dst = binary.LittleEndian.AppendUint64(dst, c.P06)

	// Field 7: P07
	dst = binary.LittleEndian.AppendUint64(dst, c.P07)

	// Field 8: P11
	dst = binary.LittleEndian.AppendUint64(dst, c.P11)

	// Field 9: P12
	dst = binary.LittleEndian.AppendUint64(dst, c.P12)

	// Field 10: P13
	dst = binary.LittleEndian.AppendUint64(dst, c.P13)

	// Field 11: P14
	dst = binary.LittleEndian.AppendUint64(dst, c.P14)

	// Field 12: P15
	dst = binary.LittleEndian.AppendUint64(dst, c.P15)

	// Field 13: P16
	dst = binary.LittleEndian.AppendUint64(dst, c.P16)

	// Field 14: P17
	dst = binary.LittleEndian.AppendUint64(dst, c.P17)

	// Field 15: P18
	dst = binary.LittleEndian.AppendUint64(dst, c.P18)

	// Field 16: P19
	dst = binary.LittleEndian.AppendUint64(dst, c.P19)

	// Field 17: P20
	dst = binary.LittleEndian.AppendUint64(dst, c.P20)

	// Field 18: P21
	dst = binary.LittleEndian.AppendUint64(dst, c.P21)

	// Field 19: P22
	dst = binary.LittleEndian.AppendUint64(dst, c.P22)

	// Field 20: P23
	dst = binary.LittleEndian.AppendUint64(dst, c.P23)

	// Field 21: P24
	dst = binary.LittleEndian.AppendUint64(dst, c.P24)

	// Field 22: P25
	dst = binary.LittleEndian.AppendUint64(dst, c.P25)

	// Field 23: P26
	dst = binary.LittleEndian.AppendUint64(dst, c.P26)

	// Field 24: P27
	dst = binary.LittleEndian.AppendUint64(dst, c.P27)

	// Field 25: P29
	dst = binary.LittleEndian.AppendUint64(dst, c.P29)

	// Field 26: P30
	dst = binary.LittleEndian.AppendUint64(dst, c.P30)

	// Field 27: P31
	dst = binary.LittleEndian.AppendUint64(dst, c.P31)

	// Field 28: P32
	dst = binary.LittleEndian.AppendUint64(dst, c.P32)

	// Field 29: P33
	dst = binary.LittleEndian.AppendUint64(dst, c.P33)

	// Field 30: P34
	dst = binary.LittleEndian.AppendUint64(dst, c.P34)

	// Field 31: P35
	dst = binary.LittleEndian.AppendUint64(dst, c.P35)

	// Field 32: P36
	dst = binary.LittleEndian.AppendUint64(dst, c.P36)

	// Field 33: P37
	dst = binary.LittleEndian.AppendUint64(dst, c.P37)

	// Field 34: P38
	dst = binary.LittleEndian.AppendUint64(dst, c.P38)

	// Field 35: P39
	dst = binary.LittleEndian.AppendUint64(dst, c.P39)

	// Field 36: P40
	dst = binary.LittleEndian.AppendUint64(dst, c.P40)

	// Field 37: P41
	dst = binary.LittleEndian.AppendUint64(dst, c.P41)

	// Field 38: P42
	dst = binary.LittleEndian.AppendUint64(dst, c.P42)

	// Field 39: P43
	dst = binary.LittleEndian.AppendUint64(dst, c.P43)

	// Field 40: P44
	dst = binary.LittleEndian.AppendUint64(dst, c.P44)

	// Field 41: P45
	dst = binary.LittleEndian.AppendUint64(dst, c.P45)

	return dst, err
}

func (c *SampleBeaconStateShape) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 336 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]      // c.P00
	sszSlice1 := buf[8:16]     // c.P01
	sszSlice2 := buf[16:24]    // c.P02
	sszSlice3 := buf[24:32]    // c.P03
	sszSlice4 := buf[32:40]    // c.P04
	sszSlice5 := buf[40:48]    // c.P05
	sszSlice6 := buf[48:56]    // c.P06
	sszSlice7 := buf[56:64]    // c.P07
	sszSlice8 := buf[64:72]    // c.P11
	sszSlice9 := buf[72:80]    // c.P12
	sszSlice10 := buf[80:88]   // c.P13
	sszSlice11 := buf[88:96]   // c.P14
	sszSlice12 := buf[96:104]  // c.P15
	sszSlice13 := buf[104:112] // c.P16
	sszSlice14 := buf[112:120] // c.P17
	sszSlice15 := buf[120:128] // c.P18
	sszSlice16 := buf[128:136] // c.P19
	sszSlice17 := buf[136:144] // c.P20
	sszSlice18 := buf[144:152] // c.P21
	sszSlice19 := buf[152:160] // c.P22
	sszSlice20 := buf[160:168] // c.P23
	sszSlice21 := buf[168:176] // c.P24
	sszSlice22 := buf[176:184] // c.P25
	sszSlice23 := buf[184:192] // c.P26
	sszSlice24 := buf[192:200] // c.P27
	sszSlice25 := buf[200:208] // c.P29
	sszSlice26 := buf[208:216] // c.P30
	sszSlice27 := buf[216:224] // c.P31
	sszSlice28 := buf[224:232] // c.P32
	sszSlice29 := buf[232:240] // c.P33
	sszSlice30 := buf[240:248] // c.P34
	sszSlice31 := buf[248:256] // c.P35
	sszSlice32 := buf[256:264] // c.P36
	sszSlice33 := buf[264:272] // c.P37
	sszSlice34 := buf[272:280] // c.P38
	sszSlice35 := buf[280:288] // c.P39
	sszSlice36 := buf[288:296] // c.P40
	sszSlice37 := buf[296:304] // c.P41
	sszSlice38 := buf[304:312] // c.P42
	sszSlice39 := buf[312:320] // c.P43
	sszSlice40 := buf[320:328] // c.P44
	sszSlice41 := buf[328:336] // c.P45

	// Field 0: P00
	c.P00 = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: P01
	c.P01 = binary.LittleEndian.Uint64(sszSlice1)

	// Field 2: P02
	c.P02 = binary.LittleEndian.Uint64(sszSlice2)

	// Field 3: P03
	c.P03 = binary.LittleEndian.Uint64(sszSlice3)

	// Field 4: P04
	c.P04 = binary.LittleEndian.Uint64(sszSlice4)

	// Field 5: P05
	c.P05 = binary.LittleEndian.Uint64(sszSlice5)

	// Field 6: P06
	c.P06 = binary.LittleEndian.Uint64(sszSlice6)

	// Field 7: P07
	c.P07 = binary.LittleEndian.Uint64(sszSlice7)

	// Field 8: P11
	c.P11 = binary.LittleEndian.Uint64(sszSlice8)

	// Field 9: P12
	c.P12 = binary.LittleEndian.Uint64(sszSlice9)

	// Field 10: P13
	c.P13 = binary.LittleEndian.Uint64(sszSlice10)

	// Field 11: P14
	c.P14 = binary.LittleEndian.Uint64(sszSlice11)

	// Field 12: P15
	c.P15 = binary.LittleEndian.Uint64(sszSlice12)

	// Field 13: P16
	c.P16 = binary.LittleEndian.Uint64(sszSlice13)

	// Field 14: P17
	c.P17 = binary.LittleEndian.Uint64(sszSlice14)

	// Field 15: P18
	c.P18 = binary.LittleEndian.Uint64(sszSlice15)

	// Field 16: P19
	c.P19 = binary.LittleEndian.Uint64(sszSlice16)

	// Field 17: P20
	c.P20 = binary.LittleEndian.Uint64(sszSlice17)

	// Field 18: P21
	c.P21 = binary.LittleEndian.Uint64(sszSlice18)

	// Field 19: P22
	c.P22 = binary.LittleEndian.Uint64(sszSlice19)

	// Field 20: P23
	c.P23 = binary.LittleEndian.Uint64(sszSlice20)

	// Field 21: P24
	c.P24 = binary.LittleEndian.Uint64(sszSlice21)

	// Field 22: P25
	c.P25 = binary.LittleEndian.Uint64(sszSlice22)

	// Field 23: P26
	c.P26 = binary.LittleEndian.Uint64(sszSlice23)

	// Field 24: P27
	c.P27 = binary.LittleEndian.Uint64(sszSlice24)

	// Field 25: P29
	c.P29 = binary.LittleEndian.Uint64(sszSlice25)

	// Field 26: P30
	c.P30 = binary.LittleEndian.Uint64(sszSlice26)

	// Field 27: P31
	c.P31 = binary.LittleEndian.Uint64(sszSlice27)

	// Field 28: P32
	c.P32 = binary.LittleEndian.Uint64(sszSlice28)

	// Field 29: P33
	c.P33 = binary.LittleEndian.Uint64(sszSlice29)

	// Field 30: P34
	c.P34 = binary.LittleEndian.Uint64(sszSlice30)

	// Field 31: P35
	c.P35 = binary.LittleEndian.Uint64(sszSlice31)

	// Field 32: P36
	c.P36 = binary.LittleEndian.Uint64(sszSlice32)

	// Field 33: P37
	c.P37 = binary.LittleEndian.Uint64(sszSlice33)

	// Field 34: P38
	c.P38 = binary.LittleEndian.Uint64(sszSlice34)

	// Field 35: P39
	c.P39 = binary.LittleEndian.Uint64(sszSlice35)

	// Field 36: P40
	c.P40 = binary.LittleEndian.Uint64(sszSlice36)

	// Field 37: P41
	c.P41 = binary.LittleEndian.Uint64(sszSlice37)

	// Field 38: P42
	c.P42 = binary.LittleEndian.Uint64(sszSlice38)

	// Field 39: P43
	c.P43 = binary.LittleEndian.Uint64(sszSlice39)

	// Field 40: P44
	c.P44 = binary.LittleEndian.Uint64(sszSlice40)

	// Field 41: P45
	c.P45 = binary.LittleEndian.Uint64(sszSlice41)
	return err
}

func (c *SampleBeaconStateShape) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleBeaconStateShape) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleBeaconStateShape = []byte{0b11111111, 0b11111000, 0b11111111, 0b11101111, 0b11111111, 0b00111111}

func (c *SampleBeaconStateShape) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBeaconStateShape) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: P00
	hh.PutUint64(c.P00)
	// Position 1: P01
	hh.PutUint64(c.P01)
	// Position 2: P02
	hh.PutUint64(c.P02)
	// Position 3: P03
	hh.PutUint64(c.P03)
	// Position 4: P04
	hh.PutUint64(c.P04)
	// Position 5: P05
	hh.PutUint64(c.P05)
	// Position 6: P06
	hh.PutUint64(c.P06)
	// Position 7: P07
	hh.PutUint64(c.P07)
	// Position 8: inactive (zero chunk)
	hh.PutBool(false)
	// Position 9: inactive (zero chunk)
	hh.PutBool(false)
	// Position 10: inactive (zero chunk)
	hh.PutBool(false)
	// Position 11: P11
	hh.PutUint64(c.P11)
	// Position 12: P12
	hh.PutUint64(c.P12)
	// Position 13: P13
	hh.PutUint64(c.P13)
	// Position 14: P14
	hh.PutUint64(c.P14)
	// Position 15: P15
	hh.PutUint64(c.P15)
	// Position 16: P16
	hh.PutUint64(c.P16)
	// Position 17: P17
	hh.PutUint64(c.P17)
	// Position 18: P18
	hh.PutUint64(c.P18)
	// Position 19: P19
	hh.PutUint64(c.P19)
	// Position 20: P20
	hh.PutUint64(c.P20)
	// Position 21: P21
	hh.PutUint64(c.P21)
	// Position 22: P22
	hh.PutUint64(c.P22)
	// Position 23: P23
	hh.PutUint64(c.P23)
	// Position 24: P24
	hh.PutUint64(c.P24)
	// Position 25: P25
	hh.PutUint64(c.P25)
	// Position 26: P26
	hh.PutUint64(c.P26)
	// Position 27: P27
	hh.PutUint64(c.P27)
	// Position 28: inactive (zero chunk)
	hh.PutBool(false)
	// Position 29: P29
	hh.PutUint64(c.P29)
	// Position 30: P30
	hh.PutUint64(c.P30)
	// Position 31: P31
	hh.PutUint64(c.P31)
	// Position 32: P32
	hh.PutUint64(c.P32)
	// Position 33: P33
	hh.PutUint64(c.P33)
	// Position 34: P34
	hh.PutUint64(c.P34)
	// Position 35: P35
	hh.PutUint64(c.P35)
	// Position 36: P36
	hh.PutUint64(c.P36)
	// Position 37: P37
	hh.PutUint64(c.P37)
	// Position 38: P38
	hh.PutUint64(c.P38)
	// Position 39: P39
	hh.PutUint64(c.P39)
	// Position 40: P40
	hh.PutUint64(c.P40)
	// Position 41: P41
	hh.PutUint64(c.P41)
	// Position 42: P42
	hh.PutUint64(c.P42)
	// Position 43: P43
	hh.PutUint64(c.P43)
	// Position 44: P44
	hh.PutUint64(c.P44)
	// Position 45: P45
	hh.PutUint64(c.P45)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleBeaconStateShape)
	return nil
}

func (c *SampleBitList16) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *SampleBitList16) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBitList16) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 16 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *SampleBitList16) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 16); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *SampleBitList16) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBitList16) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 16)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBitList8) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *SampleBitList8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBitList8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *SampleBitList8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 8); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *SampleBitList8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBitList8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 8)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBitListField) SizeSSZ() int {
	size := 5
	size += len(c.Flags)
	return size
}

func (c *SampleBitListField) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBitListField) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 5

	// Field 0: Head
	dst = append(dst, c.Head)

	// Field 1: Flags
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Flags)

	// Field 1: Flags
	if len(c.Flags) > 12 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Flags...)
	return dst, err
}

func (c *SampleBitListField) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 5 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Head

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.Flags
	if sszVarOffset1 != 5 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Flags

	// Field 0: Head
	c.Head = sszSlice0[0]

	// Field 1: Flags
	if err = ssz.ValidateBitlist(sszSlice1, 12); err != nil {
		return fmt.Errorf("Flags: %w", err)
	}
	c.Flags = append([]byte{}, go_bitfield.Bitlist(sszSlice1)...)
	return err
}

func (c *SampleBitListField) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBitListField) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head
	hh.PutUint8(c.Head)
	// Field 1: Flags
	if len(c.Flags) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.Flags, 12)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBitVector12) SizeSSZ() int {
	size := 2

	return size
}

func (c *SampleBitVector12) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBitVector12) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 2 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *SampleBitVector12) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 2 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 2)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *SampleBitVector12) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBitVector12) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 2 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBitVector4) SizeSSZ() int {
	size := 1

	return size
}

func (c *SampleBitVector4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBitVector4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len([]byte(c.A)) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, []byte(c.A)...)

	return dst, err
}

func (c *SampleBitVector4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 1)
	c.A = append(c.A, go_bitfield.Bitvector4(sszSlice0)...)
	return err
}

func (c *SampleBitVector4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBitVector4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len([]byte(c.A)) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes([]byte(c.A))
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBitVector64) SizeSSZ() int {
	size := 8

	return size
}

func (c *SampleBitVector64) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBitVector64) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len([]byte(c.A)) != 8 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, []byte(c.A)...)

	return dst, err
}

func (c *SampleBitVector64) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 8 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 8)
	c.A = append(c.A, go_bitfield.Bitvector64(sszSlice0)...)
	return err
}

func (c *SampleBitVector64) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBitVector64) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len([]byte(c.A)) != 8 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes([]byte(c.A))
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBitVector8) SizeSSZ() int {
	size := 1

	return size
}

func (c *SampleBitVector8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBitVector8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len([]byte(c.A)) != 1 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, []byte(c.A)...)

	return dst, err
}

func (c *SampleBitVector8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 1)
	c.A = append(c.A, go_bitfield.Bitvector8(sszSlice0)...)
	return err
}

func (c *SampleBitVector8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBitVector8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len([]byte(c.A)) != 1 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes([]byte(c.A))
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBooleanList8) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *SampleBooleanList8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBooleanList8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		if o {
			dst = append(dst, 1)
		} else {
			dst = append(dst, 0)
		}
	}
	return dst, err
}

func (c *SampleBooleanList8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%1 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 1: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 1
		if numElem > 8 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 8: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]bool, numElem)
		for i := 0; i < numElem; i++ {
			var tmp bool

			tmpSlice := sszSlice0[i*1 : (1+i)*1]
			if tmpSlice[0] > 1 {
				return ssz.ErrInvalidSerialization
			}
			if tmpSlice[0] == 1 {
				tmp = true
			} else {
				tmp = false
			}
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleBooleanList8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBooleanList8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 8 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendBool(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(8, numItems, 1))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBooleanVector8) SizeSSZ() int {
	size := 8

	return size
}

func (c *SampleBooleanVector8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBooleanVector8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 8 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		if o {
			dst = append(dst, 1)
		} else {
			dst = append(dst, 0)
		}
	}

	return dst, err
}

func (c *SampleBooleanVector8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 8 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.A

	// Field 0: A
	{
		c.A = make([]bool, 8)
		for i := 0; i < 8; i++ {
			var tmp bool

			tmpSlice := sszSlice0[i*1 : (1+i)*1]
			if tmpSlice[0] > 1 {
				return ssz.ErrInvalidSerialization
			}
			if tmpSlice[0] == 1 {
				tmp = true
			} else {
				tmp = false
			}
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleBooleanVector8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBooleanVector8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 8 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendBool(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBoundedListField) SizeSSZ() int {
	size := 12
	size += len(c.Body) * 2
	return size
}

func (c *SampleBoundedListField) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBoundedListField) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 12

	// Field 0: Head
	dst = binary.LittleEndian.AppendUint64(dst, c.Head)

	// Field 1: Body
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Body) * 2

	// Field 1: Body
	if len(c.Body) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Body {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *SampleBoundedListField) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 12 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.Head

	sszVarOffset1 := ssz.ReadOffset(buf[8:12]) // c.Body
	if sszVarOffset1 != 12 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Body

	// Field 0: Head
	c.Head = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Body
	{
		if len(sszSlice1)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Body length is %d, which is not a multiple of 2: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.Body has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.Body = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice1[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Body[i] = tmp
		}
	}
	return err
}

func (c *SampleBoundedListField) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleBoundedListField) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleBoundedListField = []byte{0b00000101}

func (c *SampleBoundedListField) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBoundedListField) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Head
	hh.PutUint64(c.Head)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Body
	{
		if len(c.Body) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Body {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Body))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
	}
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleBoundedListField)
	return nil
}

func (c *SampleByteList32) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *SampleByteList32) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleByteList32) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 32 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *SampleByteList32) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *SampleByteList32) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleByteList32) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 32 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (32*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *SampleBytes32List8) SizeSSZ() int {
	size := 4
	size += len(c.A) * 32
	return size
}

func (c *SampleBytes32List8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBytes32List8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 32

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		if len(o) != 32 {
			return nil, ssz.ErrBytesLength
		}
		dst = append(dst, o...)
	}
	return dst, err
}

func (c *SampleBytes32List8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%32 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 32: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 32
		if numElem > 8 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 8: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([][]byte, numElem)
		for i := 0; i < numElem; i++ {
			var tmp []byte

			tmpSlice := sszSlice0[i*32 : (1+i)*32]
			tmp = make([]byte, 0, 32)
			tmp = append(tmp, tmpSlice...)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleBytes32List8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBytes32List8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 8 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if len(o) != 32 {
				return ssz.ErrBytesLength
			}
			hh.Append(o)
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 8)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBytes32ProgressiveList) SizeSSZ() int {
	size := 4
	size += len(c.A) * 32
	return size
}

func (c *SampleBytes32ProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBytes32ProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 32

	// Field 0: A
	for _, o := range c.A {
		if len(o) != 32 {
			return nil, ssz.ErrBytesLength
		}
		dst = append(dst, o...)
	}
	return dst, err
}

func (c *SampleBytes32ProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%32 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 32: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 32
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([][]byte, numElem)
		for i := 0; i < numElem; i++ {
			var tmp []byte

			tmpSlice := sszSlice0[i*32 : (1+i)*32]
			tmp = make([]byte, 0, 32)
			tmp = append(tmp, tmpSlice...)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleBytes32ProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBytes32ProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			if len(o) != 32 {
				return ssz.ErrBytesLength
			}
			hh.Append(o)
		}
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBytes32Vector2) SizeSSZ() int {
	size := 64

	return size
}

func (c *SampleBytes32Vector2) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBytes32Vector2) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 2 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		if len(o) != 32 {
			return nil, ssz.ErrBytesLength
		}
		dst = append(dst, o...)
	}

	return dst, err
}

func (c *SampleBytes32Vector2) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 64 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:64] // c.A

	// Field 0: A
	{
		c.A = make([][]byte, 2)
		for i := 0; i < 2; i++ {
			var tmp []byte

			tmpSlice := sszSlice0[i*32 : (1+i)*32]
			tmp = make([]byte, 0, 32)
			tmp = append(tmp, tmpSlice...)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleBytes32Vector2) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBytes32Vector2) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 2 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if len(o) != 32 {
				return ssz.ErrBytesLength
			}
			hh.Append(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleBytesThenFlag) SizeSSZ() int {
	size := 5
	size += len(c.Data)
	return size
}

func (c *SampleBytesThenFlag) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleBytesThenFlag) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 5

	// Field 0: Data
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Data)

	// Field 1: Flag
	if c.Flag {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	// Field 0: Data
	if len(c.Data) > 1 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Data...)
	return dst, err
}

func (c *SampleBytesThenFlag) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 5 {
		return ssz.ErrSize
	}

	sszSlice1 := buf[4:5] // c.Flag

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.Data
	if sszVarOffset0 != 5 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.Data

	// Field 0: Data
	c.Data = append([]byte{}, sszSlice0...)

	// Field 1: Flag
	if sszSlice1[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice1[0] == 1 {
		c.Flag = true
	} else {
		c.Flag = false
	}
	return err
}

func (c *SampleBytesThenFlag) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleBytesThenFlag) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Data

	{
		if len(c.Data) > 1 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Data)
		numItems := uint64(len(c.Data))
		hh.MerkleizeWithMixin(subIndx, numItems, (1*1+31)/32)
	}

	// Field 1: Flag
	hh.PutBool(c.Flag)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleCircle) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleCircle) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleCircle) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Radius
	dst = binary.LittleEndian.AppendUint16(dst, c.Radius)

	// Field 1: Color
	dst = append(dst, c.Color)

	return dst, err
}

func (c *SampleCircle) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.Radius
	sszSlice1 := buf[2:3] // c.Color

	// Field 0: Radius
	c.Radius = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Color
	c.Color = sszSlice1[0]
	return err
}

func (c *SampleCircle) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleCircle) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleCircle = []byte{0b00000110}

func (c *SampleCircle) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleCircle) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: inactive (zero chunk)
	hh.PutBool(false)
	// Position 1: Radius
	hh.PutUint16(c.Radius)
	// Position 2: Color
	hh.PutUint8(c.Color)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleCircle)
	return nil
}

func (c *SampleContainerWithProgressiveList) SizeSSZ() int {
	size := 7
	size += len(c.B) * 8
	return size
}

func (c *SampleContainerWithProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleContainerWithProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 7

	// Field 0: A
	dst = binary.LittleEndian.AppendUint16(dst, c.A)

	// Field 1: B
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.B) * 8

	// Field 2: C
	dst = append(dst, c.C)

	// Field 1: B
	for _, o := range c.B {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *SampleContainerWithProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 7 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.A
	sszSlice2 := buf[6:7] // c.C

	sszVarOffset1 := ssz.ReadOffset(buf[2:6]) // c.B
	if sszVarOffset1 != 7 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.B

	// Field 0: A
	c.A = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: B
	{
		if len(sszSlice1)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.B length is %d, which is not a multiple of 8: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 8
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.B has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.B = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice1[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.B[i] = tmp
		}
	}

	// Field 2: C
	c.C = sszSlice2[0]
	return err
}

func (c *SampleContainerWithProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleContainerWithProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint16(c.A)
	// Field 1: B
	{
		subIndx := hh.Index()
		for _, o := range c.B {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.B)))
	}
	// Field 2: C
	hh.PutUint8(c.C)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleDefaultedShape) SizeSSZ() int {
	size := 12
	size += len(c.Flags)
	return size
}

func (c *SampleDefaultedShape) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleDefaultedShape) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 12

	// Field 0: Weight
	dst = binary.LittleEndian.AppendUint64(dst, c.Weight)

	// Field 1: Flags
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Flags)

	// Field 1: Flags
	dst = append(dst, c.Flags...)
	return dst, err
}

func (c *SampleDefaultedShape) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 12 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.Weight

	sszVarOffset1 := ssz.ReadOffset(buf[8:12]) // c.Flags
	if sszVarOffset1 != 12 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Flags

	// Field 0: Weight
	c.Weight = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Flags
	if err = ssz.ValidateProgressiveBitlist(sszSlice1); err != nil {
		return fmt.Errorf("Flags: %w", err)
	}
	c.Flags = append([]byte{}, go_bitfield.Bitlist(sszSlice1)...)
	return err
}

func (c *SampleDefaultedShape) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleDefaultedShape) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleDefaultedShape = []byte{0b00000101}

func (c *SampleDefaultedShape) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleDefaultedShape) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Weight
	hh.PutUint64(c.Weight)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Flags
	if len(c.Flags) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutProgressiveBitlist(c.Flags)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleDefaultedShape)
	return nil
}

func (c *SampleFifthLevelOpened) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleFifthLevelOpened) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleFifthLevelOpened) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: First
	dst = binary.LittleEndian.AppendUint16(dst, c.First)

	// Field 1: Last
	dst = append(dst, c.Last)

	return dst, err
}

func (c *SampleFifthLevelOpened) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.First
	sszSlice1 := buf[2:3] // c.Last

	// Field 0: First
	c.First = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Last
	c.Last = sszSlice1[0]
	return err
}

func (c *SampleFifthLevelOpened) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleFifthLevelOpened) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleFifthLevelOpened = []byte{0b00000001, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00100000}

func (c *SampleFifthLevelOpened) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleFifthLevelOpened) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: First
	hh.PutUint16(c.First)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: inactive (zero chunk)
	hh.PutBool(false)
	// Position 3: inactive (zero chunk)
	hh.PutBool(false)
	// Position 4: inactive (zero chunk)
	hh.PutBool(false)
	// Position 5: inactive (zero chunk)
	hh.PutBool(false)
	// Position 6: inactive (zero chunk)
	hh.PutBool(false)
	// Position 7: inactive (zero chunk)
	hh.PutBool(false)
	// Position 8: inactive (zero chunk)
	hh.PutBool(false)
	// Position 9: inactive (zero chunk)
	hh.PutBool(false)
	// Position 10: inactive (zero chunk)
	hh.PutBool(false)
	// Position 11: inactive (zero chunk)
	hh.PutBool(false)
	// Position 12: inactive (zero chunk)
	hh.PutBool(false)
	// Position 13: inactive (zero chunk)
	hh.PutBool(false)
	// Position 14: inactive (zero chunk)
	hh.PutBool(false)
	// Position 15: inactive (zero chunk)
	hh.PutBool(false)
	// Position 16: inactive (zero chunk)
	hh.PutBool(false)
	// Position 17: inactive (zero chunk)
	hh.PutBool(false)
	// Position 18: inactive (zero chunk)
	hh.PutBool(false)
	// Position 19: inactive (zero chunk)
	hh.PutBool(false)
	// Position 20: inactive (zero chunk)
	hh.PutBool(false)
	// Position 21: inactive (zero chunk)
	hh.PutBool(false)
	// Position 22: inactive (zero chunk)
	hh.PutBool(false)
	// Position 23: inactive (zero chunk)
	hh.PutBool(false)
	// Position 24: inactive (zero chunk)
	hh.PutBool(false)
	// Position 25: inactive (zero chunk)
	hh.PutBool(false)
	// Position 26: inactive (zero chunk)
	hh.PutBool(false)
	// Position 27: inactive (zero chunk)
	hh.PutBool(false)
	// Position 28: inactive (zero chunk)
	hh.PutBool(false)
	// Position 29: inactive (zero chunk)
	hh.PutBool(false)
	// Position 30: inactive (zero chunk)
	hh.PutBool(false)
	// Position 31: inactive (zero chunk)
	hh.PutBool(false)
	// Position 32: inactive (zero chunk)
	hh.PutBool(false)
	// Position 33: inactive (zero chunk)
	hh.PutBool(false)
	// Position 34: inactive (zero chunk)
	hh.PutBool(false)
	// Position 35: inactive (zero chunk)
	hh.PutBool(false)
	// Position 36: inactive (zero chunk)
	hh.PutBool(false)
	// Position 37: inactive (zero chunk)
	hh.PutBool(false)
	// Position 38: inactive (zero chunk)
	hh.PutBool(false)
	// Position 39: inactive (zero chunk)
	hh.PutBool(false)
	// Position 40: inactive (zero chunk)
	hh.PutBool(false)
	// Position 41: inactive (zero chunk)
	hh.PutBool(false)
	// Position 42: inactive (zero chunk)
	hh.PutBool(false)
	// Position 43: inactive (zero chunk)
	hh.PutBool(false)
	// Position 44: inactive (zero chunk)
	hh.PutBool(false)
	// Position 45: inactive (zero chunk)
	hh.PutBool(false)
	// Position 46: inactive (zero chunk)
	hh.PutBool(false)
	// Position 47: inactive (zero chunk)
	hh.PutBool(false)
	// Position 48: inactive (zero chunk)
	hh.PutBool(false)
	// Position 49: inactive (zero chunk)
	hh.PutBool(false)
	// Position 50: inactive (zero chunk)
	hh.PutBool(false)
	// Position 51: inactive (zero chunk)
	hh.PutBool(false)
	// Position 52: inactive (zero chunk)
	hh.PutBool(false)
	// Position 53: inactive (zero chunk)
	hh.PutBool(false)
	// Position 54: inactive (zero chunk)
	hh.PutBool(false)
	// Position 55: inactive (zero chunk)
	hh.PutBool(false)
	// Position 56: inactive (zero chunk)
	hh.PutBool(false)
	// Position 57: inactive (zero chunk)
	hh.PutBool(false)
	// Position 58: inactive (zero chunk)
	hh.PutBool(false)
	// Position 59: inactive (zero chunk)
	hh.PutBool(false)
	// Position 60: inactive (zero chunk)
	hh.PutBool(false)
	// Position 61: inactive (zero chunk)
	hh.PutBool(false)
	// Position 62: inactive (zero chunk)
	hh.PutBool(false)
	// Position 63: inactive (zero chunk)
	hh.PutBool(false)
	// Position 64: inactive (zero chunk)
	hh.PutBool(false)
	// Position 65: inactive (zero chunk)
	hh.PutBool(false)
	// Position 66: inactive (zero chunk)
	hh.PutBool(false)
	// Position 67: inactive (zero chunk)
	hh.PutBool(false)
	// Position 68: inactive (zero chunk)
	hh.PutBool(false)
	// Position 69: inactive (zero chunk)
	hh.PutBool(false)
	// Position 70: inactive (zero chunk)
	hh.PutBool(false)
	// Position 71: inactive (zero chunk)
	hh.PutBool(false)
	// Position 72: inactive (zero chunk)
	hh.PutBool(false)
	// Position 73: inactive (zero chunk)
	hh.PutBool(false)
	// Position 74: inactive (zero chunk)
	hh.PutBool(false)
	// Position 75: inactive (zero chunk)
	hh.PutBool(false)
	// Position 76: inactive (zero chunk)
	hh.PutBool(false)
	// Position 77: inactive (zero chunk)
	hh.PutBool(false)
	// Position 78: inactive (zero chunk)
	hh.PutBool(false)
	// Position 79: inactive (zero chunk)
	hh.PutBool(false)
	// Position 80: inactive (zero chunk)
	hh.PutBool(false)
	// Position 81: inactive (zero chunk)
	hh.PutBool(false)
	// Position 82: inactive (zero chunk)
	hh.PutBool(false)
	// Position 83: inactive (zero chunk)
	hh.PutBool(false)
	// Position 84: inactive (zero chunk)
	hh.PutBool(false)
	// Position 85: Last
	hh.PutUint8(c.Last)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleFifthLevelOpened)
	return nil
}

func (c *SampleFlagThenBytes) SizeSSZ() int {
	size := 5
	size += len(c.Data)
	return size
}

func (c *SampleFlagThenBytes) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleFlagThenBytes) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 5

	// Field 0: Flag
	if c.Flag {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	// Field 1: Data
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Data)

	// Field 1: Data
	if len(c.Data) > 1 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Data...)
	return dst, err
}

func (c *SampleFlagThenBytes) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 5 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Flag

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.Data
	if sszVarOffset1 != 5 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Data

	// Field 0: Flag
	if sszSlice0[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice0[0] == 1 {
		c.Flag = true
	} else {
		c.Flag = false
	}

	// Field 1: Data
	c.Data = append([]byte{}, sszSlice1...)
	return err
}

func (c *SampleFlagThenBytes) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleFlagThenBytes) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Flag
	hh.PutBool(c.Flag)
	// Field 1: Data

	{
		if len(c.Data) > 1 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Data)
		numItems := uint64(len(c.Data))
		hh.MerkleizeWithMixin(subIndx, numItems, (1*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *SampleFourthLevelExact) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleFourthLevelExact) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleFourthLevelExact) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: First
	dst = binary.LittleEndian.AppendUint16(dst, c.First)

	// Field 1: Last
	dst = append(dst, c.Last)

	return dst, err
}

func (c *SampleFourthLevelExact) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.First
	sszSlice1 := buf[2:3] // c.Last

	// Field 0: First
	c.First = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Last
	c.Last = sszSlice1[0]
	return err
}

func (c *SampleFourthLevelExact) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleFourthLevelExact) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleFourthLevelExact = []byte{0b00000001, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00010000}

func (c *SampleFourthLevelExact) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleFourthLevelExact) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: First
	hh.PutUint16(c.First)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: inactive (zero chunk)
	hh.PutBool(false)
	// Position 3: inactive (zero chunk)
	hh.PutBool(false)
	// Position 4: inactive (zero chunk)
	hh.PutBool(false)
	// Position 5: inactive (zero chunk)
	hh.PutBool(false)
	// Position 6: inactive (zero chunk)
	hh.PutBool(false)
	// Position 7: inactive (zero chunk)
	hh.PutBool(false)
	// Position 8: inactive (zero chunk)
	hh.PutBool(false)
	// Position 9: inactive (zero chunk)
	hh.PutBool(false)
	// Position 10: inactive (zero chunk)
	hh.PutBool(false)
	// Position 11: inactive (zero chunk)
	hh.PutBool(false)
	// Position 12: inactive (zero chunk)
	hh.PutBool(false)
	// Position 13: inactive (zero chunk)
	hh.PutBool(false)
	// Position 14: inactive (zero chunk)
	hh.PutBool(false)
	// Position 15: inactive (zero chunk)
	hh.PutBool(false)
	// Position 16: inactive (zero chunk)
	hh.PutBool(false)
	// Position 17: inactive (zero chunk)
	hh.PutBool(false)
	// Position 18: inactive (zero chunk)
	hh.PutBool(false)
	// Position 19: inactive (zero chunk)
	hh.PutBool(false)
	// Position 20: inactive (zero chunk)
	hh.PutBool(false)
	// Position 21: inactive (zero chunk)
	hh.PutBool(false)
	// Position 22: inactive (zero chunk)
	hh.PutBool(false)
	// Position 23: inactive (zero chunk)
	hh.PutBool(false)
	// Position 24: inactive (zero chunk)
	hh.PutBool(false)
	// Position 25: inactive (zero chunk)
	hh.PutBool(false)
	// Position 26: inactive (zero chunk)
	hh.PutBool(false)
	// Position 27: inactive (zero chunk)
	hh.PutBool(false)
	// Position 28: inactive (zero chunk)
	hh.PutBool(false)
	// Position 29: inactive (zero chunk)
	hh.PutBool(false)
	// Position 30: inactive (zero chunk)
	hh.PutBool(false)
	// Position 31: inactive (zero chunk)
	hh.PutBool(false)
	// Position 32: inactive (zero chunk)
	hh.PutBool(false)
	// Position 33: inactive (zero chunk)
	hh.PutBool(false)
	// Position 34: inactive (zero chunk)
	hh.PutBool(false)
	// Position 35: inactive (zero chunk)
	hh.PutBool(false)
	// Position 36: inactive (zero chunk)
	hh.PutBool(false)
	// Position 37: inactive (zero chunk)
	hh.PutBool(false)
	// Position 38: inactive (zero chunk)
	hh.PutBool(false)
	// Position 39: inactive (zero chunk)
	hh.PutBool(false)
	// Position 40: inactive (zero chunk)
	hh.PutBool(false)
	// Position 41: inactive (zero chunk)
	hh.PutBool(false)
	// Position 42: inactive (zero chunk)
	hh.PutBool(false)
	// Position 43: inactive (zero chunk)
	hh.PutBool(false)
	// Position 44: inactive (zero chunk)
	hh.PutBool(false)
	// Position 45: inactive (zero chunk)
	hh.PutBool(false)
	// Position 46: inactive (zero chunk)
	hh.PutBool(false)
	// Position 47: inactive (zero chunk)
	hh.PutBool(false)
	// Position 48: inactive (zero chunk)
	hh.PutBool(false)
	// Position 49: inactive (zero chunk)
	hh.PutBool(false)
	// Position 50: inactive (zero chunk)
	hh.PutBool(false)
	// Position 51: inactive (zero chunk)
	hh.PutBool(false)
	// Position 52: inactive (zero chunk)
	hh.PutBool(false)
	// Position 53: inactive (zero chunk)
	hh.PutBool(false)
	// Position 54: inactive (zero chunk)
	hh.PutBool(false)
	// Position 55: inactive (zero chunk)
	hh.PutBool(false)
	// Position 56: inactive (zero chunk)
	hh.PutBool(false)
	// Position 57: inactive (zero chunk)
	hh.PutBool(false)
	// Position 58: inactive (zero chunk)
	hh.PutBool(false)
	// Position 59: inactive (zero chunk)
	hh.PutBool(false)
	// Position 60: inactive (zero chunk)
	hh.PutBool(false)
	// Position 61: inactive (zero chunk)
	hh.PutBool(false)
	// Position 62: inactive (zero chunk)
	hh.PutBool(false)
	// Position 63: inactive (zero chunk)
	hh.PutBool(false)
	// Position 64: inactive (zero chunk)
	hh.PutBool(false)
	// Position 65: inactive (zero chunk)
	hh.PutBool(false)
	// Position 66: inactive (zero chunk)
	hh.PutBool(false)
	// Position 67: inactive (zero chunk)
	hh.PutBool(false)
	// Position 68: inactive (zero chunk)
	hh.PutBool(false)
	// Position 69: inactive (zero chunk)
	hh.PutBool(false)
	// Position 70: inactive (zero chunk)
	hh.PutBool(false)
	// Position 71: inactive (zero chunk)
	hh.PutBool(false)
	// Position 72: inactive (zero chunk)
	hh.PutBool(false)
	// Position 73: inactive (zero chunk)
	hh.PutBool(false)
	// Position 74: inactive (zero chunk)
	hh.PutBool(false)
	// Position 75: inactive (zero chunk)
	hh.PutBool(false)
	// Position 76: inactive (zero chunk)
	hh.PutBool(false)
	// Position 77: inactive (zero chunk)
	hh.PutBool(false)
	// Position 78: inactive (zero chunk)
	hh.PutBool(false)
	// Position 79: inactive (zero chunk)
	hh.PutBool(false)
	// Position 80: inactive (zero chunk)
	hh.PutBool(false)
	// Position 81: inactive (zero chunk)
	hh.PutBool(false)
	// Position 82: inactive (zero chunk)
	hh.PutBool(false)
	// Position 83: inactive (zero chunk)
	hh.PutBool(false)
	// Position 84: Last
	hh.PutUint8(c.Last)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleFourthLevelExact)
	return nil
}

func (c *SampleLeadingGaps) SizeSSZ() int {
	size := 4

	return size
}

func (c *SampleLeadingGaps) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleLeadingGaps) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: C
	dst = binary.LittleEndian.AppendUint32(dst, c.C)

	return dst, err
}

func (c *SampleLeadingGaps) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 4 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:4] // c.C

	// Field 0: C
	c.C = binary.LittleEndian.Uint32(sszSlice0)
	return err
}

func (c *SampleLeadingGaps) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleLeadingGaps) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleLeadingGaps = []byte{0b00000100}

func (c *SampleLeadingGaps) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleLeadingGaps) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: inactive (zero chunk)
	hh.PutBool(false)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: C
	hh.PutUint32(c.C)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleLeadingGaps)
	return nil
}

func (c *SampleLeadingOffset) SizeSSZ() int {
	size := 8
	size += len(c.First) * 2
	return size
}

func (c *SampleLeadingOffset) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleLeadingOffset) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 8

	// Field 0: First
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.First) * 2

	// Field 1: Tail
	dst = binary.LittleEndian.AppendUint32(dst, c.Tail)

	// Field 0: First
	if len(c.First) > 5 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.First {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *SampleLeadingOffset) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 8 {
		return ssz.ErrSize
	}

	sszSlice1 := buf[4:8] // c.Tail

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.First
	if sszVarOffset0 != 8 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.First

	// Field 0: First
	{
		if len(sszSlice0)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.First length is %d, which is not a multiple of 2: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 2
		if numElem > 5 {
			return fmt.Errorf("ssz-max exceeded: c.First has %d elements, ssz-max is 5: %w", numElem, ssz.ErrListTooBig)
		}
		c.First = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice0[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.First[i] = tmp
		}
	}

	// Field 1: Tail
	c.Tail = binary.LittleEndian.Uint32(sszSlice1)
	return err
}

func (c *SampleLeadingOffset) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleLeadingOffset) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: First
	{
		if len(c.First) > 5 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.First {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.First))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(5, numItems, 2))
	}
	// Field 1: Tail
	hh.PutUint32(c.Tail)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleLevelBoundary) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleLevelBoundary) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleLevelBoundary) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: First
	dst = binary.LittleEndian.AppendUint16(dst, c.First)

	// Field 1: Last
	dst = append(dst, c.Last)

	return dst, err
}

func (c *SampleLevelBoundary) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.First
	sszSlice1 := buf[2:3] // c.Last

	// Field 0: First
	c.First = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Last
	c.Last = sszSlice1[0]
	return err
}

func (c *SampleLevelBoundary) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleLevelBoundary) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleLevelBoundary = []byte{0b00000001, 0b00000000, 0b00100000}

func (c *SampleLevelBoundary) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleLevelBoundary) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: First
	hh.PutUint16(c.First)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: inactive (zero chunk)
	hh.PutBool(false)
	// Position 3: inactive (zero chunk)
	hh.PutBool(false)
	// Position 4: inactive (zero chunk)
	hh.PutBool(false)
	// Position 5: inactive (zero chunk)
	hh.PutBool(false)
	// Position 6: inactive (zero chunk)
	hh.PutBool(false)
	// Position 7: inactive (zero chunk)
	hh.PutBool(false)
	// Position 8: inactive (zero chunk)
	hh.PutBool(false)
	// Position 9: inactive (zero chunk)
	hh.PutBool(false)
	// Position 10: inactive (zero chunk)
	hh.PutBool(false)
	// Position 11: inactive (zero chunk)
	hh.PutBool(false)
	// Position 12: inactive (zero chunk)
	hh.PutBool(false)
	// Position 13: inactive (zero chunk)
	hh.PutBool(false)
	// Position 14: inactive (zero chunk)
	hh.PutBool(false)
	// Position 15: inactive (zero chunk)
	hh.PutBool(false)
	// Position 16: inactive (zero chunk)
	hh.PutBool(false)
	// Position 17: inactive (zero chunk)
	hh.PutBool(false)
	// Position 18: inactive (zero chunk)
	hh.PutBool(false)
	// Position 19: inactive (zero chunk)
	hh.PutBool(false)
	// Position 20: inactive (zero chunk)
	hh.PutBool(false)
	// Position 21: Last
	hh.PutUint8(c.Last)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleLevelBoundary)
	return nil
}

func (c *SampleListVector3) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o) * 2
	}
	return size
}

func (c *SampleListVector3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleListVector3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o) * 2
	}

	// Field 0: A
	if len(c.A) != 3 {
		return nil, ssz.ErrBytesLength
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o) * 2
		}
	}
	for _, o := range c.A {
		if len(o) > 4 {
			return nil, ssz.ErrListTooBig
		}
		for _, oo := range o {
			dst = binary.LittleEndian.AppendUint16(dst, oo)
		}
	}
	return dst, err
}

func (c *SampleListVector3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0) < 4*3 {
			return fmt.Errorf("vector bytes too short to contain offsets when decoding c.A: %w", ssz.ErrSize)
		}
		startOffset := ssz.ReadOffset(sszSlice0[0:4])
		if startOffset != 4*3 {
			return fmt.Errorf("invalid initial offset %d when decoding c.A, expected %d: %w", startOffset, 4*3, ssz.ErrInvalidVariableOffset)
		}
		totalVarBytes := uint64(len(sszSlice0))
		c.A = make([][]uint16, 3)
		var tmpSlice []byte
		for i := uint64(0); i < 3; i++ {
			var tmp []uint16

			endOffset := totalVarBytes
			if i+1 != 3 {
				endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
				if totalVarBytes < endOffset {
					return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
				}
			}
			if endOffset < startOffset {
				return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
			}
			tmpSlice = sszSlice0[startOffset:endOffset]
			{
				if len(tmpSlice)%2 != 0 {
					return fmt.Errorf("misaligned bytes: tmp length is %d, which is not a multiple of 2: %w", len(tmpSlice), ssz.ErrIncorrectListSize)
				}
				numElem := len(tmpSlice) / 2
				if numElem > 4 {
					return fmt.Errorf("ssz-max exceeded: tmp has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
				}
				tmp = make([]uint16, numElem)
				for i := 0; i < numElem; i++ {
					var tmp2 uint16

					tmpSlice2 := tmpSlice[i*2 : (1+i)*2]
					tmp2 = binary.LittleEndian.Uint16(tmpSlice2)
					tmp[i] = tmp2
				}
			}
			c.A[i] = tmp
			startOffset = endOffset
		}
	}
	return err
}

func (c *SampleListVector3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleListVector3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 3 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			{
				if len(o) > 4 {
					return ssz.ErrListTooBig
				}
				subIndx := hh.Index()
				for _, oo := range o {
					hh.AppendUint16(oo)
				}
				hh.FillUpTo32()
				numItems := uint64(len(o))
				hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
			}
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleLoneOffset) SizeSSZ() int {
	size := 4
	size += len(c.Only) * 8
	return size
}

func (c *SampleLoneOffset) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleLoneOffset) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: Only
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Only) * 8

	// Field 0: Only
	if len(c.Only) > 6 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Only {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *SampleLoneOffset) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.Only
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.Only

	// Field 0: Only
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.Only length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 6 {
			return fmt.Errorf("ssz-max exceeded: c.Only has %d elements, ssz-max is 6: %w", numElem, ssz.ErrListTooBig)
		}
		c.Only = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.Only[i] = tmp
		}
	}
	return err
}

func (c *SampleLoneOffset) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleLoneOffset) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Only
	{
		if len(c.Only) > 6 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Only {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Only))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(6, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleMixedContainer) SizeSSZ() int {
	size := 16
	size += len(c.Body) * 8
	return size
}

func (c *SampleMixedContainer) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleMixedContainer) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 16

	// Field 0: Head
	dst = binary.LittleEndian.AppendUint64(dst, c.Head)

	// Field 1: Body
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Body) * 8

	// Field 2: Tail
	if len(c.Tail) != 4 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.Tail...)

	// Field 1: Body
	if len(c.Body) > 8 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Body {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *SampleMixedContainer) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 16 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]   // c.Head
	sszSlice2 := buf[12:16] // c.Tail

	sszVarOffset1 := ssz.ReadOffset(buf[8:12]) // c.Body
	if sszVarOffset1 != 16 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Body

	// Field 0: Head
	c.Head = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Body
	{
		if len(sszSlice1)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.Body length is %d, which is not a multiple of 8: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 8
		if numElem > 8 {
			return fmt.Errorf("ssz-max exceeded: c.Body has %d elements, ssz-max is 8: %w", numElem, ssz.ErrListTooBig)
		}
		c.Body = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice1[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.Body[i] = tmp
		}
	}

	// Field 2: Tail
	c.Tail = make([]byte, 0, 4)
	c.Tail = append(c.Tail, sszSlice2...)
	return err
}

func (c *SampleMixedContainer) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleMixedContainer) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head
	hh.PutUint64(c.Head)
	// Field 1: Body
	{
		if len(c.Body) > 8 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Body {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Body))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(8, numItems, 8))
	}
	// Field 2: Tail
	if len(c.Tail) != 4 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.Tail)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleMultipleGaps) SizeSSZ() int {
	size := 7

	return size
}

func (c *SampleMultipleGaps) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleMultipleGaps) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = append(dst, c.A)

	// Field 1: B
	dst = binary.LittleEndian.AppendUint16(dst, c.B)

	// Field 2: C
	dst = binary.LittleEndian.AppendUint32(dst, c.C)

	return dst, err
}

func (c *SampleMultipleGaps) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 7 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A
	sszSlice1 := buf[1:3] // c.B
	sszSlice2 := buf[3:7] // c.C

	// Field 0: A
	c.A = sszSlice0[0]

	// Field 1: B
	c.B = binary.LittleEndian.Uint16(sszSlice1)

	// Field 2: C
	c.C = binary.LittleEndian.Uint32(sszSlice2)
	return err
}

func (c *SampleMultipleGaps) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleMultipleGaps) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleMultipleGaps = []byte{0b00101001}

func (c *SampleMultipleGaps) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleMultipleGaps) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: A
	hh.PutUint8(c.A)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: inactive (zero chunk)
	hh.PutBool(false)
	// Position 3: B
	hh.PutUint16(c.B)
	// Position 4: inactive (zero chunk)
	hh.PutBool(false)
	// Position 5: C
	hh.PutUint32(c.C)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleMultipleGaps)
	return nil
}

func (c *SampleNestedOffsets) SizeSSZ() int {
	size := 9
	if c.Inner == nil {
		c.Inner = new(SampleNestedOffsetsInner)
	}
	size += c.Inner.SizeSSZ()
	return size
}

func (c *SampleNestedOffsets) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleNestedOffsets) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 9

	// Field 0: Head
	dst = append(dst, c.Head)

	// Field 1: Inner
	if c.Inner == nil {
		c.Inner = new(SampleNestedOffsetsInner)
	}
	dst = ssz.WriteOffset(dst, offset)
	offset += c.Inner.SizeSSZ()

	// Field 2: Tail
	dst = binary.LittleEndian.AppendUint32(dst, c.Tail)

	// Field 1: Inner
	if dst, err = c.Inner.MarshalSSZTo(dst); err != nil {
		return nil, fmt.Errorf("Inner: %w", err)
	}
	return dst, err
}

func (c *SampleNestedOffsets) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 9 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Head
	sszSlice2 := buf[5:9] // c.Tail

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.Inner
	if sszVarOffset1 != 9 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Inner

	// Field 0: Head
	c.Head = sszSlice0[0]

	// Field 1: Inner
	c.Inner = new(SampleNestedOffsetsInner)
	if err = c.Inner.UnmarshalSSZ(sszSlice1); err != nil {
		return fmt.Errorf("Inner: %w", err)
	}

	// Field 2: Tail
	c.Tail = binary.LittleEndian.Uint32(sszSlice2)
	return err
}

func (c *SampleNestedOffsets) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleNestedOffsets) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head
	hh.PutUint8(c.Head)
	// Field 1: Inner
	if err := c.Inner.HashTreeRootWith(hh); err != nil {
		return fmt.Errorf("Inner: %w", err)
	}
	// Field 2: Tail
	hh.PutUint32(c.Tail)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleNestedOffsetsInner) SizeSSZ() int {
	size := 6
	size += len(c.Items) * 2
	return size
}

func (c *SampleNestedOffsetsInner) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleNestedOffsetsInner) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 6

	// Field 0: Tag
	dst = binary.LittleEndian.AppendUint16(dst, c.Tag)

	// Field 1: Items
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Items) * 2

	// Field 1: Items
	if len(c.Items) > 5 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Items {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *SampleNestedOffsetsInner) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 6 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.Tag

	sszVarOffset1 := ssz.ReadOffset(buf[2:6]) // c.Items
	if sszVarOffset1 != 6 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Items

	// Field 0: Tag
	c.Tag = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Items
	{
		if len(sszSlice1)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Items length is %d, which is not a multiple of 2: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 2
		if numElem > 5 {
			return fmt.Errorf("ssz-max exceeded: c.Items has %d elements, ssz-max is 5: %w", numElem, ssz.ErrListTooBig)
		}
		c.Items = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice1[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Items[i] = tmp
		}
	}
	return err
}

func (c *SampleNestedOffsetsInner) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleNestedOffsetsInner) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Tag
	hh.PutUint16(c.Tag)
	// Field 1: Items
	{
		if len(c.Items) > 5 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Items {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Items))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(5, numItems, 2))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleNestedProgressiveList) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o) * 2
	}
	return size
}

func (c *SampleNestedProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleNestedProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o) * 2
	}

	// Field 0: A
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o) * 2
		}
	}
	for _, o := range c.A {
		for _, oo := range o {
			dst = binary.LittleEndian.AppendUint16(dst, oo)
		}
	}
	return dst, err
}

func (c *SampleNestedProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 1048576 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 1048576: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]uint16, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp []uint16

				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				{
					if len(tmpSlice)%2 != 0 {
						return fmt.Errorf("misaligned bytes: tmp length is %d, which is not a multiple of 2: %w", len(tmpSlice), ssz.ErrIncorrectListSize)
					}
					numElem := len(tmpSlice) / 2
					if numElem > 1048576 {
						return fmt.Errorf("ssz-max exceeded: tmp has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
					}
					tmp = make([]uint16, numElem)
					for i := 0; i < numElem; i++ {
						var tmp2 uint16

						tmpSlice2 := tmpSlice[i*2 : (1+i)*2]
						tmp2 = binary.LittleEndian.Uint16(tmpSlice2)
						tmp[i] = tmp2
					}
				}
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]uint16, 0)
		}
	}
	return err
}

func (c *SampleNestedProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleNestedProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			{
				subIndx := hh.Index()
				for _, oo := range o {
					hh.AppendUint16(oo)
				}
				hh.FillUpTo32()
				hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(o)))
			}
		}
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleOneField) SizeSSZ() int {
	size := 2

	return size
}

func (c *SampleOneField) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleOneField) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = binary.LittleEndian.AppendUint16(dst, c.A)

	return dst, err
}

func (c *SampleOneField) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 2 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.A

	// Field 0: A
	c.A = binary.LittleEndian.Uint16(sszSlice0)
	return err
}

func (c *SampleOneField) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleOneField) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleOneField = []byte{0b00000001}

func (c *SampleOneField) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleOneField) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: A
	hh.PutUint16(c.A)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleOneField)
	return nil
}

func (c *SampleOuterShape) SizeSSZ() int {
	size := 4

	return size
}

func (c *SampleOuterShape) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleOuterShape) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Head
	dst = append(dst, c.Head)

	// Field 1: Inner
	if c.Inner == nil {
		c.Inner = new(SampleOuterShapeInner)
	}
	if dst, err = c.Inner.MarshalSSZTo(dst); err != nil {
		return nil, fmt.Errorf("Inner: %w", err)
	}

	return dst, err
}

func (c *SampleOuterShape) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 4 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Head
	sszSlice1 := buf[1:4] // c.Inner

	// Field 0: Head
	c.Head = sszSlice0[0]

	// Field 1: Inner
	c.Inner = new(SampleOuterShapeInner)
	if err = c.Inner.UnmarshalSSZ(sszSlice1); err != nil {
		return fmt.Errorf("Inner: %w", err)
	}
	return err
}

func (c *SampleOuterShape) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleOuterShape) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleOuterShape = []byte{0b00000101}

func (c *SampleOuterShape) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleOuterShape) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Head
	hh.PutUint8(c.Head)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Inner
	if err := c.Inner.HashTreeRootWith(hh); err != nil {
		return fmt.Errorf("Inner: %w", err)
	}
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleOuterShape)
	return nil
}

func (c *SampleOuterShapeInner) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleOuterShapeInner) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleOuterShapeInner) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: X
	dst = binary.LittleEndian.AppendUint16(dst, c.X)

	// Field 1: Y
	dst = append(dst, c.Y)

	return dst, err
}

func (c *SampleOuterShapeInner) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.X
	sszSlice1 := buf[2:3] // c.Y

	// Field 0: X
	c.X = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Y
	c.Y = sszSlice1[0]
	return err
}

func (c *SampleOuterShapeInner) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleOuterShapeInner) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleOuterShapeInner = []byte{0b00000101}

func (c *SampleOuterShapeInner) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleOuterShapeInner) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: X
	hh.PutUint16(c.X)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Y
	hh.PutUint8(c.Y)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleOuterShapeInner)
	return nil
}

func (c *SampleProgressiveByteList) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *SampleProgressiveByteList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleProgressiveByteList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	dst = append(dst, c.A...)
	return dst, err
}

func (c *SampleProgressiveByteList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *SampleProgressiveByteList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleProgressiveByteList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleProgressiveFields) SizeSSZ() int {
	size := 16
	size += len(c.Numbers) * 8
	size += len(c.Flags)
	return size
}

func (c *SampleProgressiveFields) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleProgressiveFields) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 16

	// Field 0: Head
	dst = binary.LittleEndian.AppendUint64(dst, c.Head)

	// Field 1: Numbers
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Numbers) * 8

	// Field 2: Flags
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Flags)

	// Field 1: Numbers
	for _, o := range c.Numbers {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}

	// Field 2: Flags
	dst = append(dst, c.Flags...)
	return dst, err
}

func (c *SampleProgressiveFields) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 16 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.Head

	sszVarOffset1 := ssz.ReadOffset(buf[8:12]) // c.Numbers
	if sszVarOffset1 != 16 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszVarOffset2 := ssz.ReadOffset(buf[12:16]) // c.Flags
	if sszVarOffset2 > size || sszVarOffset2 < sszVarOffset1 {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:sszVarOffset2] // c.Numbers
	sszSlice2 := buf[sszVarOffset2:]              // c.Flags

	// Field 0: Head
	c.Head = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Numbers
	{
		if len(sszSlice1)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.Numbers length is %d, which is not a multiple of 8: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 8
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.Numbers has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.Numbers = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice1[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.Numbers[i] = tmp
		}
	}

	// Field 2: Flags
	if err = ssz.ValidateProgressiveBitlist(sszSlice2); err != nil {
		return fmt.Errorf("Flags: %w", err)
	}
	c.Flags = append([]byte{}, go_bitfield.Bitlist(sszSlice2)...)
	return err
}

func (c *SampleProgressiveFields) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleProgressiveFields) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleProgressiveFields = []byte{0b00000111}

func (c *SampleProgressiveFields) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleProgressiveFields) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Head
	hh.PutUint64(c.Head)
	// Position 1: Numbers
	{
		subIndx := hh.Index()
		for _, o := range c.Numbers {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.Numbers)))
	}
	// Position 2: Flags
	if len(c.Flags) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutProgressiveBitlist(c.Flags)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleProgressiveFields)
	return nil
}

func (c *SampleProgressiveFlagThenBytes) SizeSSZ() int {
	size := 5
	size += len(c.Data)
	return size
}

func (c *SampleProgressiveFlagThenBytes) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleProgressiveFlagThenBytes) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 5

	// Field 0: Flag
	if c.Flag {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	// Field 1: Data
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Data)

	// Field 1: Data
	if len(c.Data) > 1 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Data...)
	return dst, err
}

func (c *SampleProgressiveFlagThenBytes) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 5 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Flag

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.Data
	if sszVarOffset1 != 5 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Data

	// Field 0: Flag
	if sszSlice0[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice0[0] == 1 {
		c.Flag = true
	} else {
		c.Flag = false
	}

	// Field 1: Data
	c.Data = append([]byte{}, sszSlice1...)
	return err
}

func (c *SampleProgressiveFlagThenBytes) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleProgressiveFlagThenBytes) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleProgressiveFlagThenBytes = []byte{0b00000011}

func (c *SampleProgressiveFlagThenBytes) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleProgressiveFlagThenBytes) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Flag
	hh.PutBool(c.Flag)
	// Position 1: Data

	{
		if len(c.Data) > 1 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Data)
		numItems := uint64(len(c.Data))
		hh.MerkleizeWithMixin(subIndx, numItems, (1*1+31)/32)
	}

	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleProgressiveFlagThenBytes)
	return nil
}

func (c *SampleSpacedFields) SizeSSZ() int {
	size := 13
	size += len(c.First) * 2
	size += len(c.Second) * 2
	return size
}

func (c *SampleSpacedFields) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleSpacedFields) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 13

	// Field 0: Head
	dst = append(dst, c.Head)

	// Field 1: First
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.First) * 2

	// Field 2: Middle
	dst = binary.LittleEndian.AppendUint32(dst, c.Middle)

	// Field 3: Second
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Second) * 2

	// Field 1: First
	if len(c.First) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.First {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}

	// Field 3: Second
	if len(c.Second) > 4 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Second {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *SampleSpacedFields) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 13 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Head
	sszSlice2 := buf[5:9] // c.Middle

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.First
	if sszVarOffset1 != 13 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszVarOffset3 := ssz.ReadOffset(buf[9:13]) // c.Second
	if sszVarOffset3 > size || sszVarOffset3 < sszVarOffset1 {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:sszVarOffset3] // c.First
	sszSlice3 := buf[sszVarOffset3:]              // c.Second

	// Field 0: Head
	c.Head = sszSlice0[0]

	// Field 1: First
	{
		if len(sszSlice1)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.First length is %d, which is not a multiple of 2: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.First has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.First = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice1[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.First[i] = tmp
		}
	}

	// Field 2: Middle
	c.Middle = binary.LittleEndian.Uint32(sszSlice2)

	// Field 3: Second
	{
		if len(sszSlice3)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Second length is %d, which is not a multiple of 2: %w", len(sszSlice3), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice3) / 2
		if numElem > 4 {
			return fmt.Errorf("ssz-max exceeded: c.Second has %d elements, ssz-max is 4: %w", numElem, ssz.ErrListTooBig)
		}
		c.Second = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice3[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Second[i] = tmp
		}
	}
	return err
}

func (c *SampleSpacedFields) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleSpacedFields) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head
	hh.PutUint8(c.Head)
	// Field 1: First
	{
		if len(c.First) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.First {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.First))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
	}
	// Field 2: Middle
	hh.PutUint32(c.Middle)
	// Field 3: Second
	{
		if len(c.Second) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Second {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Second))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(4, numItems, 2))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleSpacedOffsets) SizeSSZ() int {
	size := 15
	size += len(c.First) * 8
	size += len(c.Second) * 2
	return size
}

func (c *SampleSpacedOffsets) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleSpacedOffsets) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 15

	// Field 0: Head
	dst = append(dst, c.Head)

	// Field 1: First
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.First) * 8

	// Field 2: Middle
	dst = binary.LittleEndian.AppendUint32(dst, c.Middle)

	// Field 3: Second
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Second) * 2

	// Field 4: Tail
	dst = binary.LittleEndian.AppendUint16(dst, c.Tail)

	// Field 1: First
	if len(c.First) > 6 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.First {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}

	// Field 3: Second
	if len(c.Second) > 5 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Second {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *SampleSpacedOffsets) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 15 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1]   // c.Head
	sszSlice2 := buf[5:9]   // c.Middle
	sszSlice4 := buf[13:15] // c.Tail

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.First
	if sszVarOffset1 != 15 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszVarOffset3 := ssz.ReadOffset(buf[9:13]) // c.Second
	if sszVarOffset3 > size || sszVarOffset3 < sszVarOffset1 {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:sszVarOffset3] // c.First
	sszSlice3 := buf[sszVarOffset3:]              // c.Second

	// Field 0: Head
	c.Head = sszSlice0[0]

	// Field 1: First
	{
		if len(sszSlice1)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.First length is %d, which is not a multiple of 8: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 8
		if numElem > 6 {
			return fmt.Errorf("ssz-max exceeded: c.First has %d elements, ssz-max is 6: %w", numElem, ssz.ErrListTooBig)
		}
		c.First = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice1[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.First[i] = tmp
		}
	}

	// Field 2: Middle
	c.Middle = binary.LittleEndian.Uint32(sszSlice2)

	// Field 3: Second
	{
		if len(sszSlice3)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Second length is %d, which is not a multiple of 2: %w", len(sszSlice3), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice3) / 2
		if numElem > 5 {
			return fmt.Errorf("ssz-max exceeded: c.Second has %d elements, ssz-max is 5: %w", numElem, ssz.ErrListTooBig)
		}
		c.Second = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice3[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Second[i] = tmp
		}
	}

	// Field 4: Tail
	c.Tail = binary.LittleEndian.Uint16(sszSlice4)
	return err
}

func (c *SampleSpacedOffsets) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleSpacedOffsets) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head
	hh.PutUint8(c.Head)
	// Field 1: First
	{
		if len(c.First) > 6 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.First {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.First))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(6, numItems, 8))
	}
	// Field 2: Middle
	hh.PutUint32(c.Middle)
	// Field 3: Second
	{
		if len(c.Second) > 5 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Second {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Second))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(5, numItems, 2))
	}
	// Field 4: Tail
	hh.PutUint16(c.Tail)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleSquare) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleSquare) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleSquare) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Side
	dst = binary.LittleEndian.AppendUint16(dst, c.Side)

	// Field 1: Color
	dst = append(dst, c.Color)

	return dst, err
}

func (c *SampleSquare) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.Side
	sszSlice1 := buf[2:3] // c.Color

	// Field 0: Side
	c.Side = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Color
	c.Color = sszSlice1[0]
	return err
}

func (c *SampleSquare) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleSquare) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleSquare = []byte{0b00000101}

func (c *SampleSquare) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleSquare) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Side
	hh.PutUint16(c.Side)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Color
	hh.PutUint8(c.Color)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleSquare)
	return nil
}

func (c *SampleSquareContainer) SizeSSZ() int {
	size := 4

	return size
}

func (c *SampleSquareContainer) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleSquareContainer) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Tag
	dst = append(dst, c.Tag)

	// Field 1: Shape
	if c.Shape == nil {
		c.Shape = new(SampleSquareContainerShape)
	}
	if dst, err = c.Shape.MarshalSSZTo(dst); err != nil {
		return nil, fmt.Errorf("Shape: %w", err)
	}

	return dst, err
}

func (c *SampleSquareContainer) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 4 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Tag
	sszSlice1 := buf[1:4] // c.Shape

	// Field 0: Tag
	c.Tag = sszSlice0[0]

	// Field 1: Shape
	c.Shape = new(SampleSquareContainerShape)
	if err = c.Shape.UnmarshalSSZ(sszSlice1); err != nil {
		return fmt.Errorf("Shape: %w", err)
	}
	return err
}

func (c *SampleSquareContainer) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleSquareContainer) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Tag
	hh.PutUint8(c.Tag)
	// Field 1: Shape
	if err := c.Shape.HashTreeRootWith(hh); err != nil {
		return fmt.Errorf("Shape: %w", err)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleSquareContainerShape) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleSquareContainerShape) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleSquareContainerShape) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Side
	dst = binary.LittleEndian.AppendUint16(dst, c.Side)

	// Field 1: Color
	dst = append(dst, c.Color)

	return dst, err
}

func (c *SampleSquareContainerShape) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.Side
	sszSlice1 := buf[2:3] // c.Color

	// Field 0: Side
	c.Side = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Color
	c.Color = sszSlice1[0]
	return err
}

func (c *SampleSquareContainerShape) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleSquareContainerShape) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleSquareContainerShape = []byte{0b00000101}

func (c *SampleSquareContainerShape) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleSquareContainerShape) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Side
	hh.PutUint16(c.Side)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Color
	hh.PutUint8(c.Color)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleSquareContainerShape)
	return nil
}

func (c *SampleSquareProgressiveList) SizeSSZ() int {
	size := 4
	size += len(c.A) * 3
	return size
}

func (c *SampleSquareProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleSquareProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 3

	// Field 0: A
	for _, o := range c.A {
		if dst, err = o.MarshalSSZTo(dst); err != nil {
			return nil, fmt.Errorf("A: %w", err)
		}
	}
	return dst, err
}

func (c *SampleSquareProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%3 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 3: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 3
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]*SampleSquareProgressiveListAElem, numElem)
		for i := 0; i < numElem; i++ {
			var tmp *SampleSquareProgressiveListAElem
			tmp = new(SampleSquareProgressiveListAElem)
			tmpSlice := sszSlice0[i*3 : (1+i)*3]
			if err = tmp.UnmarshalSSZ(tmpSlice); err != nil {
				return fmt.Errorf("A: %w", err)
			}
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleSquareProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleSquareProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			if err := o.HashTreeRootWith(hh); err != nil {
				return fmt.Errorf("A: %w", err)
			}
		}
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleSquareProgressiveListAElem) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleSquareProgressiveListAElem) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleSquareProgressiveListAElem) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Side
	dst = binary.LittleEndian.AppendUint16(dst, c.Side)

	// Field 1: Color
	dst = append(dst, c.Color)

	return dst, err
}

func (c *SampleSquareProgressiveListAElem) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.Side
	sszSlice1 := buf[2:3] // c.Color

	// Field 0: Side
	c.Side = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Color
	c.Color = sszSlice1[0]
	return err
}

func (c *SampleSquareProgressiveListAElem) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleSquareProgressiveListAElem) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleSquareProgressiveListAElem = []byte{0b00000101}

func (c *SampleSquareProgressiveListAElem) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleSquareProgressiveListAElem) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: Side
	hh.PutUint16(c.Side)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: Color
	hh.PutUint8(c.Color)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleSquareProgressiveListAElem)
	return nil
}

func (c *SampleThirdLevelExact) SizeSSZ() int {
	size := 3

	return size
}

func (c *SampleThirdLevelExact) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleThirdLevelExact) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: First
	dst = binary.LittleEndian.AppendUint16(dst, c.First)

	// Field 1: Last
	dst = append(dst, c.Last)

	return dst, err
}

func (c *SampleThirdLevelExact) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 3 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.First
	sszSlice1 := buf[2:3] // c.Last

	// Field 0: First
	c.First = binary.LittleEndian.Uint16(sszSlice0)

	// Field 1: Last
	c.Last = sszSlice1[0]
	return err
}

func (c *SampleThirdLevelExact) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleThirdLevelExact) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleThirdLevelExact = []byte{0b00000001, 0b00000000, 0b00010000}

func (c *SampleThirdLevelExact) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleThirdLevelExact) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: First
	hh.PutUint16(c.First)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: inactive (zero chunk)
	hh.PutBool(false)
	// Position 3: inactive (zero chunk)
	hh.PutBool(false)
	// Position 4: inactive (zero chunk)
	hh.PutBool(false)
	// Position 5: inactive (zero chunk)
	hh.PutBool(false)
	// Position 6: inactive (zero chunk)
	hh.PutBool(false)
	// Position 7: inactive (zero chunk)
	hh.PutBool(false)
	// Position 8: inactive (zero chunk)
	hh.PutBool(false)
	// Position 9: inactive (zero chunk)
	hh.PutBool(false)
	// Position 10: inactive (zero chunk)
	hh.PutBool(false)
	// Position 11: inactive (zero chunk)
	hh.PutBool(false)
	// Position 12: inactive (zero chunk)
	hh.PutBool(false)
	// Position 13: inactive (zero chunk)
	hh.PutBool(false)
	// Position 14: inactive (zero chunk)
	hh.PutBool(false)
	// Position 15: inactive (zero chunk)
	hh.PutBool(false)
	// Position 16: inactive (zero chunk)
	hh.PutBool(false)
	// Position 17: inactive (zero chunk)
	hh.PutBool(false)
	// Position 18: inactive (zero chunk)
	hh.PutBool(false)
	// Position 19: inactive (zero chunk)
	hh.PutBool(false)
	// Position 20: Last
	hh.PutUint8(c.Last)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleThirdLevelExact)
	return nil
}

func (c *SampleTwoOffsets) SizeSSZ() int {
	size := 9
	size += len(c.First) * 8
	size += len(c.Second) * 2
	return size
}

func (c *SampleTwoOffsets) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleTwoOffsets) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 9

	// Field 0: Head
	dst = append(dst, c.Head)

	// Field 1: First
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.First) * 8

	// Field 2: Second
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Second) * 2

	// Field 1: First
	if len(c.First) > 6 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.First {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}

	// Field 2: Second
	if len(c.Second) > 5 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.Second {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}
	return dst, err
}

func (c *SampleTwoOffsets) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 9 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Head

	sszVarOffset1 := ssz.ReadOffset(buf[1:5]) // c.First
	if sszVarOffset1 != 9 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszVarOffset2 := ssz.ReadOffset(buf[5:9]) // c.Second
	if sszVarOffset2 > size || sszVarOffset2 < sszVarOffset1 {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:sszVarOffset2] // c.First
	sszSlice2 := buf[sszVarOffset2:]              // c.Second

	// Field 0: Head
	c.Head = sszSlice0[0]

	// Field 1: First
	{
		if len(sszSlice1)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.First length is %d, which is not a multiple of 8: %w", len(sszSlice1), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice1) / 8
		if numElem > 6 {
			return fmt.Errorf("ssz-max exceeded: c.First has %d elements, ssz-max is 6: %w", numElem, ssz.ErrListTooBig)
		}
		c.First = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice1[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.First[i] = tmp
		}
	}

	// Field 2: Second
	{
		if len(sszSlice2)%2 != 0 {
			return fmt.Errorf("misaligned bytes: c.Second length is %d, which is not a multiple of 2: %w", len(sszSlice2), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice2) / 2
		if numElem > 5 {
			return fmt.Errorf("ssz-max exceeded: c.Second has %d elements, ssz-max is 5: %w", numElem, ssz.ErrListTooBig)
		}
		c.Second = make([]uint16, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint16

			tmpSlice := sszSlice2[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.Second[i] = tmp
		}
	}
	return err
}

func (c *SampleTwoOffsets) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleTwoOffsets) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head
	hh.PutUint8(c.Head)
	// Field 1: First
	{
		if len(c.First) > 6 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.First {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.First))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(6, numItems, 8))
	}
	// Field 2: Second
	{
		if len(c.Second) > 5 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.Second {
			hh.AppendUint16(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.Second))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(5, numItems, 2))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleUint16Vector3) SizeSSZ() int {
	size := 6

	return size
}

func (c *SampleUint16Vector3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleUint16Vector3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 3 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint16(dst, o)
	}

	return dst, err
}

func (c *SampleUint16Vector3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 6 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:6] // c.A

	// Field 0: A
	{
		c.A = make([]uint16, 3)
		for i := 0; i < 3; i++ {
			var tmp uint16

			tmpSlice := sszSlice0[i*2 : (1+i)*2]
			tmp = binary.LittleEndian.Uint16(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleUint16Vector3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleUint16Vector3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 3 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint16(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleUint32List16) SizeSSZ() int {
	size := 4
	size += len(c.A) * 4
	return size
}

func (c *SampleUint32List16) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleUint32List16) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 4

	// Field 0: A
	if len(c.A) > 16 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint32(dst, o)
	}
	return dst, err
}

func (c *SampleUint32List16) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%4 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 4: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 4
		if numElem > 16 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 16: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint32, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint32

			tmpSlice := sszSlice0[i*4 : (1+i)*4]
			tmp = binary.LittleEndian.Uint32(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleUint32List16) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleUint32List16) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 16 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint32(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(16, numItems, 4))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleUint64List8) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *SampleUint64List8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleUint64List8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *SampleUint64List8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 8 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 8: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleUint64List8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleUint64List8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 8 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(8, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleUint64ProgressiveList) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *SampleUint64ProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleUint64ProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *SampleUint64ProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleUint64ProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleUint64ProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleUint64Vector4) SizeSSZ() int {
	size := 32

	return size
}

func (c *SampleUint64Vector4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleUint64Vector4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 4 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}

	return dst, err
}

func (c *SampleUint64Vector4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	{
		c.A = make([]uint64, 4)
		for i := 0; i < 4; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *SampleUint64Vector4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleUint64Vector4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 4 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *SampleUint8Vector4) SizeSSZ() int {
	size := 4

	return size
}

func (c *SampleUint8Vector4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleUint8Vector4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 4 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *SampleUint8Vector4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 4 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:4] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 4)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *SampleUint8Vector4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleUint8Vector4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 4 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *SampleWidestLayout) SizeSSZ() int {
	size := 1

	return size
}

func (c *SampleWidestLayout) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SampleWidestLayout) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Tail
	dst = append(dst, c.Tail)

	return dst, err
}

func (c *SampleWidestLayout) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.Tail

	// Field 0: Tail
	c.Tail = sszSlice0[0]
	return err
}

func (c *SampleWidestLayout) HashTreeRoot() ([32]byte, error) {
	return c.ProgressiveHashTreeRoot()
}

func (c *SampleWidestLayout) HashTreeRootWith(hh *ssz.Hasher) error {
	return c.ProgressiveHashTreeRootWith(hh)
}

var activeFieldsSampleWidestLayout = []byte{0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b00000000, 0b10000000}

func (c *SampleWidestLayout) ProgressiveHashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.ProgressiveHashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SampleWidestLayout) ProgressiveHashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Position 0: inactive (zero chunk)
	hh.PutBool(false)
	// Position 1: inactive (zero chunk)
	hh.PutBool(false)
	// Position 2: inactive (zero chunk)
	hh.PutBool(false)
	// Position 3: inactive (zero chunk)
	hh.PutBool(false)
	// Position 4: inactive (zero chunk)
	hh.PutBool(false)
	// Position 5: inactive (zero chunk)
	hh.PutBool(false)
	// Position 6: inactive (zero chunk)
	hh.PutBool(false)
	// Position 7: inactive (zero chunk)
	hh.PutBool(false)
	// Position 8: inactive (zero chunk)
	hh.PutBool(false)
	// Position 9: inactive (zero chunk)
	hh.PutBool(false)
	// Position 10: inactive (zero chunk)
	hh.PutBool(false)
	// Position 11: inactive (zero chunk)
	hh.PutBool(false)
	// Position 12: inactive (zero chunk)
	hh.PutBool(false)
	// Position 13: inactive (zero chunk)
	hh.PutBool(false)
	// Position 14: inactive (zero chunk)
	hh.PutBool(false)
	// Position 15: inactive (zero chunk)
	hh.PutBool(false)
	// Position 16: inactive (zero chunk)
	hh.PutBool(false)
	// Position 17: inactive (zero chunk)
	hh.PutBool(false)
	// Position 18: inactive (zero chunk)
	hh.PutBool(false)
	// Position 19: inactive (zero chunk)
	hh.PutBool(false)
	// Position 20: inactive (zero chunk)
	hh.PutBool(false)
	// Position 21: inactive (zero chunk)
	hh.PutBool(false)
	// Position 22: inactive (zero chunk)
	hh.PutBool(false)
	// Position 23: inactive (zero chunk)
	hh.PutBool(false)
	// Position 24: inactive (zero chunk)
	hh.PutBool(false)
	// Position 25: inactive (zero chunk)
	hh.PutBool(false)
	// Position 26: inactive (zero chunk)
	hh.PutBool(false)
	// Position 27: inactive (zero chunk)
	hh.PutBool(false)
	// Position 28: inactive (zero chunk)
	hh.PutBool(false)
	// Position 29: inactive (zero chunk)
	hh.PutBool(false)
	// Position 30: inactive (zero chunk)
	hh.PutBool(false)
	// Position 31: inactive (zero chunk)
	hh.PutBool(false)
	// Position 32: inactive (zero chunk)
	hh.PutBool(false)
	// Position 33: inactive (zero chunk)
	hh.PutBool(false)
	// Position 34: inactive (zero chunk)
	hh.PutBool(false)
	// Position 35: inactive (zero chunk)
	hh.PutBool(false)
	// Position 36: inactive (zero chunk)
	hh.PutBool(false)
	// Position 37: inactive (zero chunk)
	hh.PutBool(false)
	// Position 38: inactive (zero chunk)
	hh.PutBool(false)
	// Position 39: inactive (zero chunk)
	hh.PutBool(false)
	// Position 40: inactive (zero chunk)
	hh.PutBool(false)
	// Position 41: inactive (zero chunk)
	hh.PutBool(false)
	// Position 42: inactive (zero chunk)
	hh.PutBool(false)
	// Position 43: inactive (zero chunk)
	hh.PutBool(false)
	// Position 44: inactive (zero chunk)
	hh.PutBool(false)
	// Position 45: inactive (zero chunk)
	hh.PutBool(false)
	// Position 46: inactive (zero chunk)
	hh.PutBool(false)
	// Position 47: inactive (zero chunk)
	hh.PutBool(false)
	// Position 48: inactive (zero chunk)
	hh.PutBool(false)
	// Position 49: inactive (zero chunk)
	hh.PutBool(false)
	// Position 50: inactive (zero chunk)
	hh.PutBool(false)
	// Position 51: inactive (zero chunk)
	hh.PutBool(false)
	// Position 52: inactive (zero chunk)
	hh.PutBool(false)
	// Position 53: inactive (zero chunk)
	hh.PutBool(false)
	// Position 54: inactive (zero chunk)
	hh.PutBool(false)
	// Position 55: inactive (zero chunk)
	hh.PutBool(false)
	// Position 56: inactive (zero chunk)
	hh.PutBool(false)
	// Position 57: inactive (zero chunk)
	hh.PutBool(false)
	// Position 58: inactive (zero chunk)
	hh.PutBool(false)
	// Position 59: inactive (zero chunk)
	hh.PutBool(false)
	// Position 60: inactive (zero chunk)
	hh.PutBool(false)
	// Position 61: inactive (zero chunk)
	hh.PutBool(false)
	// Position 62: inactive (zero chunk)
	hh.PutBool(false)
	// Position 63: inactive (zero chunk)
	hh.PutBool(false)
	// Position 64: inactive (zero chunk)
	hh.PutBool(false)
	// Position 65: inactive (zero chunk)
	hh.PutBool(false)
	// Position 66: inactive (zero chunk)
	hh.PutBool(false)
	// Position 67: inactive (zero chunk)
	hh.PutBool(false)
	// Position 68: inactive (zero chunk)
	hh.PutBool(false)
	// Position 69: inactive (zero chunk)
	hh.PutBool(false)
	// Position 70: inactive (zero chunk)
	hh.PutBool(false)
	// Position 71: inactive (zero chunk)
	hh.PutBool(false)
	// Position 72: inactive (zero chunk)
	hh.PutBool(false)
	// Position 73: inactive (zero chunk)
	hh.PutBool(false)
	// Position 74: inactive (zero chunk)
	hh.PutBool(false)
	// Position 75: inactive (zero chunk)
	hh.PutBool(false)
	// Position 76: inactive (zero chunk)
	hh.PutBool(false)
	// Position 77: inactive (zero chunk)
	hh.PutBool(false)
	// Position 78: inactive (zero chunk)
	hh.PutBool(false)
	// Position 79: inactive (zero chunk)
	hh.PutBool(false)
	// Position 80: inactive (zero chunk)
	hh.PutBool(false)
	// Position 81: inactive (zero chunk)
	hh.PutBool(false)
	// Position 82: inactive (zero chunk)
	hh.PutBool(false)
	// Position 83: inactive (zero chunk)
	hh.PutBool(false)
	// Position 84: inactive (zero chunk)
	hh.PutBool(false)
	// Position 85: inactive (zero chunk)
	hh.PutBool(false)
	// Position 86: inactive (zero chunk)
	hh.PutBool(false)
	// Position 87: inactive (zero chunk)
	hh.PutBool(false)
	// Position 88: inactive (zero chunk)
	hh.PutBool(false)
	// Position 89: inactive (zero chunk)
	hh.PutBool(false)
	// Position 90: inactive (zero chunk)
	hh.PutBool(false)
	// Position 91: inactive (zero chunk)
	hh.PutBool(false)
	// Position 92: inactive (zero chunk)
	hh.PutBool(false)
	// Position 93: inactive (zero chunk)
	hh.PutBool(false)
	// Position 94: inactive (zero chunk)
	hh.PutBool(false)
	// Position 95: inactive (zero chunk)
	hh.PutBool(false)
	// Position 96: inactive (zero chunk)
	hh.PutBool(false)
	// Position 97: inactive (zero chunk)
	hh.PutBool(false)
	// Position 98: inactive (zero chunk)
	hh.PutBool(false)
	// Position 99: inactive (zero chunk)
	hh.PutBool(false)
	// Position 100: inactive (zero chunk)
	hh.PutBool(false)
	// Position 101: inactive (zero chunk)
	hh.PutBool(false)
	// Position 102: inactive (zero chunk)
	hh.PutBool(false)
	// Position 103: inactive (zero chunk)
	hh.PutBool(false)
	// Position 104: inactive (zero chunk)
	hh.PutBool(false)
	// Position 105: inactive (zero chunk)
	hh.PutBool(false)
	// Position 106: inactive (zero chunk)
	hh.PutBool(false)
	// Position 107: inactive (zero chunk)
	hh.PutBool(false)
	// Position 108: inactive (zero chunk)
	hh.PutBool(false)
	// Position 109: inactive (zero chunk)
	hh.PutBool(false)
	// Position 110: inactive (zero chunk)
	hh.PutBool(false)
	// Position 111: inactive (zero chunk)
	hh.PutBool(false)
	// Position 112: inactive (zero chunk)
	hh.PutBool(false)
	// Position 113: inactive (zero chunk)
	hh.PutBool(false)
	// Position 114: inactive (zero chunk)
	hh.PutBool(false)
	// Position 115: inactive (zero chunk)
	hh.PutBool(false)
	// Position 116: inactive (zero chunk)
	hh.PutBool(false)
	// Position 117: inactive (zero chunk)
	hh.PutBool(false)
	// Position 118: inactive (zero chunk)
	hh.PutBool(false)
	// Position 119: inactive (zero chunk)
	hh.PutBool(false)
	// Position 120: inactive (zero chunk)
	hh.PutBool(false)
	// Position 121: inactive (zero chunk)
	hh.PutBool(false)
	// Position 122: inactive (zero chunk)
	hh.PutBool(false)
	// Position 123: inactive (zero chunk)
	hh.PutBool(false)
	// Position 124: inactive (zero chunk)
	hh.PutBool(false)
	// Position 125: inactive (zero chunk)
	hh.PutBool(false)
	// Position 126: inactive (zero chunk)
	hh.PutBool(false)
	// Position 127: inactive (zero chunk)
	hh.PutBool(false)
	// Position 128: inactive (zero chunk)
	hh.PutBool(false)
	// Position 129: inactive (zero chunk)
	hh.PutBool(false)
	// Position 130: inactive (zero chunk)
	hh.PutBool(false)
	// Position 131: inactive (zero chunk)
	hh.PutBool(false)
	// Position 132: inactive (zero chunk)
	hh.PutBool(false)
	// Position 133: inactive (zero chunk)
	hh.PutBool(false)
	// Position 134: inactive (zero chunk)
	hh.PutBool(false)
	// Position 135: inactive (zero chunk)
	hh.PutBool(false)
	// Position 136: inactive (zero chunk)
	hh.PutBool(false)
	// Position 137: inactive (zero chunk)
	hh.PutBool(false)
	// Position 138: inactive (zero chunk)
	hh.PutBool(false)
	// Position 139: inactive (zero chunk)
	hh.PutBool(false)
	// Position 140: inactive (zero chunk)
	hh.PutBool(false)
	// Position 141: inactive (zero chunk)
	hh.PutBool(false)
	// Position 142: inactive (zero chunk)
	hh.PutBool(false)
	// Position 143: inactive (zero chunk)
	hh.PutBool(false)
	// Position 144: inactive (zero chunk)
	hh.PutBool(false)
	// Position 145: inactive (zero chunk)
	hh.PutBool(false)
	// Position 146: inactive (zero chunk)
	hh.PutBool(false)
	// Position 147: inactive (zero chunk)
	hh.PutBool(false)
	// Position 148: inactive (zero chunk)
	hh.PutBool(false)
	// Position 149: inactive (zero chunk)
	hh.PutBool(false)
	// Position 150: inactive (zero chunk)
	hh.PutBool(false)
	// Position 151: inactive (zero chunk)
	hh.PutBool(false)
	// Position 152: inactive (zero chunk)
	hh.PutBool(false)
	// Position 153: inactive (zero chunk)
	hh.PutBool(false)
	// Position 154: inactive (zero chunk)
	hh.PutBool(false)
	// Position 155: inactive (zero chunk)
	hh.PutBool(false)
	// Position 156: inactive (zero chunk)
	hh.PutBool(false)
	// Position 157: inactive (zero chunk)
	hh.PutBool(false)
	// Position 158: inactive (zero chunk)
	hh.PutBool(false)
	// Position 159: inactive (zero chunk)
	hh.PutBool(false)
	// Position 160: inactive (zero chunk)
	hh.PutBool(false)
	// Position 161: inactive (zero chunk)
	hh.PutBool(false)
	// Position 162: inactive (zero chunk)
	hh.PutBool(false)
	// Position 163: inactive (zero chunk)
	hh.PutBool(false)
	// Position 164: inactive (zero chunk)
	hh.PutBool(false)
	// Position 165: inactive (zero chunk)
	hh.PutBool(false)
	// Position 166: inactive (zero chunk)
	hh.PutBool(false)
	// Position 167: inactive (zero chunk)
	hh.PutBool(false)
	// Position 168: inactive (zero chunk)
	hh.PutBool(false)
	// Position 169: inactive (zero chunk)
	hh.PutBool(false)
	// Position 170: inactive (zero chunk)
	hh.PutBool(false)
	// Position 171: inactive (zero chunk)
	hh.PutBool(false)
	// Position 172: inactive (zero chunk)
	hh.PutBool(false)
	// Position 173: inactive (zero chunk)
	hh.PutBool(false)
	// Position 174: inactive (zero chunk)
	hh.PutBool(false)
	// Position 175: inactive (zero chunk)
	hh.PutBool(false)
	// Position 176: inactive (zero chunk)
	hh.PutBool(false)
	// Position 177: inactive (zero chunk)
	hh.PutBool(false)
	// Position 178: inactive (zero chunk)
	hh.PutBool(false)
	// Position 179: inactive (zero chunk)
	hh.PutBool(false)
	// Position 180: inactive (zero chunk)
	hh.PutBool(false)
	// Position 181: inactive (zero chunk)
	hh.PutBool(false)
	// Position 182: inactive (zero chunk)
	hh.PutBool(false)
	// Position 183: inactive (zero chunk)
	hh.PutBool(false)
	// Position 184: inactive (zero chunk)
	hh.PutBool(false)
	// Position 185: inactive (zero chunk)
	hh.PutBool(false)
	// Position 186: inactive (zero chunk)
	hh.PutBool(false)
	// Position 187: inactive (zero chunk)
	hh.PutBool(false)
	// Position 188: inactive (zero chunk)
	hh.PutBool(false)
	// Position 189: inactive (zero chunk)
	hh.PutBool(false)
	// Position 190: inactive (zero chunk)
	hh.PutBool(false)
	// Position 191: inactive (zero chunk)
	hh.PutBool(false)
	// Position 192: inactive (zero chunk)
	hh.PutBool(false)
	// Position 193: inactive (zero chunk)
	hh.PutBool(false)
	// Position 194: inactive (zero chunk)
	hh.PutBool(false)
	// Position 195: inactive (zero chunk)
	hh.PutBool(false)
	// Position 196: inactive (zero chunk)
	hh.PutBool(false)
	// Position 197: inactive (zero chunk)
	hh.PutBool(false)
	// Position 198: inactive (zero chunk)
	hh.PutBool(false)
	// Position 199: inactive (zero chunk)
	hh.PutBool(false)
	// Position 200: inactive (zero chunk)
	hh.PutBool(false)
	// Position 201: inactive (zero chunk)
	hh.PutBool(false)
	// Position 202: inactive (zero chunk)
	hh.PutBool(false)
	// Position 203: inactive (zero chunk)
	hh.PutBool(false)
	// Position 204: inactive (zero chunk)
	hh.PutBool(false)
	// Position 205: inactive (zero chunk)
	hh.PutBool(false)
	// Position 206: inactive (zero chunk)
	hh.PutBool(false)
	// Position 207: inactive (zero chunk)
	hh.PutBool(false)
	// Position 208: inactive (zero chunk)
	hh.PutBool(false)
	// Position 209: inactive (zero chunk)
	hh.PutBool(false)
	// Position 210: inactive (zero chunk)
	hh.PutBool(false)
	// Position 211: inactive (zero chunk)
	hh.PutBool(false)
	// Position 212: inactive (zero chunk)
	hh.PutBool(false)
	// Position 213: inactive (zero chunk)
	hh.PutBool(false)
	// Position 214: inactive (zero chunk)
	hh.PutBool(false)
	// Position 215: inactive (zero chunk)
	hh.PutBool(false)
	// Position 216: inactive (zero chunk)
	hh.PutBool(false)
	// Position 217: inactive (zero chunk)
	hh.PutBool(false)
	// Position 218: inactive (zero chunk)
	hh.PutBool(false)
	// Position 219: inactive (zero chunk)
	hh.PutBool(false)
	// Position 220: inactive (zero chunk)
	hh.PutBool(false)
	// Position 221: inactive (zero chunk)
	hh.PutBool(false)
	// Position 222: inactive (zero chunk)
	hh.PutBool(false)
	// Position 223: inactive (zero chunk)
	hh.PutBool(false)
	// Position 224: inactive (zero chunk)
	hh.PutBool(false)
	// Position 225: inactive (zero chunk)
	hh.PutBool(false)
	// Position 226: inactive (zero chunk)
	hh.PutBool(false)
	// Position 227: inactive (zero chunk)
	hh.PutBool(false)
	// Position 228: inactive (zero chunk)
	hh.PutBool(false)
	// Position 229: inactive (zero chunk)
	hh.PutBool(false)
	// Position 230: inactive (zero chunk)
	hh.PutBool(false)
	// Position 231: inactive (zero chunk)
	hh.PutBool(false)
	// Position 232: inactive (zero chunk)
	hh.PutBool(false)
	// Position 233: inactive (zero chunk)
	hh.PutBool(false)
	// Position 234: inactive (zero chunk)
	hh.PutBool(false)
	// Position 235: inactive (zero chunk)
	hh.PutBool(false)
	// Position 236: inactive (zero chunk)
	hh.PutBool(false)
	// Position 237: inactive (zero chunk)
	hh.PutBool(false)
	// Position 238: inactive (zero chunk)
	hh.PutBool(false)
	// Position 239: inactive (zero chunk)
	hh.PutBool(false)
	// Position 240: inactive (zero chunk)
	hh.PutBool(false)
	// Position 241: inactive (zero chunk)
	hh.PutBool(false)
	// Position 242: inactive (zero chunk)
	hh.PutBool(false)
	// Position 243: inactive (zero chunk)
	hh.PutBool(false)
	// Position 244: inactive (zero chunk)
	hh.PutBool(false)
	// Position 245: inactive (zero chunk)
	hh.PutBool(false)
	// Position 246: inactive (zero chunk)
	hh.PutBool(false)
	// Position 247: inactive (zero chunk)
	hh.PutBool(false)
	// Position 248: inactive (zero chunk)
	hh.PutBool(false)
	// Position 249: inactive (zero chunk)
	hh.PutBool(false)
	// Position 250: inactive (zero chunk)
	hh.PutBool(false)
	// Position 251: inactive (zero chunk)
	hh.PutBool(false)
	// Position 252: inactive (zero chunk)
	hh.PutBool(false)
	// Position 253: inactive (zero chunk)
	hh.PutBool(false)
	// Position 254: inactive (zero chunk)
	hh.PutBool(false)
	// Position 255: Tail
	hh.PutUint8(c.Tail)
	hh.MerkleizeProgressiveWithActiveFields(indx, activeFieldsSampleWidestLayout)
	return nil
}

func (c *ShapeBitVector40) SizeSSZ() int {
	size := 5

	return size
}

func (c *ShapeBitVector40) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeBitVector40) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 5 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ShapeBitVector40) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 5 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:5] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 5)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ShapeBitVector40) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeBitVector40) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 5 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeBooleanVector40) SizeSSZ() int {
	size := 40

	return size
}

func (c *ShapeBooleanVector40) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeBooleanVector40) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 40 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		if o {
			dst = append(dst, 1)
		} else {
			dst = append(dst, 0)
		}
	}

	return dst, err
}

func (c *ShapeBooleanVector40) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 40 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:40] // c.A

	// Field 0: A
	{
		c.A = make([]bool, 40)
		for i := 0; i < 40; i++ {
			var tmp bool

			tmpSlice := sszSlice0[i*1 : (1+i)*1]
			if tmpSlice[0] > 1 {
				return ssz.ErrInvalidSerialization
			}
			if tmpSlice[0] == 1 {
				tmp = true
			} else {
				tmp = false
			}
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ShapeBooleanVector40) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeBooleanVector40) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 40 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendBool(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeByteList80) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ShapeByteList80) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeByteList80) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 80 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ShapeByteList80) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *ShapeByteList80) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeByteList80) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 80 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (80*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *ShapeBytes32) SizeSSZ() int {
	size := 32

	return size
}

func (c *ShapeBytes32) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeBytes32) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 32 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ShapeBytes32) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 32)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ShapeBytes32) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeBytes32) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 32 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeNestedList3) SizeSSZ() int {
	size := 4
	size += len(c.A) * 48
	return size
}

func (c *ShapeNestedList3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeNestedList3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 48

	// Field 0: A
	if len(c.A) > 3 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		if len(o) != 6 {
			return nil, ssz.ErrBytesLength
		}
		for _, oo := range o {
			dst = binary.LittleEndian.AppendUint64(dst, oo)
		}
	}
	return dst, err
}

func (c *ShapeNestedList3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%48 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 48: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 48
		if numElem > 3 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 3: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([][]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp []uint64

			tmpSlice := sszSlice0[i*48 : (1+i)*48]
			{
				tmp = make([]uint64, 6)
				for i := 0; i < 6; i++ {
					var tmp2 uint64

					tmpSlice2 := tmpSlice[i*8 : (1+i)*8]
					tmp2 = binary.LittleEndian.Uint64(tmpSlice2)
					tmp[i] = tmp2
				}
			}
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ShapeNestedList3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeNestedList3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 3 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			{
				if len(o) != 6 {
					return ssz.ErrVectorLength
				}
				subIndx := hh.Index()
				for _, oo := range o {
					hh.AppendUint64(oo)
				}
				hh.Merkleize(subIndx)
			}
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 3)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeNestedVector3) SizeSSZ() int {
	size := 144

	return size
}

func (c *ShapeNestedVector3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeNestedVector3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 3 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		if len(o) != 6 {
			return nil, ssz.ErrBytesLength
		}
		for _, oo := range o {
			dst = binary.LittleEndian.AppendUint64(dst, oo)
		}
	}

	return dst, err
}

func (c *ShapeNestedVector3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 144 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:144] // c.A

	// Field 0: A
	{
		c.A = make([][]uint64, 3)
		for i := 0; i < 3; i++ {
			var tmp []uint64

			tmpSlice := sszSlice0[i*48 : (1+i)*48]
			{
				tmp = make([]uint64, 6)
				for i := 0; i < 6; i++ {
					var tmp2 uint64

					tmpSlice2 := tmpSlice[i*8 : (1+i)*8]
					tmp2 = binary.LittleEndian.Uint64(tmpSlice2)
					tmp[i] = tmp2
				}
			}
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ShapeNestedVector3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeNestedVector3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 3 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			{
				if len(o) != 6 {
					return ssz.ErrVectorLength
				}
				subIndx := hh.Index()
				for _, oo := range o {
					hh.AppendUint64(oo)
				}
				hh.Merkleize(subIndx)
			}
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeUint256Vector5) SizeSSZ() int {
	size := 160

	return size
}

func (c *ShapeUint256Vector5) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeUint256Vector5) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 5 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o[0])
		dst = binary.LittleEndian.AppendUint64(dst, o[1])
		dst = binary.LittleEndian.AppendUint64(dst, o[2])
		dst = binary.LittleEndian.AppendUint64(dst, o[3])
	}

	return dst, err
}

func (c *ShapeUint256Vector5) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 160 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:160] // c.A

	// Field 0: A
	{
		c.A = make([]uint256.Int, 5)
		for i := 0; i < 5; i++ {
			var tmp uint256.Int

			tmpSlice := sszSlice0[i*32 : (1+i)*32]
			tmp[0] = binary.LittleEndian.Uint64(tmpSlice[0:8])
			tmp[1] = binary.LittleEndian.Uint64(tmpSlice[8:16])
			tmp[2] = binary.LittleEndian.Uint64(tmpSlice[16:24])
			tmp[3] = binary.LittleEndian.Uint64(tmpSlice[24:32])
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ShapeUint256Vector5) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeUint256Vector5) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 5 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o[0])
			hh.AppendUint64(o[1])
			hh.AppendUint64(o[2])
			hh.AppendUint64(o[3])
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeUint64List12) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *ShapeUint64List12) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeUint64List12) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 12 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *ShapeUint64List12) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 12 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 12: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ShapeUint64List12) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeUint64List12) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 12 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(12, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeUint64List8) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *ShapeUint64List8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeUint64List8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *ShapeUint64List8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 8 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 8: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ShapeUint64List8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeUint64List8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 8 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(8, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeUint64Vector12) SizeSSZ() int {
	size := 96

	return size
}

func (c *ShapeUint64Vector12) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeUint64Vector12) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 12 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}

	return dst, err
}

func (c *ShapeUint64Vector12) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 96 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:96] // c.A

	// Field 0: A
	{
		c.A = make([]uint64, 12)
		for i := 0; i < 12; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ShapeUint64Vector12) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeUint64Vector12) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 12 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeUint8Vector31) SizeSSZ() int {
	size := 31

	return size
}

func (c *ShapeUint8Vector31) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeUint8Vector31) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 31 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ShapeUint8Vector31) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 31 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:31] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 31)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ShapeUint8Vector31) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeUint8Vector31) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 31 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeUint8Vector32) SizeSSZ() int {
	size := 32

	return size
}

func (c *ShapeUint8Vector32) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeUint8Vector32) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 32 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ShapeUint8Vector32) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 32)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ShapeUint8Vector32) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeUint8Vector32) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 32 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *ShapeUint8Vector33) SizeSSZ() int {
	size := 33

	return size
}

func (c *ShapeUint8Vector33) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ShapeUint8Vector33) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 33 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *ShapeUint8Vector33) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 33 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:33] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 33)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *ShapeUint8Vector33) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ShapeUint8Vector33) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 33 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *SmokeBitList8) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *SmokeBitList8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *SmokeBitList8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *SmokeBitList8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 8); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *SmokeBitList8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *SmokeBitList8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 8)
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeBytes32List300) SizeSSZ() int {
	size := 4
	size += len(c.A) * 32
	return size
}

func (c *TreeShapeBytes32List300) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeBytes32List300) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 32

	// Field 0: A
	if len(c.A) > 300 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		if len(o) != 32 {
			return nil, ssz.ErrBytesLength
		}
		dst = append(dst, o...)
	}
	return dst, err
}

func (c *TreeShapeBytes32List300) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%32 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 32: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 32
		if numElem > 300 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 300: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([][]byte, numElem)
		for i := 0; i < numElem; i++ {
			var tmp []byte

			tmpSlice := sszSlice0[i*32 : (1+i)*32]
			tmp = make([]byte, 0, 32)
			tmp = append(tmp, tmpSlice...)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *TreeShapeBytes32List300) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeBytes32List300) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 300 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if len(o) != 32 {
				return ssz.ErrBytesLength
			}
			hh.Append(o)
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 300)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeExpansion) SizeSSZ() int {
	size := 49

	return size
}

func (c *TreeShapeExpansion) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeExpansion) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Slot
	dst = binary.LittleEndian.AppendUint64(dst, c.Slot)

	// Field 1: Body
	if c.Body == nil {
		c.Body = new(TreeShapeExpansionBody)
	}
	if dst, err = c.Body.MarshalSSZTo(dst); err != nil {
		return nil, fmt.Errorf("Body: %w", err)
	}

	// Field 2: Flag
	if c.Flag {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	return dst, err
}

func (c *TreeShapeExpansion) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 49 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]   // c.Slot
	sszSlice1 := buf[8:48]  // c.Body
	sszSlice2 := buf[48:49] // c.Flag

	// Field 0: Slot
	c.Slot = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Body
	c.Body = new(TreeShapeExpansionBody)
	if err = c.Body.UnmarshalSSZ(sszSlice1); err != nil {
		return fmt.Errorf("Body: %w", err)
	}

	// Field 2: Flag
	if sszSlice2[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice2[0] == 1 {
		c.Flag = true
	} else {
		c.Flag = false
	}
	return err
}

func (c *TreeShapeExpansion) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeExpansion) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Slot
	hh.PutUint64(c.Slot)
	// Field 1: Body
	if err := c.Body.HashTreeRootWith(hh); err != nil {
		return fmt.Errorf("Body: %w", err)
	}
	// Field 2: Flag
	hh.PutBool(c.Flag)
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeExpansionBody) SizeSSZ() int {
	size := 40

	return size
}

func (c *TreeShapeExpansionBody) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeExpansionBody) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Epoch
	dst = binary.LittleEndian.AppendUint64(dst, c.Epoch)

	// Field 1: Root
	if len(c.Root) != 32 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.Root...)

	return dst, err
}

func (c *TreeShapeExpansionBody) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 40 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]  // c.Epoch
	sszSlice1 := buf[8:40] // c.Root

	// Field 0: Epoch
	c.Epoch = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Root
	c.Root = make([]byte, 0, 32)
	c.Root = append(c.Root, sszSlice1...)
	return err
}

func (c *TreeShapeExpansionBody) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeExpansionBody) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Epoch
	hh.PutUint64(c.Epoch)
	// Field 1: Root
	if len(c.Root) != 32 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.Root)
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeFiveFields) SizeSSZ() int {
	size := 16

	return size
}

func (c *TreeShapeFiveFields) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeFiveFields) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = append(dst, c.A)

	// Field 1: B
	dst = binary.LittleEndian.AppendUint16(dst, c.B)

	// Field 2: C
	dst = binary.LittleEndian.AppendUint32(dst, c.C)

	// Field 3: D
	dst = binary.LittleEndian.AppendUint64(dst, c.D)

	// Field 4: E
	if c.E {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	return dst, err
}

func (c *TreeShapeFiveFields) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 16 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1]   // c.A
	sszSlice1 := buf[1:3]   // c.B
	sszSlice2 := buf[3:7]   // c.C
	sszSlice3 := buf[7:15]  // c.D
	sszSlice4 := buf[15:16] // c.E

	// Field 0: A
	c.A = sszSlice0[0]

	// Field 1: B
	c.B = binary.LittleEndian.Uint16(sszSlice1)

	// Field 2: C
	c.C = binary.LittleEndian.Uint32(sszSlice2)

	// Field 3: D
	c.D = binary.LittleEndian.Uint64(sszSlice3)

	// Field 4: E
	if sszSlice4[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice4[0] == 1 {
		c.E = true
	} else {
		c.E = false
	}
	return err
}

func (c *TreeShapeFiveFields) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeFiveFields) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint8(c.A)
	// Field 1: B
	hh.PutUint16(c.B)
	// Field 2: C
	hh.PutUint32(c.C)
	// Field 3: D
	hh.PutUint64(c.D)
	// Field 4: E
	hh.PutBool(c.E)
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapePairList5) SizeSSZ() int {
	size := 4
	size += len(c.A) * 12
	return size
}

func (c *TreeShapePairList5) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapePairList5) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 12

	// Field 0: A
	if len(c.A) > 5 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		if dst, err = o.MarshalSSZTo(dst); err != nil {
			return nil, fmt.Errorf("A: %w", err)
		}
	}
	return dst, err
}

func (c *TreeShapePairList5) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%12 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 12: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 12
		if numElem > 5 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 5: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]*TreeShapePairList5AElem, numElem)
		for i := 0; i < numElem; i++ {
			var tmp *TreeShapePairList5AElem
			tmp = new(TreeShapePairList5AElem)
			tmpSlice := sszSlice0[i*12 : (1+i)*12]
			if err = tmp.UnmarshalSSZ(tmpSlice); err != nil {
				return fmt.Errorf("A: %w", err)
			}
			c.A[i] = tmp
		}
	}
	return err
}

func (c *TreeShapePairList5) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapePairList5) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 5 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if err := o.HashTreeRootWith(hh); err != nil {
				return fmt.Errorf("A: %w", err)
			}
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 5)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapePairList5AElem) SizeSSZ() int {
	size := 12

	return size
}

func (c *TreeShapePairList5AElem) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapePairList5AElem) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = binary.LittleEndian.AppendUint64(dst, c.A)

	// Field 1: B
	dst = binary.LittleEndian.AppendUint32(dst, c.B)

	return dst, err
}

func (c *TreeShapePairList5AElem) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 12 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]  // c.A
	sszSlice1 := buf[8:12] // c.B

	// Field 0: A
	c.A = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: B
	c.B = binary.LittleEndian.Uint32(sszSlice1)
	return err
}

func (c *TreeShapePairList5AElem) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapePairList5AElem) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint64(c.A)
	// Field 1: B
	hh.PutUint32(c.B)
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeSevenFields) SizeSSZ() int {
	size := 21

	return size
}

func (c *TreeShapeSevenFields) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeSevenFields) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = append(dst, c.A)

	// Field 1: B
	dst = binary.LittleEndian.AppendUint16(dst, c.B)

	// Field 2: C
	dst = binary.LittleEndian.AppendUint32(dst, c.C)

	// Field 3: D
	dst = binary.LittleEndian.AppendUint64(dst, c.D)

	// Field 4: E
	if c.E {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	// Field 5: F
	dst = append(dst, c.F)

	// Field 6: G
	dst = binary.LittleEndian.AppendUint32(dst, c.G)

	return dst, err
}

func (c *TreeShapeSevenFields) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 21 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1]   // c.A
	sszSlice1 := buf[1:3]   // c.B
	sszSlice2 := buf[3:7]   // c.C
	sszSlice3 := buf[7:15]  // c.D
	sszSlice4 := buf[15:16] // c.E
	sszSlice5 := buf[16:17] // c.F
	sszSlice6 := buf[17:21] // c.G

	// Field 0: A
	c.A = sszSlice0[0]

	// Field 1: B
	c.B = binary.LittleEndian.Uint16(sszSlice1)

	// Field 2: C
	c.C = binary.LittleEndian.Uint32(sszSlice2)

	// Field 3: D
	c.D = binary.LittleEndian.Uint64(sszSlice3)

	// Field 4: E
	if sszSlice4[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice4[0] == 1 {
		c.E = true
	} else {
		c.E = false
	}

	// Field 5: F
	c.F = sszSlice5[0]

	// Field 6: G
	c.G = binary.LittleEndian.Uint32(sszSlice6)
	return err
}

func (c *TreeShapeSevenFields) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeSevenFields) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint8(c.A)
	// Field 1: B
	hh.PutUint16(c.B)
	// Field 2: C
	hh.PutUint32(c.C)
	// Field 3: D
	hh.PutUint64(c.D)
	// Field 4: E
	hh.PutBool(c.E)
	// Field 5: F
	hh.PutUint8(c.F)
	// Field 6: G
	hh.PutUint32(c.G)
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeSummary) SizeSSZ() int {
	size := 41

	return size
}

func (c *TreeShapeSummary) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeSummary) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: Slot
	dst = binary.LittleEndian.AppendUint64(dst, c.Slot)

	// Field 1: Body
	if len(c.Body) != 32 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.Body...)

	// Field 2: Flag
	if c.Flag {
		dst = append(dst, 1)
	} else {
		dst = append(dst, 0)
	}

	return dst, err
}

func (c *TreeShapeSummary) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 41 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8]   // c.Slot
	sszSlice1 := buf[8:40]  // c.Body
	sszSlice2 := buf[40:41] // c.Flag

	// Field 0: Slot
	c.Slot = binary.LittleEndian.Uint64(sszSlice0)

	// Field 1: Body
	c.Body = make([]byte, 0, 32)
	c.Body = append(c.Body, sszSlice1...)

	// Field 2: Flag
	if sszSlice2[0] > 1 {
		return ssz.ErrInvalidSerialization
	}
	if sszSlice2[0] == 1 {
		c.Flag = true
	} else {
		c.Flag = false
	}
	return err
}

func (c *TreeShapeSummary) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeSummary) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Slot
	hh.PutUint64(c.Slot)
	// Field 1: Body
	if len(c.Body) != 32 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.Body)
	// Field 2: Flag
	hh.PutBool(c.Flag)
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeVector3) SizeSSZ() int {
	size := 96

	return size
}

func (c *TreeShapeVector3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeVector3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 3 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		if len(o) != 32 {
			return nil, ssz.ErrBytesLength
		}
		dst = append(dst, o...)
	}

	return dst, err
}

func (c *TreeShapeVector3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 96 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:96] // c.A

	// Field 0: A
	{
		c.A = make([][]byte, 3)
		for i := 0; i < 3; i++ {
			var tmp []byte

			tmpSlice := sszSlice0[i*32 : (1+i)*32]
			tmp = make([]byte, 0, 32)
			tmp = append(tmp, tmpSlice...)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *TreeShapeVector3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeVector3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 3 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if len(o) != 32 {
				return ssz.ErrBytesLength
			}
			hh.Append(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeVector6) SizeSSZ() int {
	size := 192

	return size
}

func (c *TreeShapeVector6) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeVector6) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 6 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		if len(o) != 32 {
			return nil, ssz.ErrBytesLength
		}
		dst = append(dst, o...)
	}

	return dst, err
}

func (c *TreeShapeVector6) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 192 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:192] // c.A

	// Field 0: A
	{
		c.A = make([][]byte, 6)
		for i := 0; i < 6; i++ {
			var tmp []byte

			tmpSlice := sszSlice0[i*32 : (1+i)*32]
			tmp = make([]byte, 0, 32)
			tmp = append(tmp, tmpSlice...)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *TreeShapeVector6) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeVector6) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 6 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if len(o) != 32 {
				return ssz.ErrBytesLength
			}
			hh.Append(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *TreeShapeVector8) SizeSSZ() int {
	size := 256

	return size
}

func (c *TreeShapeVector8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *TreeShapeVector8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 8 {
		return nil, ssz.ErrBytesLength
	}
	for _, o := range c.A {
		if len(o) != 32 {
			return nil, ssz.ErrBytesLength
		}
		dst = append(dst, o...)
	}

	return dst, err
}

func (c *TreeShapeVector8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 256 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:256] // c.A

	// Field 0: A
	{
		c.A = make([][]byte, 8)
		for i := 0; i < 8; i++ {
			var tmp []byte

			tmpSlice := sszSlice0[i*32 : (1+i)*32]
			tmp = make([]byte, 0, 32)
			tmp = append(tmp, tmpSlice...)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *TreeShapeVector8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *TreeShapeVector8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 8 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if len(o) != 32 {
				return ssz.ErrBytesLength
			}
			hh.Append(o)
		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *Uint16) SizeSSZ() int {
	size := 2

	return size
}

func (c *Uint16) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Uint16) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = binary.LittleEndian.AppendUint16(dst, c.A)

	return dst, err
}

func (c *Uint16) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 2 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:2] // c.A

	// Field 0: A
	c.A = binary.LittleEndian.Uint16(sszSlice0)
	return err
}

func (c *Uint16) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Uint16) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint16(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *Uint256) SizeSSZ() int {
	size := 32

	return size
}

func (c *Uint256) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Uint256) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = binary.LittleEndian.AppendUint64(dst, c.A[0])
	dst = binary.LittleEndian.AppendUint64(dst, c.A[1])
	dst = binary.LittleEndian.AppendUint64(dst, c.A[2])
	dst = binary.LittleEndian.AppendUint64(dst, c.A[3])

	return dst, err
}

func (c *Uint256) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 32 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:32] // c.A

	// Field 0: A
	c.A[0] = binary.LittleEndian.Uint64(sszSlice0[0:8])
	c.A[1] = binary.LittleEndian.Uint64(sszSlice0[8:16])
	c.A[2] = binary.LittleEndian.Uint64(sszSlice0[16:24])
	c.A[3] = binary.LittleEndian.Uint64(sszSlice0[24:32])
	return err
}

func (c *Uint256) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Uint256) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.AppendUint64(c.A[0])
	hh.AppendUint64(c.A[1])
	hh.AppendUint64(c.A[2])
	hh.AppendUint64(c.A[3])
	hh.Merkleize(indx)
	return nil
}

func (c *Uint32) SizeSSZ() int {
	size := 4

	return size
}

func (c *Uint32) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Uint32) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = binary.LittleEndian.AppendUint32(dst, c.A)

	return dst, err
}

func (c *Uint32) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 4 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:4] // c.A

	// Field 0: A
	c.A = binary.LittleEndian.Uint32(sszSlice0)
	return err
}

func (c *Uint32) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Uint32) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint32(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *Uint64) SizeSSZ() int {
	size := 8

	return size
}

func (c *Uint64) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Uint64) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = binary.LittleEndian.AppendUint64(dst, c.A)

	return dst, err
}

func (c *Uint64) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 8 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:8] // c.A

	// Field 0: A
	c.A = binary.LittleEndian.Uint64(sszSlice0)
	return err
}

func (c *Uint64) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Uint64) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint64(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *Uint8) SizeSSZ() int {
	size := 1

	return size
}

func (c *Uint8) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *Uint8) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	dst = append(dst, c.A)

	return dst, err
}

func (c *Uint8) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 1 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:1] // c.A

	// Field 0: A
	c.A = sszSlice0[0]
	return err
}

func (c *Uint8) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *Uint8) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	hh.PutUint8(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *UniformUint64List16) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *UniformUint64List16) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *UniformUint64List16) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 16 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *UniformUint64List16) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 16 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 16: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *UniformUint64List16) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *UniformUint64List16) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 16 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(16, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *UniformUint64ProgressiveList) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *UniformUint64ProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *UniformUint64ProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *UniformUint64ProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 1048576 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 1048576: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *UniformUint64ProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *UniformUint64ProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *UniformUint8List1024) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *UniformUint8List1024) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *UniformUint8List1024) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 1024 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *UniformUint8List1024) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *UniformUint8List1024) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *UniformUint8List1024) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 1024 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (1024*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *UniformUint8Vector128) SizeSSZ() int {
	size := 128

	return size
}

func (c *UniformUint8Vector128) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *UniformUint8Vector128) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 128 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *UniformUint8Vector128) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 128 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:128] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 128)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *UniformUint8Vector128) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *UniformUint8Vector128) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 128 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *UniformUint8Vector96) SizeSSZ() int {
	size := 96

	return size
}

func (c *UniformUint8Vector96) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *UniformUint8Vector96) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error

	// Field 0: A
	if len(c.A) != 96 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.A...)

	return dst, err
}

func (c *UniformUint8Vector96) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size != 96 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:96] // c.A

	// Field 0: A
	c.A = make([]byte, 0, 96)
	c.A = append(c.A, sszSlice0...)
	return err
}

func (c *UniformUint8Vector96) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *UniformUint8Vector96) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) != 96 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.A)
	hh.Merkleize(indx)
	return nil
}

func (c *VarElemList5) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o)
	}
	return size
}

func (c *VarElemList5) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *VarElemList5) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o)
	}

	// Field 0: A
	if len(c.A) > 5 {
		return nil, ssz.ErrListTooBig
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o)
		}
	}
	for _, o := range c.A {
		if len(o) > 8 {
			return nil, ssz.ErrListTooBig
		}
		dst = append(dst, o...)
	}
	return dst, err
}

func (c *VarElemList5) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 5 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 5: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]byte, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp []byte

				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				tmp = append([]byte{}, tmpSlice...)
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]byte, 0)
		}
	}
	return err
}

func (c *VarElemList5) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *VarElemList5) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 5 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {

			{
				if len(o) > 8 {
					return ssz.ErrBytesLength
				}
				subIndx := hh.Index()
				hh.AppendBytes32(o)
				numItems := uint64(len(o))
				hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
			}

		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 5)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *VarElemOuterList3) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		for _, o := range o {
			size += 4
			size += len(o)
		}
	}
	return size
}

func (c *VarElemOuterList3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *VarElemOuterList3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		for _, o := range o {
			offset += 4
			offset += len(o)
		}
	}

	// Field 0: A
	if len(c.A) > 3 {
		return nil, ssz.ErrListTooBig
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			for _, o := range o {
				offset += 4
				offset += len(o)
			}
		}
	}
	for _, o := range c.A {
		if len(o) > 4 {
			return nil, ssz.ErrListTooBig
		}
		{
			offset = 4 * len(o)
			for _, oo := range o {
				dst = ssz.WriteOffset(dst, offset)
				offset += len(oo)
			}
		}
		for _, oo := range o {
			if len(oo) > 8 {
				return nil, ssz.ErrListTooBig
			}
			dst = append(dst, oo...)
		}
	}
	return dst, err
}

func (c *VarElemOuterList3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 3 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 3: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][][]byte, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp [][]byte

				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				{
					// empty lists are zero length, so make sure there is room for an offset
					// before attempting to unmarshal it
					if len(tmpSlice) > 3 {
						startOffset := ssz.ReadOffset(tmpSlice[0:4])
						if startOffset == 0 {
							return fmt.Errorf("encountered invalid offset of 0 when decoding tmp")
						}
						if startOffset%4 != 0 {
							return fmt.Errorf("misaligned list bytes: when decoding tmp, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
						}
						listLen := startOffset / 4
						if listLen > 4 {
							return fmt.Errorf("ssz-max exceeded: tmp has %d elements, ssz-max is 4: %w", listLen, ssz.ErrListTooBig)
						}
						totalVarBytes := uint64(len(tmpSlice))
						if totalVarBytes < startOffset {
							return fmt.Errorf("list bytes too short to contain an offset when decoding tmp")
						}
						tmp = make([][]byte, listLen)
						var tmpSlice2 []byte
						for i := uint64(0); i < listLen; i++ {
							var tmp2 []byte

							endOffset := totalVarBytes
							if i+1 != listLen {
								endOffset = ssz.ReadOffset(tmpSlice[(i+1)*4 : (i+2)*4])
								if totalVarBytes < endOffset {
									return fmt.Errorf("offset %d points past the end of buffer when decoding tmp", endOffset)
								}
							}
							if endOffset < startOffset {
								return fmt.Errorf("offset %d is not greater than start offset %d when decoding tmp", endOffset, startOffset)
							}
							tmpSlice2 = tmpSlice[startOffset:endOffset]
							tmp2 = append([]byte{}, tmpSlice2...)
							tmp[i] = tmp2
							startOffset = endOffset
						}
					} else {
						if len(tmpSlice) > 0 {
							return fmt.Errorf("list bytes too short to contain an offset when decoding tmp")
						}
						tmp = make([][]byte, 0)
					}
				}
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][][]byte, 0)
		}
	}
	return err
}

func (c *VarElemOuterList3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *VarElemOuterList3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 3 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			{
				if len(o) > 4 {
					return ssz.ErrListTooBig
				}
				subIndx := hh.Index()
				for _, oo := range o {

					{
						if len(oo) > 8 {
							return ssz.ErrBytesLength
						}
						subIndx := hh.Index()
						hh.AppendBytes32(oo)
						numItems := uint64(len(oo))
						hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
					}

				}
				hh.MerkleizeWithMixin(subIndx, uint64(len(o)), 4)
			}
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 3)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *VarElemRecordList4) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += o.SizeSSZ()
	}
	return size
}

func (c *VarElemRecordList4) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *VarElemRecordList4) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += o.SizeSSZ()
	}

	// Field 0: A
	if len(c.A) > 4 {
		return nil, ssz.ErrListTooBig
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += o.SizeSSZ()
		}
	}
	for _, o := range c.A {
		if dst, err = o.MarshalSSZTo(dst); err != nil {
			return nil, fmt.Errorf("A: %w", err)
		}
	}
	return dst, err
}

func (c *VarElemRecordList4) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 4 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 4: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([]*VarElemRecordList4AElem, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp *VarElemRecordList4AElem
				tmp = new(VarElemRecordList4AElem)
				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				if err = tmp.UnmarshalSSZ(tmpSlice); err != nil {
					return fmt.Errorf("A: %w", err)
				}
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([]*VarElemRecordList4AElem, 0)
		}
	}
	return err
}

func (c *VarElemRecordList4) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *VarElemRecordList4) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 4 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			if err := o.HashTreeRootWith(hh); err != nil {
				return fmt.Errorf("A: %w", err)
			}
		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 4)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *VarElemRecordList4AElem) SizeSSZ() int {
	size := 8
	size += len(c.Payload)
	return size
}

func (c *VarElemRecordList4AElem) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *VarElemRecordList4AElem) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 8

	// Field 0: Tag
	dst = binary.LittleEndian.AppendUint32(dst, c.Tag)

	// Field 1: Payload
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Payload)

	// Field 1: Payload
	if len(c.Payload) > 8 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Payload...)
	return dst, err
}

func (c *VarElemRecordList4AElem) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 8 {
		return ssz.ErrSize
	}

	sszSlice0 := buf[0:4] // c.Tag

	sszVarOffset1 := ssz.ReadOffset(buf[4:8]) // c.Payload
	if sszVarOffset1 != 8 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset1 > size {
		return ssz.ErrOffset
	}
	sszSlice1 := buf[sszVarOffset1:] // c.Payload

	// Field 0: Tag
	c.Tag = binary.LittleEndian.Uint32(sszSlice0)

	// Field 1: Payload
	c.Payload = append([]byte{}, sszSlice1...)
	return err
}

func (c *VarElemRecordList4AElem) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *VarElemRecordList4AElem) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Tag
	hh.PutUint32(c.Tag)
	// Field 1: Payload

	{
		if len(c.Payload) > 8 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Payload)
		numItems := uint64(len(c.Payload))
		hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *VarElemVector3) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o)
	}
	return size
}

func (c *VarElemVector3) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *VarElemVector3) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o)
	}

	// Field 0: A
	if len(c.A) != 3 {
		return nil, ssz.ErrBytesLength
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o)
		}
	}
	for _, o := range c.A {
		if len(o) > 8 {
			return nil, ssz.ErrListTooBig
		}
		dst = append(dst, o...)
	}
	return dst, err
}

func (c *VarElemVector3) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0) < 4*3 {
			return fmt.Errorf("vector bytes too short to contain offsets when decoding c.A: %w", ssz.ErrSize)
		}
		startOffset := ssz.ReadOffset(sszSlice0[0:4])
		if startOffset != 4*3 {
			return fmt.Errorf("invalid initial offset %d when decoding c.A, expected %d: %w", startOffset, 4*3, ssz.ErrInvalidVariableOffset)
		}
		totalVarBytes := uint64(len(sszSlice0))
		c.A = make([][]byte, 3)
		var tmpSlice []byte
		for i := uint64(0); i < 3; i++ {
			var tmp []byte

			endOffset := totalVarBytes
			if i+1 != 3 {
				endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
				if totalVarBytes < endOffset {
					return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
				}
			}
			if endOffset < startOffset {
				return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
			}
			tmpSlice = sszSlice0[startOffset:endOffset]
			tmp = append([]byte{}, tmpSlice...)
			c.A[i] = tmp
			startOffset = endOffset
		}
	}
	return err
}

func (c *VarElemVector3) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *VarElemVector3) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) != 3 {
			return ssz.ErrVectorLength
		}
		subIndx := hh.Index()
		for _, o := range c.A {

			{
				if len(o) > 8 {
					return ssz.ErrBytesLength
				}
				subIndx := hh.Index()
				hh.AppendBytes32(o)
				numItems := uint64(len(o))
				hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
			}

		}
		hh.Merkleize(subIndx)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *WideOffsetPair) SizeSSZ() int {
	size := 8
	size += len(c.Head)
	size += len(c.Tail)
	return size
}

func (c *WideOffsetPair) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *WideOffsetPair) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 8

	// Field 0: Head
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Head)

	// Field 1: Tail
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Tail)

	// Field 0: Head
	if len(c.Head) > 512 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Head...)

	// Field 1: Tail
	if len(c.Tail) > 512 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Tail...)
	return dst, err
}

func (c *WideOffsetPair) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 8 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.Head
	if sszVarOffset0 != 8 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszVarOffset1 := ssz.ReadOffset(buf[4:8]) // c.Tail
	if sszVarOffset1 > size || sszVarOffset1 < sszVarOffset0 {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:sszVarOffset1] // c.Head
	sszSlice1 := buf[sszVarOffset1:]              // c.Tail

	// Field 0: Head
	c.Head = append([]byte{}, sszSlice0...)

	// Field 1: Tail
	c.Tail = append([]byte{}, sszSlice1...)
	return err
}

func (c *WideOffsetPair) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *WideOffsetPair) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: Head

	{
		if len(c.Head) > 512 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Head)
		numItems := uint64(len(c.Head))
		hh.MerkleizeWithMixin(subIndx, numItems, (512*1+31)/32)
	}

	// Field 1: Tail

	{
		if len(c.Tail) > 512 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Tail)
		numItems := uint64(len(c.Tail))
		hh.MerkleizeWithMixin(subIndx, numItems, (512*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *WideSpacedOffsets) SizeSSZ() int {
	size := 402
	size += len(c.First)
	size += len(c.Second)
	size += len(c.Third)
	size += len(c.Fourth)
	return size
}

func (c *WideSpacedOffsets) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *WideSpacedOffsets) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 402

	// Field 0: First
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.First)

	// Field 1: Flags256
	if len([]byte(c.Flags256)) != 32 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, []byte(c.Flags256)...)

	// Field 2: Second
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Second)

	// Field 3: Flags257
	if len(c.Flags257) != 33 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.Flags257...)

	// Field 4: Third
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Third)

	// Field 5: Flags1280
	if len(c.Flags1280) != 160 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.Flags1280...)

	// Field 6: Fourth
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.Fourth)

	// Field 7: Flags1281
	if len(c.Flags1281) != 161 {
		return nil, ssz.ErrBytesLength
	}
	dst = append(dst, c.Flags1281...)

	// Field 0: First
	if len(c.First) > 512 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.First...)

	// Field 2: Second
	if len(c.Second) > 512 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Second...)

	// Field 4: Third
	if len(c.Third) > 512 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Third...)

	// Field 6: Fourth
	if len(c.Fourth) > 512 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.Fourth...)
	return dst, err
}

func (c *WideSpacedOffsets) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 402 {
		return ssz.ErrSize
	}

	sszSlice1 := buf[4:36]    // c.Flags256
	sszSlice3 := buf[40:73]   // c.Flags257
	sszSlice5 := buf[77:237]  // c.Flags1280
	sszSlice7 := buf[241:402] // c.Flags1281

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.First
	if sszVarOffset0 != 402 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszVarOffset2 := ssz.ReadOffset(buf[36:40]) // c.Second
	if sszVarOffset2 > size || sszVarOffset2 < sszVarOffset0 {
		return ssz.ErrOffset
	}
	sszVarOffset4 := ssz.ReadOffset(buf[73:77]) // c.Third
	if sszVarOffset4 > size || sszVarOffset4 < sszVarOffset2 {
		return ssz.ErrOffset
	}
	sszVarOffset6 := ssz.ReadOffset(buf[237:241]) // c.Fourth
	if sszVarOffset6 > size || sszVarOffset6 < sszVarOffset4 {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:sszVarOffset2] // c.First
	sszSlice2 := buf[sszVarOffset2:sszVarOffset4] // c.Second
	sszSlice4 := buf[sszVarOffset4:sszVarOffset6] // c.Third
	sszSlice6 := buf[sszVarOffset6:]              // c.Fourth

	// Field 0: First
	c.First = append([]byte{}, sszSlice0...)

	// Field 1: Flags256
	c.Flags256 = make([]byte, 0, 32)
	c.Flags256 = append(c.Flags256, go_bitfield.Bitvector256(sszSlice1)...)

	// Field 2: Second
	c.Second = append([]byte{}, sszSlice2...)

	// Field 3: Flags257
	c.Flags257 = make([]byte, 0, 33)
	c.Flags257 = append(c.Flags257, sszSlice3...)

	// Field 4: Third
	c.Third = append([]byte{}, sszSlice4...)

	// Field 5: Flags1280
	c.Flags1280 = make([]byte, 0, 160)
	c.Flags1280 = append(c.Flags1280, sszSlice5...)

	// Field 6: Fourth
	c.Fourth = append([]byte{}, sszSlice6...)

	// Field 7: Flags1281
	c.Flags1281 = make([]byte, 0, 161)
	c.Flags1281 = append(c.Flags1281, sszSlice7...)
	return err
}

func (c *WideSpacedOffsets) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *WideSpacedOffsets) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: First

	{
		if len(c.First) > 512 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.First)
		numItems := uint64(len(c.First))
		hh.MerkleizeWithMixin(subIndx, numItems, (512*1+31)/32)
	}

	// Field 1: Flags256
	if len([]byte(c.Flags256)) != 32 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes([]byte(c.Flags256))
	// Field 2: Second

	{
		if len(c.Second) > 512 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Second)
		numItems := uint64(len(c.Second))
		hh.MerkleizeWithMixin(subIndx, numItems, (512*1+31)/32)
	}

	// Field 3: Flags257
	if len(c.Flags257) != 33 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.Flags257)
	// Field 4: Third

	{
		if len(c.Third) > 512 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Third)
		numItems := uint64(len(c.Third))
		hh.MerkleizeWithMixin(subIndx, numItems, (512*1+31)/32)
	}

	// Field 5: Flags1280
	if len(c.Flags1280) != 160 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.Flags1280)
	// Field 6: Fourth

	{
		if len(c.Fourth) > 512 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.Fourth)
		numItems := uint64(len(c.Fourth))
		hh.MerkleizeWithMixin(subIndx, numItems, (512*1+31)/32)
	}

	// Field 7: Flags1281
	if len(c.Flags1281) != 161 {
		return ssz.ErrBytesLength
	}
	hh.PutBytes(c.Flags1281)
	hh.Merkleize(indx)
	return nil
}

func (c *WideTableList64) SizeSSZ() int {
	size := 4
	for _, o := range c.A {
		size += 4
		size += len(o)
	}
	return size
}

func (c *WideTableList64) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *WideTableList64) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	for _, o := range c.A {
		offset += 4
		offset += len(o)
	}

	// Field 0: A
	if len(c.A) > 64 {
		return nil, ssz.ErrListTooBig
	}
	{
		offset = 4 * len(c.A)
		for _, o := range c.A {
			dst = ssz.WriteOffset(dst, offset)
			offset += len(o)
		}
	}
	for _, o := range c.A {
		if len(o) > 8 {
			return nil, ssz.ErrListTooBig
		}
		dst = append(dst, o...)
	}
	return dst, err
}

func (c *WideTableList64) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		// empty lists are zero length, so make sure there is room for an offset
		// before attempting to unmarshal it
		if len(sszSlice0) > 3 {
			startOffset := ssz.ReadOffset(sszSlice0[0:4])
			if startOffset == 0 {
				return fmt.Errorf("encountered invalid offset of 0 when decoding c.A")
			}
			if startOffset%4 != 0 {
				return fmt.Errorf("misaligned list bytes: when decoding c.A, end-of-list offset is %d, which is not a multiple of 4 (offset size)", startOffset)
			}
			listLen := startOffset / 4
			if listLen > 64 {
				return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 64: %w", listLen, ssz.ErrListTooBig)
			}
			totalVarBytes := uint64(len(sszSlice0))
			if totalVarBytes < startOffset {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]byte, listLen)
			var tmpSlice []byte
			for i := uint64(0); i < listLen; i++ {
				var tmp []byte

				endOffset := totalVarBytes
				if i+1 != listLen {
					endOffset = ssz.ReadOffset(sszSlice0[(i+1)*4 : (i+2)*4])
					if totalVarBytes < endOffset {
						return fmt.Errorf("offset %d points past the end of buffer when decoding c.A", endOffset)
					}
				}
				if endOffset < startOffset {
					return fmt.Errorf("offset %d is not greater than start offset %d when decoding c.A", endOffset, startOffset)
				}
				tmpSlice = sszSlice0[startOffset:endOffset]
				tmp = append([]byte{}, tmpSlice...)
				c.A[i] = tmp
				startOffset = endOffset
			}
		} else {
			if len(sszSlice0) > 0 {
				return fmt.Errorf("list bytes too short to contain an offset when decoding c.A")
			}
			c.A = make([][]byte, 0)
		}
	}
	return err
}

func (c *WideTableList64) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *WideTableList64) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 64 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {

			{
				if len(o) > 8 {
					return ssz.ErrBytesLength
				}
				subIndx := hh.Index()
				hh.AppendBytes32(o)
				numItems := uint64(len(o))
				hh.MerkleizeWithMixin(subIndx, numItems, (8*1+31)/32)
			}

		}
		hh.MerkleizeWithMixin(subIndx, uint64(len(c.A)), 64)
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ZeroBoundProgressiveList) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *ZeroBoundProgressiveList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ZeroBoundProgressiveList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *ZeroBoundProgressiveList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ZeroBoundProgressiveList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ZeroBoundProgressiveList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		hh.MerkleizeProgressiveWithMixin(subIndx, uint64(len(c.A)))
	}
	hh.Merkleize(indx)
	return nil
}

func (c *ZeroCapacityBitList) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ZeroCapacityBitList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ZeroCapacityBitList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 0 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ZeroCapacityBitList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	if err = ssz.ValidateBitlist(sszSlice0, 0); err != nil {
		return fmt.Errorf("A: %w", err)
	}
	c.A = append([]byte{}, go_bitfield.Bitlist(sszSlice0)...)
	return err
}

func (c *ZeroCapacityBitList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ZeroCapacityBitList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	if len(c.A) == 0 {
		return ssz.ErrEmptyBitlist
	}
	hh.PutBitlist(c.A, 0)
	hh.Merkleize(indx)
	return nil
}

func (c *ZeroCapacityByteList) SizeSSZ() int {
	size := 4
	size += len(c.A)
	return size
}

func (c *ZeroCapacityByteList) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ZeroCapacityByteList) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A)

	// Field 0: A
	if len(c.A) > 0 {
		return nil, ssz.ErrListTooBig
	}
	dst = append(dst, c.A...)
	return dst, err
}

func (c *ZeroCapacityByteList) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	c.A = append([]byte{}, sszSlice0...)
	return err
}

func (c *ZeroCapacityByteList) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ZeroCapacityByteList) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A

	{
		if len(c.A) > 0 {
			return ssz.ErrBytesLength
		}
		subIndx := hh.Index()
		hh.AppendBytes32(c.A)
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, (0*1+31)/32)
	}

	hh.Merkleize(indx)
	return nil
}

func (c *ZeroCapacityUint64List) SizeSSZ() int {
	size := 4
	size += len(c.A) * 8
	return size
}

func (c *ZeroCapacityUint64List) MarshalSSZ() ([]byte, error) {
	buf := make([]byte, c.SizeSSZ())
	return c.MarshalSSZTo(buf[:0])
}

func (c *ZeroCapacityUint64List) MarshalSSZTo(dst []byte) ([]byte, error) {
	var err error
	offset := 4

	// Field 0: A
	dst = ssz.WriteOffset(dst, offset)
	offset += len(c.A) * 8

	// Field 0: A
	if len(c.A) > 0 {
		return nil, ssz.ErrListTooBig
	}
	for _, o := range c.A {
		dst = binary.LittleEndian.AppendUint64(dst, o)
	}
	return dst, err
}

func (c *ZeroCapacityUint64List) UnmarshalSSZ(buf []byte) error {
	var err error
	size := uint64(len(buf))
	if size < 4 {
		return ssz.ErrSize
	}

	sszVarOffset0 := ssz.ReadOffset(buf[0:4]) // c.A
	if sszVarOffset0 != 4 {
		return ssz.ErrInvalidVariableOffset
	}
	if sszVarOffset0 > size {
		return ssz.ErrOffset
	}
	sszSlice0 := buf[sszVarOffset0:] // c.A

	// Field 0: A
	{
		if len(sszSlice0)%8 != 0 {
			return fmt.Errorf("misaligned bytes: c.A length is %d, which is not a multiple of 8: %w", len(sszSlice0), ssz.ErrIncorrectListSize)
		}
		numElem := len(sszSlice0) / 8
		if numElem > 0 {
			return fmt.Errorf("ssz-max exceeded: c.A has %d elements, ssz-max is 0: %w", numElem, ssz.ErrListTooBig)
		}
		c.A = make([]uint64, numElem)
		for i := 0; i < numElem; i++ {
			var tmp uint64

			tmpSlice := sszSlice0[i*8 : (1+i)*8]
			tmp = binary.LittleEndian.Uint64(tmpSlice)
			c.A[i] = tmp
		}
	}
	return err
}

func (c *ZeroCapacityUint64List) HashTreeRoot() ([32]byte, error) {
	hh := ssz.DefaultHasherPool.Get()
	if err := c.HashTreeRootWith(hh); err != nil {
		ssz.DefaultHasherPool.Put(hh)
		return [32]byte{}, err
	}
	root, err := hh.HashRoot()
	ssz.DefaultHasherPool.Put(hh)
	return root, err
}

func (c *ZeroCapacityUint64List) HashTreeRootWith(hh *ssz.Hasher) (err error) {
	indx := hh.Index()
	// Field 0: A
	{
		if len(c.A) > 0 {
			return ssz.ErrListTooBig
		}
		subIndx := hh.Index()
		for _, o := range c.A {
			hh.AppendUint64(o)
		}
		hh.FillUpTo32()
		numItems := uint64(len(c.A))
		hh.MerkleizeWithMixin(subIndx, numItems, ssz.CalculateLimit(0, numItems, 8))
	}
	hh.Merkleize(indx)
	return nil
}
