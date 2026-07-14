package network

import (
	"encoding/binary"
)

func (p Peer) Interested() error {
	id := getIdByName("interested")
	length := uint32(1)

	message := make([]byte, 5)
	message[4] = id
	binary.BigEndian.PutUint32(message[0:4], length)

	_, err := p.conn.Write(message)
	return err
}
