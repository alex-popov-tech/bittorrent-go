package network

import (
	"encoding/binary"
)

func (p Peer) Bitfield(pieces []bool) error {
	bitfield := make([]byte, (len(pieces)+7)/8)

	for i, piece := range pieces {
		if piece {
			bitfield[i/8] |= 1 << (7 - i%8)
		}
	}

	id := getIdByName("bitfield")
	length := uint32(1 + len(bitfield))

	message := make([]byte, length+4)
	binary.BigEndian.PutUint32(message[0:4], length)
	message[4] = id
	copy(message[5:], bitfield)

	_, err := p.conn.Write(message)
	return err
}

// WARNING:
//
//	function is not aware of how many pieces are there, so it rounds it up to nearest byte
//	and can contain extra elements. When using, ALWAYS cut the expected pieces with
//
//	pieces := parseBitfieldMessage(...)[:expectedPieces]
//
// Example: a torrent with 10 pieces → ceil(10/8) = 2 bitmap bytes, peer has pieces 0–7 and 9:
//
//	byte:      0     1     2     3     4     5     6
//	        ┌─────┬─────┬─────┬─────┬─────┬─────┬─────┐
//	        │ 0x00│ 0x00│ 0x00│ 0x03│ 0x05│ 0xFF│ 0x40│
//	        └─────┴─────┴─────┴─────┴─────┴─────┴─────┘
//	        └────── length = 3 ─────┘└ id ┘└─ bitmap ─┘
//	               (1 + 2 bytes)
//
//	bitmap byte 0 = 0xFF:               bitmap byte 1 = 0x40:
//	  bit:    7 6 5 4 3 2 1 0             bit:    7 6 5 4 3 2 1 0
//	          1 1 1 1 1 1 1 1                     0 1 0 0 0 0 0 0
//	  piece:  0 1 2 3 4 5 6 7             piece:  8 9 │ └── padding ┘
//	          └── has all 8 ──┘                     └ has 9   always 0
//
// Note the direction: piece 0 is the high bit of byte 0, and the last 6 bits of byte 1 are padding (pieces 10–15 don't exist, must be 0).
func parseBitfieldMessage(message []byte) []bool {
	bitmap := message[5:]

	res := make([]bool, len(bitmap)*8)

	for byteIndex := uint32(0); byteIndex*8 < uint32(len(res)); byteIndex++ {
		b := bitmap[byteIndex]
		for bitIndex := uint32(0); bitIndex < 8; bitIndex++ {
			if (b<<bitIndex)&0b10000000 == 0b10000000 {
				res[byteIndex*8+bitIndex] = true
			}
		}
	}

	return res
}
