package network

import (
	"encoding/binary"
)

// blockOffset - byte offset within the piece
// blockLength - block size in bytes
func (p Peer) Request(pieceIndex, blockOffset, blockLength uint32) error {
	id := getIdByName("request")
	length := uint32(13) // fixed lengta - id(1) + index(4) + offset(4) + length(4)

	message := make([]byte, length+4)
	binary.BigEndian.PutUint32(message[0:4], length)
	message[4] = id
	binary.BigEndian.PutUint32(message[5:9], uint32(pieceIndex))
	binary.BigEndian.PutUint32(message[9:13], uint32(blockOffset))
	binary.BigEndian.PutUint32(message[13:17], uint32(blockLength))

	_, err := p.conn.Write(message)
	return err
}

type RequestPayload struct {
	Index, Offset, Length uint32
}

// bytes:
//
//	     0     1     2     3     4      5..8        9..12      13..16
//		┌─────┬─────┬─────┬─────┬─────┬───────────┬───────────┬───────────┐
//		│ 0x00│ 0x00│ 0x00│ 0x0D│ 0x06│   index   │   begin   │  length   │
//		└─────┴─────┴─────┴─────┴─────┴───────────┴───────────┴───────────┘
//		└────── length = 13 ────┘└ id ┘ uint32 BE   uint32 BE   uint32 BE
func parseRequestMessage(message []byte) RequestPayload {
	pieceIndex := binary.BigEndian.Uint32(message[5:9])
	blockOffset := binary.BigEndian.Uint32(message[9:13])
	blockLength := binary.BigEndian.Uint32(message[13:17])
	return RequestPayload{Index: pieceIndex, Offset: blockOffset, Length: blockLength}
}
