package spin2

import "strconv"

// Block is the kind of a source block, the value of a TypeBlock token.
type Block uint8

// Blocks.
const (
	BlockCon Block = iota
	BlockObj
	BlockVar
	BlockPub
	BlockPri
	BlockDat
)

var blockNames = [...]string{
	BlockCon: "block_con",
	BlockObj: "block_obj",
	BlockVar: "block_var",
	BlockPub: "block_pub",
	BlockPri: "block_pri",
	BlockDat: "block_dat",
}

// String is PNut's name of the block, such as "block_con".
func (b Block) String() string {
	if int(b) < len(blockNames) {
		return blockNames[b]
	}
	return "Block(" + strconv.Itoa(int(b)) + ")"
}
