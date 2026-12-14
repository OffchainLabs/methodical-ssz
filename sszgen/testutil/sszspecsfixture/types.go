// Package sszspecsfixture holds Go types built from the ethereum/ssz-specs vector type descriptors.
package sszspecsfixture

import (
	"github.com/OffchainLabs/go-bitfield"
	"github.com/holiman/uint256"
)

var registry = map[string]struct {
	new     func() any
	wrapped bool
}{
	"BitsStruct":                         {func() any { return new(BitsStruct) }, false},
	"Boolean":                            {func() any { return new(Boolean) }, false},
	"BooleanVector3":                     {func() any { return new(BooleanVector3) }, false},
	"BoundaryBitList256":                 {func() any { return new(BoundaryBitList256) }, true},
	"BoundaryBitVector1":                 {func() any { return new(BoundaryBitVector1) }, false},
	"BoundaryBitVector255":               {func() any { return new(BoundaryBitVector255) }, false},
	"BoundaryBitVector256":               {func() any { return new(BoundaryBitVector256) }, false},
	"BoundaryBitVector257":               {func() any { return new(BoundaryBitVector257) }, false},
	"BoundaryBitVector7":                 {func() any { return new(BoundaryBitVector7) }, false},
	"BoundaryBitVector9":                 {func() any { return new(BoundaryBitVector9) }, false},
	"BoundaryUint64List32":               {func() any { return new(BoundaryUint64List32) }, true},
	"BoundedProgressiveBitList":          {func() any { return new(BoundedProgressiveBitList) }, true},
	"BoundedUint64ProgressiveList":       {func() any { return new(BoundedUint64ProgressiveList) }, true},
	"BoundedVariableProgressiveList":     {func() any { return new(BoundedVariableProgressiveList) }, true},
	"BudgetByteList33":                   {func() any { return new(BudgetByteList33) }, true},
	"BudgetFixedPair":                    {func() any { return new(BudgetFixedPair) }, false},
	"BudgetUint16List8":                  {func() any { return new(BudgetUint16List8) }, true},
	"BudgetUint16Vector4":                {func() any { return new(BudgetUint16Vector4) }, false},
	"BudgetUint32List3":                  {func() any { return new(BudgetUint32List3) }, true},
	"BudgetUint64List4":                  {func() any { return new(BudgetUint64List4) }, true},
	"Byte":                               {func() any { return new(Byte) }, false},
	"ByteList4":                          {func() any { return new(ByteList4) }, true},
	"ByteList512KiB":                     {func() any { return new(ByteList512KiB) }, true},
	"Bytes32":                            {func() any { return new(Bytes32) }, false},
	"Bytes4":                             {func() any { return new(Bytes4) }, false},
	"Bytes52":                            {func() any { return new(Bytes52) }, false},
	"Bytes64":                            {func() any { return new(Bytes64) }, false},
	"ChunkEdgeBitList512":                {func() any { return new(ChunkEdgeBitList512) }, true},
	"ChunkEdgeBitList640":                {func() any { return new(ChunkEdgeBitList640) }, true},
	"ChunkEdgeBitVector513":              {func() any { return new(ChunkEdgeBitVector513) }, false},
	"ChunkEdgeByteList96":                {func() any { return new(ChunkEdgeByteList96) }, true},
	"ChunkEdgeBytes1":                    {func() any { return new(ChunkEdgeBytes1) }, false},
	"ChunkEdgeBytes31":                   {func() any { return new(ChunkEdgeBytes31) }, false},
	"ChunkEdgeBytes33":                   {func() any { return new(ChunkEdgeBytes33) }, false},
	"ChunkEdgeBytes96":                   {func() any { return new(ChunkEdgeBytes96) }, false},
	"ConversionBitList2048":              {func() any { return new(ConversionBitList2048) }, true},
	"ConversionBodyBounded":              {func() any { return new(ConversionBodyBounded) }, false},
	"ConversionBodyProgressive":          {func() any { return new(ConversionBodyProgressive) }, false},
	"ConversionNestedList4":              {func() any { return new(ConversionNestedList4) }, true},
	"ConversionNestedProgressiveList":    {func() any { return new(ConversionNestedProgressiveList) }, true},
	"ConversionUint64List16":             {func() any { return new(ConversionUint64List16) }, true},
	"ConversionUint64List8":              {func() any { return new(ConversionUint64List8) }, true},
	"ConversionUint64ProgressiveList":    {func() any { return new(ConversionUint64ProgressiveList) }, true},
	"DensityUint16Vector16":              {func() any { return new(DensityUint16Vector16) }, false},
	"DensityUint32Vector8":               {func() any { return new(DensityUint32Vector8) }, false},
	"EmptyBytes4":                        {func() any { return new(EmptyBytes4) }, false},
	"EmptyFixedPair":                     {func() any { return new(EmptyFixedPair) }, false},
	"EmptyUint64List4":                   {func() any { return new(EmptyUint64List4) }, true},
	"EmptyUint64Vector2":                 {func() any { return new(EmptyUint64Vector2) }, false},
	"FreeUint64ProgressiveList":          {func() any { return new(FreeUint64ProgressiveList) }, true},
	"InteriorPairList4":                  {func() any { return new(InteriorPairList4) }, true},
	"InteriorTriple":                     {func() any { return new(InteriorTriple) }, false},
	"LayoutGapAtTwo":                     {func() any { return new(LayoutGapAtTwo) }, false},
	"LayoutHeadLast":                     {func() any { return new(LayoutHeadLast) }, false},
	"LayoutNarrowCollision":              {func() any { return new(LayoutNarrowCollision) }, false},
	"LayoutShapeV1":                      {func() any { return new(LayoutShapeV1) }, false},
	"LayoutShapeV2":                      {func() any { return new(LayoutShapeV2) }, false},
	"LayoutShapeV3":                      {func() any { return new(LayoutShapeV3) }, false},
	"LayoutTwoTails":                     {func() any { return new(LayoutTwoTails) }, false},
	"LayoutWideCollision":                {func() any { return new(LayoutWideCollision) }, false},
	"OffsetTableList4":                   {func() any { return new(OffsetTableList4) }, true},
	"PaddingBitList1":                    {func() any { return new(PaddingBitList1) }, true},
	"PaddingBitVector12":                 {func() any { return new(PaddingBitVector12) }, false},
	"PaddingBitVector4":                  {func() any { return new(PaddingBitVector4) }, false},
	"PaddingBitVector7":                  {func() any { return new(PaddingBitVector7) }, false},
	"PaddingBitVector9":                  {func() any { return new(PaddingBitVector9) }, false},
	"PaddingTaggedBits":                  {func() any { return new(PaddingTaggedBits) }, false},
	"ProgressiveBitList":                 {func() any { return new(ProgressiveBitList) }, true},
	"SampleAliasByteElementList8":        {func() any { return new(SampleAliasByteElementList8) }, true},
	"SampleAliasByteList8":               {func() any { return new(SampleAliasByteList8) }, true},
	"SampleBeaconStateShape":             {func() any { return new(SampleBeaconStateShape) }, false},
	"SampleBitList16":                    {func() any { return new(SampleBitList16) }, true},
	"SampleBitList8":                     {func() any { return new(SampleBitList8) }, true},
	"SampleBitListField":                 {func() any { return new(SampleBitListField) }, false},
	"SampleBitVector12":                  {func() any { return new(SampleBitVector12) }, false},
	"SampleBitVector4":                   {func() any { return new(SampleBitVector4) }, false},
	"SampleBitVector64":                  {func() any { return new(SampleBitVector64) }, false},
	"SampleBitVector8":                   {func() any { return new(SampleBitVector8) }, false},
	"SampleBooleanList8":                 {func() any { return new(SampleBooleanList8) }, true},
	"SampleBooleanVector8":               {func() any { return new(SampleBooleanVector8) }, false},
	"SampleBoundedListField":             {func() any { return new(SampleBoundedListField) }, false},
	"SampleByteList32":                   {func() any { return new(SampleByteList32) }, true},
	"SampleBytes32List8":                 {func() any { return new(SampleBytes32List8) }, true},
	"SampleBytes32ProgressiveList":       {func() any { return new(SampleBytes32ProgressiveList) }, true},
	"SampleBytes32Vector2":               {func() any { return new(SampleBytes32Vector2) }, false},
	"SampleBytesThenFlag":                {func() any { return new(SampleBytesThenFlag) }, false},
	"SampleCircle":                       {func() any { return new(SampleCircle) }, false},
	"SampleContainerWithProgressiveList": {func() any { return new(SampleContainerWithProgressiveList) }, false},
	"SampleDefaultedShape":               {func() any { return new(SampleDefaultedShape) }, false},
	"SampleFifthLevelOpened":             {func() any { return new(SampleFifthLevelOpened) }, false},
	"SampleFlagThenBytes":                {func() any { return new(SampleFlagThenBytes) }, false},
	"SampleFourthLevelExact":             {func() any { return new(SampleFourthLevelExact) }, false},
	"SampleLeadingGaps":                  {func() any { return new(SampleLeadingGaps) }, false},
	"SampleLeadingOffset":                {func() any { return new(SampleLeadingOffset) }, false},
	"SampleLevelBoundary":                {func() any { return new(SampleLevelBoundary) }, false},
	"SampleListVector3":                  {func() any { return new(SampleListVector3) }, true},
	"SampleLoneOffset":                   {func() any { return new(SampleLoneOffset) }, false},
	"SampleMixedContainer":               {func() any { return new(SampleMixedContainer) }, false},
	"SampleMultipleGaps":                 {func() any { return new(SampleMultipleGaps) }, false},
	"SampleNestedOffsets":                {func() any { return new(SampleNestedOffsets) }, false},
	"SampleNestedProgressiveList":        {func() any { return new(SampleNestedProgressiveList) }, true},
	"SampleOneField":                     {func() any { return new(SampleOneField) }, false},
	"SampleOuterShape":                   {func() any { return new(SampleOuterShape) }, false},
	"SampleProgressiveByteList":          {func() any { return new(SampleProgressiveByteList) }, true},
	"SampleProgressiveFields":            {func() any { return new(SampleProgressiveFields) }, false},
	"SampleProgressiveFlagThenBytes":     {func() any { return new(SampleProgressiveFlagThenBytes) }, false},
	"SampleSpacedFields":                 {func() any { return new(SampleSpacedFields) }, false},
	"SampleSpacedOffsets":                {func() any { return new(SampleSpacedOffsets) }, false},
	"SampleSquare":                       {func() any { return new(SampleSquare) }, false},
	"SampleSquareContainer":              {func() any { return new(SampleSquareContainer) }, false},
	"SampleSquareProgressiveList":        {func() any { return new(SampleSquareProgressiveList) }, true},
	"SampleThirdLevelExact":              {func() any { return new(SampleThirdLevelExact) }, false},
	"SampleTwoOffsets":                   {func() any { return new(SampleTwoOffsets) }, false},
	"SampleUint16Vector3":                {func() any { return new(SampleUint16Vector3) }, false},
	"SampleUint32List16":                 {func() any { return new(SampleUint32List16) }, true},
	"SampleUint64List8":                  {func() any { return new(SampleUint64List8) }, true},
	"SampleUint64ProgressiveList":        {func() any { return new(SampleUint64ProgressiveList) }, true},
	"SampleUint64Vector4":                {func() any { return new(SampleUint64Vector4) }, false},
	"SampleUint8Vector4":                 {func() any { return new(SampleUint8Vector4) }, false},
	"SampleWidestLayout":                 {func() any { return new(SampleWidestLayout) }, false},
	"ShapeBitVector40":                   {func() any { return new(ShapeBitVector40) }, false},
	"ShapeBooleanVector40":               {func() any { return new(ShapeBooleanVector40) }, false},
	"ShapeByteList80":                    {func() any { return new(ShapeByteList80) }, true},
	"ShapeBytes32":                       {func() any { return new(ShapeBytes32) }, false},
	"ShapeNestedList3":                   {func() any { return new(ShapeNestedList3) }, true},
	"ShapeNestedVector3":                 {func() any { return new(ShapeNestedVector3) }, false},
	"ShapeUint256Vector5":                {func() any { return new(ShapeUint256Vector5) }, false},
	"ShapeUint64List12":                  {func() any { return new(ShapeUint64List12) }, true},
	"ShapeUint64List8":                   {func() any { return new(ShapeUint64List8) }, true},
	"ShapeUint64Vector12":                {func() any { return new(ShapeUint64Vector12) }, false},
	"ShapeUint8Vector31":                 {func() any { return new(ShapeUint8Vector31) }, false},
	"ShapeUint8Vector32":                 {func() any { return new(ShapeUint8Vector32) }, false},
	"ShapeUint8Vector33":                 {func() any { return new(ShapeUint8Vector33) }, false},
	"SmokeBitList8":                      {func() any { return new(SmokeBitList8) }, true},
	"TreeShapeBytes32List300":            {func() any { return new(TreeShapeBytes32List300) }, true},
	"TreeShapeExpansion":                 {func() any { return new(TreeShapeExpansion) }, false},
	"TreeShapeFiveFields":                {func() any { return new(TreeShapeFiveFields) }, false},
	"TreeShapePairList5":                 {func() any { return new(TreeShapePairList5) }, true},
	"TreeShapeSevenFields":               {func() any { return new(TreeShapeSevenFields) }, false},
	"TreeShapeSummary":                   {func() any { return new(TreeShapeSummary) }, false},
	"TreeShapeVector3":                   {func() any { return new(TreeShapeVector3) }, false},
	"TreeShapeVector6":                   {func() any { return new(TreeShapeVector6) }, false},
	"TreeShapeVector8":                   {func() any { return new(TreeShapeVector8) }, false},
	"Uint16":                             {func() any { return new(Uint16) }, false},
	"Uint256":                            {func() any { return new(Uint256) }, false},
	"Uint32":                             {func() any { return new(Uint32) }, false},
	"Uint64":                             {func() any { return new(Uint64) }, false},
	"Uint8":                              {func() any { return new(Uint8) }, false},
	"UniformUint64List16":                {func() any { return new(UniformUint64List16) }, true},
	"UniformUint64ProgressiveList":       {func() any { return new(UniformUint64ProgressiveList) }, true},
	"UniformUint8List1024":               {func() any { return new(UniformUint8List1024) }, true},
	"UniformUint8Vector128":              {func() any { return new(UniformUint8Vector128) }, false},
	"UniformUint8Vector96":               {func() any { return new(UniformUint8Vector96) }, false},
	"VarElemList5":                       {func() any { return new(VarElemList5) }, true},
	"VarElemOuterList3":                  {func() any { return new(VarElemOuterList3) }, true},
	"VarElemRecordList4":                 {func() any { return new(VarElemRecordList4) }, true},
	"VarElemVector3":                     {func() any { return new(VarElemVector3) }, true},
	"WideOffsetPair":                     {func() any { return new(WideOffsetPair) }, false},
	"WideSpacedOffsets":                  {func() any { return new(WideSpacedOffsets) }, false},
	"WideTableList64":                    {func() any { return new(WideTableList64) }, true},
	"ZeroBoundProgressiveList":           {func() any { return new(ZeroBoundProgressiveList) }, true},
	"ZeroCapacityBitList":                {func() any { return new(ZeroCapacityBitList) }, true},
	"ZeroCapacityByteList":               {func() any { return new(ZeroCapacityByteList) }, true},
	"ZeroCapacityUint64List":             {func() any { return new(ZeroCapacityUint64List) }, true},
}

var unsupportedTypes = map[string]string{
	"BitList8Choice":                  "the generator has no CompatibleUnion type",
	"BitVector4Choice":                "the generator has no CompatibleUnion type",
	"BooleanChoice":                   "the generator has no CompatibleUnion type",
	"ByteList4Choice":                 "the generator has no CompatibleUnion type",
	"CompatByteSpellingUnion":         "the generator has no CompatibleUnion type",
	"CompatShapeRecordUnion":          "the generator has no CompatibleUnion type",
	"CompatShapeStreamUnion":          "the generator has no CompatibleUnion type",
	"CrossMemoChoice":                 "the generator has no CompatibleUnion type",
	"CrossNoteOrWord":                 "the generator has no CompatibleUnion type",
	"CrossRecordChoice":               "the generator has no CompatibleUnion type",
	"DensityUint128ProgressiveList":   "the generator has no uint128 type",
	"DensityUint128Vector2":           "the generator has no uint128 type",
	"DensityUint128Vector3":           "the generator has no uint128 type",
	"DensityWidthContainer":           "the generator has no uint128 type",
	"OptionBitList16Union":            "the generator has no CompatibleUnion type",
	"OptionBitVector8Union":           "the generator has no CompatibleUnion type",
	"OptionByteAlone":                 "the generator has no CompatibleUnion type",
	"OptionByteList8Union":            "the generator has no CompatibleUnion type",
	"OptionBytes4Union":               "the generator has no CompatibleUnion type",
	"OptionPointUnion":                "the generator has no CompatibleUnion type",
	"OptionUint16Vector3Union":        "the generator has no CompatibleUnion type",
	"OptionUint64Union":               "the generator has no CompatibleUnion type",
	"SampleEmptyProne":                "the generator has no CompatibleUnion type",
	"SampleNestedShape":               "the generator has no CompatibleUnion type",
	"SampleNumbers":                   "the generator has no CompatibleUnion type",
	"SampleShape":                     "the generator has no CompatibleUnion type",
	"SampleShapeContainer":            "the generator has no CompatibleUnion type",
	"SampleShapeProgressiveContainer": "the generator has no CompatibleUnion type",
	"SampleShapeProgressiveList":      "the generator has no CompatibleUnion type",
	"TaggedChoice":                    "the generator has no CompatibleUnion type",
	"Uint128":                         "the generator has no uint128 type",
	"Uint32Choice":                    "the generator has no CompatibleUnion type",
}

type BitsStruct struct {
	HeadBits bitfield.Bitlist    `ssz-max:"5"`
	Pair     []byte              `ssz-size:"1"`
	Single   []byte              `ssz-size:"1"`
	TailBits bitfield.Bitlist    `ssz-max:"6"`
	Octet    bitfield.Bitvector8 `ssz-size:"1"`
}

type Boolean struct {
	A bool
}

type BooleanVector3 struct {
	A []bool `ssz-size:"3"`
}

type BoundaryBitList256 struct {
	A bitfield.Bitlist `ssz-max:"256"`
}

type BoundaryBitVector1 struct {
	A []byte `ssz-size:"1"`
}

type BoundaryBitVector255 struct {
	A []byte `ssz-size:"32"`
}

type BoundaryBitVector256 struct {
	A bitfield.Bitvector256 `ssz-size:"32"`
}

type BoundaryBitVector257 struct {
	A []byte `ssz-size:"33"`
}

type BoundaryBitVector7 struct {
	A []byte `ssz-size:"1"`
}

type BoundaryBitVector9 struct {
	A []byte `ssz-size:"2"`
}

type BoundaryUint64List32 struct {
	A []uint64 `ssz-max:"32"`
}

type BoundedProgressiveBitList struct {
	A bitfield.Bitlist `ssz-max:"4"`
}

type BoundedUint64ProgressiveList struct {
	A []uint64 `ssz-max:"3"`
}

type BoundedVariableProgressiveList struct {
	A [][]uint16 `ssz-max:"2,4"`
}

type BudgetByteList33 struct {
	A []byte `ssz-max:"33"`
}

type BudgetFixedPair struct {
	First  uint32
	Second uint16
}

type BudgetUint16List8 struct {
	A []uint16 `ssz-max:"8"`
}

type BudgetUint16Vector4 struct {
	A []uint16 `ssz-size:"4"`
}

type BudgetUint32List3 struct {
	A []uint32 `ssz-max:"3"`
}

type BudgetUint64List4 struct {
	A []uint64 `ssz-max:"4"`
}

type Byte struct {
	A byte
}

type ByteList4 struct {
	A []byte `ssz-max:"4"`
}

type ByteList512KiB struct {
	A []byte `ssz-max:"524288"`
}

type Bytes32 struct {
	A []byte `ssz-size:"32"`
}

type Bytes4 struct {
	A []byte `ssz-size:"4"`
}

type Bytes52 struct {
	A []byte `ssz-size:"52"`
}

type Bytes64 struct {
	A []byte `ssz-size:"64"`
}

type ChunkEdgeBitList512 struct {
	A bitfield.Bitlist `ssz-max:"512"`
}

type ChunkEdgeBitList640 struct {
	A bitfield.Bitlist `ssz-max:"640"`
}

type ChunkEdgeBitVector513 struct {
	A []byte `ssz-size:"65"`
}

type ChunkEdgeByteList96 struct {
	A []byte `ssz-max:"96"`
}

type ChunkEdgeBytes1 struct {
	A []byte `ssz-size:"1"`
}

type ChunkEdgeBytes31 struct {
	A []byte `ssz-size:"31"`
}

type ChunkEdgeBytes33 struct {
	A []byte `ssz-size:"33"`
}

type ChunkEdgeBytes96 struct {
	A []byte `ssz-size:"96"`
}

type ConversionBitList2048 struct {
	A bitfield.Bitlist `ssz-max:"2048"`
}

type ConversionBodyBounded struct {
	Slot             uint64
	AttestingIndices []uint64         `ssz-max:"16"`
	AggregationBits  bitfield.Bitlist `ssz-max:"2048"`
}

type ConversionBodyProgressive struct {
	Slot             uint64
	AttestingIndices []uint64 `ssz-max:"1048576"`
	AggregationBits  bitfield.Bitlist
}

type ConversionNestedList4 struct {
	A [][]uint16 `ssz-max:"4,4"`
}

type ConversionNestedProgressiveList struct {
	A [][]uint16 `ssz-max:"1048576,4"`
}

type ConversionUint64List16 struct {
	A []uint64 `ssz-max:"16"`
}

type ConversionUint64List8 struct {
	A []uint64 `ssz-max:"8"`
}

type ConversionUint64ProgressiveList struct {
	A []uint64 `ssz-max:"1048576"`
}

type DensityUint16Vector16 struct {
	A []uint16 `ssz-size:"16"`
}

type DensityUint32Vector8 struct {
	A []uint32 `ssz-size:"8"`
}

type EmptyBytes4 struct {
	A []byte `ssz-size:"4"`
}

type EmptyFixedPair struct {
	Head uint8
	Tail uint64
}

type EmptyUint64List4 struct {
	A []uint64 `ssz-max:"4"`
}

type EmptyUint64Vector2 struct {
	A []uint64 `ssz-size:"2"`
}

type FreeUint64ProgressiveList struct {
	A []uint64 `ssz-max:"1048576"`
}

type InteriorPairList4 struct {
	A []*InteriorPairList4AElem `ssz-max:"4"`
}

type InteriorPairList4AElem struct {
	Head []byte `ssz-max:"8"`
	Tail []byte `ssz-max:"8"`
}

type InteriorTriple struct {
	First  *InteriorTripleFirst
	Middle *InteriorTripleMiddle
	Last   *InteriorTripleLast
}

type InteriorTripleFirst struct {
	Head []byte `ssz-max:"8"`
	Tail []byte `ssz-max:"8"`
}

type InteriorTripleLast struct {
	Head []byte `ssz-max:"8"`
	Tail []byte `ssz-max:"8"`
}

type InteriorTripleMiddle struct {
	Head []byte `ssz-max:"8"`
	Tail []byte `ssz-max:"8"`
}

type LayoutGapAtTwo struct {
	Slot    uint64
	Slashed bool
	Tail    uint8
}

type LayoutHeadLast struct {
	Tail []uint16 `ssz-max:"4"`
	Head uint64
}

type LayoutNarrowCollision struct {
	Tag    uint8
	Values []uint16 `ssz-max:"4"`
}

type LayoutShapeV1 struct {
	Slot    uint64
	Slashed bool
}

type LayoutShapeV2 struct {
	Slot    uint64
	Slashed bool
	Index   uint64
}

type LayoutShapeV3 struct {
	Slot  uint64
	Index uint64
}

type LayoutTwoTails struct {
	Head   uint64
	First  []uint16 `ssz-max:"4"`
	Second []uint16 `ssz-max:"4"`
}

type LayoutWideCollision struct {
	Tag    uint8
	Values []uint16 `ssz-max:"4"`
}

type OffsetTableList4 struct {
	A [][]byte `ssz-max:"4,8"`
}

type PaddingBitList1 struct {
	A bitfield.Bitlist `ssz-max:"1"`
}

type PaddingBitVector12 struct {
	A []byte `ssz-size:"2"`
}

type PaddingBitVector4 struct {
	A bitfield.Bitvector4 `ssz-size:"1"`
}

type PaddingBitVector7 struct {
	A []byte `ssz-size:"1"`
}

type PaddingBitVector9 struct {
	A []byte `ssz-size:"2"`
}

type PaddingTaggedBits struct {
	Tag  uint8
	Bits [][]byte `ssz-size:"?,2" ssz-max:"4,?"`
}

type ProgressiveBitList struct {
	A bitfield.Bitlist
}

type SampleAliasByteElementList8 struct {
	A []byte `ssz-max:"8"`
}

type SampleAliasByteList8 struct {
	A []byte `ssz-max:"8"`
}

type SampleBeaconStateShape struct {
	P00 uint64
	P01 uint64
	P02 uint64
	P03 uint64
	P04 uint64
	P05 uint64
	P06 uint64
	P07 uint64
	P11 uint64
	P12 uint64
	P13 uint64
	P14 uint64
	P15 uint64
	P16 uint64
	P17 uint64
	P18 uint64
	P19 uint64
	P20 uint64
	P21 uint64
	P22 uint64
	P23 uint64
	P24 uint64
	P25 uint64
	P26 uint64
	P27 uint64
	P29 uint64
	P30 uint64
	P31 uint64
	P32 uint64
	P33 uint64
	P34 uint64
	P35 uint64
	P36 uint64
	P37 uint64
	P38 uint64
	P39 uint64
	P40 uint64
	P41 uint64
	P42 uint64
	P43 uint64
	P44 uint64
	P45 uint64
}

type SampleBitList16 struct {
	A bitfield.Bitlist `ssz-max:"16"`
}

type SampleBitList8 struct {
	A bitfield.Bitlist `ssz-max:"8"`
}

type SampleBitListField struct {
	Head  uint8
	Flags bitfield.Bitlist `ssz-max:"12"`
}

type SampleBitVector12 struct {
	A []byte `ssz-size:"2"`
}

type SampleBitVector4 struct {
	A bitfield.Bitvector4 `ssz-size:"1"`
}

type SampleBitVector64 struct {
	A bitfield.Bitvector64 `ssz-size:"8"`
}

type SampleBitVector8 struct {
	A bitfield.Bitvector8 `ssz-size:"1"`
}

type SampleBooleanList8 struct {
	A []bool `ssz-max:"8"`
}

type SampleBooleanVector8 struct {
	A []bool `ssz-size:"8"`
}

type SampleBoundedListField struct {
	Head uint64
	Body []uint16 `ssz-max:"4"`
}

type SampleByteList32 struct {
	A []byte `ssz-max:"32"`
}

type SampleBytes32List8 struct {
	A [][]byte `ssz-size:"?,32" ssz-max:"8,?"`
}

type SampleBytes32ProgressiveList struct {
	A [][]byte `ssz-size:"?,32" ssz-max:"1048576,?"`
}

type SampleBytes32Vector2 struct {
	A [][]byte `ssz-size:"2,32"`
}

type SampleBytesThenFlag struct {
	Data []byte `ssz-max:"1"`
	Flag bool
}

type SampleCircle struct {
	Radius uint16
	Color  uint8
}

type SampleContainerWithProgressiveList struct {
	A uint16
	B []uint64 `ssz-max:"1048576"`
	C uint8
}

type SampleDefaultedShape struct {
	Weight uint64
	Flags  bitfield.Bitlist
}

type SampleFifthLevelOpened struct {
	First uint16
	Last  uint8
}

type SampleFlagThenBytes struct {
	Flag bool
	Data []byte `ssz-max:"1"`
}

type SampleFourthLevelExact struct {
	First uint16
	Last  uint8
}

type SampleLeadingGaps struct {
	C uint32
}

type SampleLeadingOffset struct {
	First []uint16 `ssz-max:"5"`
	Tail  uint32
}

type SampleLevelBoundary struct {
	First uint16
	Last  uint8
}

type SampleListVector3 struct {
	A [][]uint16 `ssz-size:"3,?" ssz-max:"?,4"`
}

type SampleLoneOffset struct {
	Only []uint64 `ssz-max:"6"`
}

type SampleMixedContainer struct {
	Head uint64
	Body []uint64 `ssz-max:"8"`
	Tail []byte   `ssz-size:"4"`
}

type SampleMultipleGaps struct {
	A uint8
	B uint16
	C uint32
}

type SampleNestedOffsets struct {
	Head  uint8
	Inner *SampleNestedOffsetsInner
	Tail  uint32
}

type SampleNestedOffsetsInner struct {
	Tag   uint16
	Items []uint16 `ssz-max:"5"`
}

type SampleNestedProgressiveList struct {
	A [][]uint16 `ssz-max:"1048576,1048576"`
}

type SampleOneField struct {
	A uint16
}

type SampleOuterShape struct {
	Head  uint8
	Inner *SampleOuterShapeInner
}

type SampleOuterShapeInner struct {
	X uint16
	Y uint8
}

type SampleProgressiveByteList struct {
	A []byte `ssz-max:"1048576"`
}

type SampleProgressiveFields struct {
	Head    uint64
	Numbers []uint64 `ssz-max:"1048576"`
	Flags   bitfield.Bitlist
}

type SampleProgressiveFlagThenBytes struct {
	Flag bool
	Data []byte `ssz-max:"1"`
}

type SampleSpacedFields struct {
	Head   uint8
	First  []uint16 `ssz-max:"4"`
	Middle uint32
	Second []uint16 `ssz-max:"4"`
}

type SampleSpacedOffsets struct {
	Head   uint8
	First  []uint64 `ssz-max:"6"`
	Middle uint32
	Second []uint16 `ssz-max:"5"`
	Tail   uint16
}

type SampleSquare struct {
	Side  uint16
	Color uint8
}

type SampleSquareContainer struct {
	Tag   uint8
	Shape *SampleSquareContainerShape
}

type SampleSquareContainerShape struct {
	Side  uint16
	Color uint8
}

type SampleSquareProgressiveList struct {
	A []*SampleSquareProgressiveListAElem `ssz-max:"1048576"`
}

type SampleSquareProgressiveListAElem struct {
	Side  uint16
	Color uint8
}

type SampleThirdLevelExact struct {
	First uint16
	Last  uint8
}

type SampleTwoOffsets struct {
	Head   uint8
	First  []uint64 `ssz-max:"6"`
	Second []uint16 `ssz-max:"5"`
}

type SampleUint16Vector3 struct {
	A []uint16 `ssz-size:"3"`
}

type SampleUint32List16 struct {
	A []uint32 `ssz-max:"16"`
}

type SampleUint64List8 struct {
	A []uint64 `ssz-max:"8"`
}

type SampleUint64ProgressiveList struct {
	A []uint64 `ssz-max:"1048576"`
}

type SampleUint64Vector4 struct {
	A []uint64 `ssz-size:"4"`
}

type SampleUint8Vector4 struct {
	A []uint8 `ssz-size:"4"`
}

type SampleWidestLayout struct {
	Tail uint8
}

type ShapeBitVector40 struct {
	A []byte `ssz-size:"5"`
}

type ShapeBooleanVector40 struct {
	A []bool `ssz-size:"40"`
}

type ShapeByteList80 struct {
	A []byte `ssz-max:"80"`
}

type ShapeBytes32 struct {
	A []byte `ssz-size:"32"`
}

type ShapeNestedList3 struct {
	A [][]uint64 `ssz-size:"?,6" ssz-max:"3,?"`
}

type ShapeNestedVector3 struct {
	A [][]uint64 `ssz-size:"3,6"`
}

type ShapeUint256Vector5 struct {
	A []uint256.Int `ssz-size:"5"`
}

type ShapeUint64List12 struct {
	A []uint64 `ssz-max:"12"`
}

type ShapeUint64List8 struct {
	A []uint64 `ssz-max:"8"`
}

type ShapeUint64Vector12 struct {
	A []uint64 `ssz-size:"12"`
}

type ShapeUint8Vector31 struct {
	A []uint8 `ssz-size:"31"`
}

type ShapeUint8Vector32 struct {
	A []uint8 `ssz-size:"32"`
}

type ShapeUint8Vector33 struct {
	A []uint8 `ssz-size:"33"`
}

type SmokeBitList8 struct {
	A bitfield.Bitlist `ssz-max:"8"`
}

type TreeShapeBytes32List300 struct {
	A [][]byte `ssz-size:"?,32" ssz-max:"300,?"`
}

type TreeShapeExpansion struct {
	Slot uint64
	Body *TreeShapeExpansionBody
	Flag bool
}

type TreeShapeExpansionBody struct {
	Epoch uint64
	Root  []byte `ssz-size:"32"`
}

type TreeShapeFiveFields struct {
	A uint8
	B uint16
	C uint32
	D uint64
	E bool
}

type TreeShapePairList5 struct {
	A []*TreeShapePairList5AElem `ssz-max:"5"`
}

type TreeShapePairList5AElem struct {
	A uint64
	B uint32
}

type TreeShapeSevenFields struct {
	A uint8
	B uint16
	C uint32
	D uint64
	E bool
	F uint8
	G uint32
}

type TreeShapeSummary struct {
	Slot uint64
	Body []byte `ssz-size:"32"`
	Flag bool
}

type TreeShapeVector3 struct {
	A [][]byte `ssz-size:"3,32"`
}

type TreeShapeVector6 struct {
	A [][]byte `ssz-size:"6,32"`
}

type TreeShapeVector8 struct {
	A [][]byte `ssz-size:"8,32"`
}

type Uint16 struct {
	A uint16
}

type Uint256 struct {
	A uint256.Int
}

type Uint32 struct {
	A uint32
}

type Uint64 struct {
	A uint64
}

type Uint8 struct {
	A uint8
}

type UniformUint64List16 struct {
	A []uint64 `ssz-max:"16"`
}

type UniformUint64ProgressiveList struct {
	A []uint64 `ssz-max:"1048576"`
}

type UniformUint8List1024 struct {
	A []uint8 `ssz-max:"1024"`
}

type UniformUint8Vector128 struct {
	A []uint8 `ssz-size:"128"`
}

type UniformUint8Vector96 struct {
	A []uint8 `ssz-size:"96"`
}

type VarElemList5 struct {
	A [][]byte `ssz-max:"5,8"`
}

type VarElemOuterList3 struct {
	A [][][]byte `ssz-max:"3,4,8"`
}

type VarElemRecordList4 struct {
	A []*VarElemRecordList4AElem `ssz-max:"4"`
}

type VarElemRecordList4AElem struct {
	Tag     uint32
	Payload []byte `ssz-max:"8"`
}

type VarElemVector3 struct {
	A [][]byte `ssz-size:"3,?" ssz-max:"?,8"`
}

type WideOffsetPair struct {
	Head []byte `ssz-max:"512"`
	Tail []byte `ssz-max:"512"`
}

type WideSpacedOffsets struct {
	First     []byte                `ssz-max:"512"`
	Flags256  bitfield.Bitvector256 `ssz-size:"32"`
	Second    []byte                `ssz-max:"512"`
	Flags257  []byte                `ssz-size:"33"`
	Third     []byte                `ssz-max:"512"`
	Flags1280 []byte                `ssz-size:"160"`
	Fourth    []byte                `ssz-max:"512"`
	Flags1281 []byte                `ssz-size:"161"`
}

type WideTableList64 struct {
	A [][]byte `ssz-max:"64,8"`
}

type ZeroBoundProgressiveList struct {
	A []uint64 `ssz-max:"0"`
}

type ZeroCapacityBitList struct {
	A bitfield.Bitlist `ssz-max:"0"`
}

type ZeroCapacityByteList struct {
	A []byte `ssz-max:"0"`
}

type ZeroCapacityUint64List struct {
	A []uint64 `ssz-max:"0"`
}
