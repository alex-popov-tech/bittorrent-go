package network

import "encoding/binary"

type PiecePayload struct {
	Index uint32
	Begin uint32
	Block []byte
}

// Example: block 2 of piece 3 (begin = 32768 = 0x8000), full 16 KiB block:
//
//	byte:      0     1     2     3     4     5     6     7     8
//	        ┌─────┬─────┬─────┬─────┬─────┬─────┬─────┬─────┬─────┐
//	        │ 0x00│ 0x00│ 0x40│ 0x09│ 0x07│ 0x00│ 0x00│ 0x00│ 0x03│ ...
//	        └─────┴─────┴─────┴─────┴─────┴─────┴─────┴─────┴─────┘
//	        └──── length = 16393 ───┘└ id ┘└────── index = 3 ─────┘
//	              (9 + 16384)
//
//	byte:      9    10    11    12    13   ...                16392
//	        ┌─────┬─────┬─────┬─────┬─────────────────────────────┐
//	     …  │ 0x00│ 0x00│ 0x80│ 0x00│      block data (16384 B)   │
//	        └─────┴─────┴─────┴─────┴─────────────────────────────┘
//	        └──── begin = 32768 ────┘└── size = length − 9, not ──┘
//	                                      in any field — computed
//
// The block's size has no field of its own — it's length prefix − 9.
// This is the only message where you derive a size instead of reading it.
func parsePieceMessage(message []byte) PiecePayload {
	index := binary.BigEndian.Uint32(message[5:9])
	begin := binary.BigEndian.Uint32(message[9:13])
	block := message[13:]
	return PiecePayload{Index: index, Begin: begin, Block: block}
}
