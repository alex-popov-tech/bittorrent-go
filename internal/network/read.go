package network

import (
	"encoding/binary"
	"fmt"
	"io"
	"time"
)

// payload options
// 'have' - uint32 piece index
// 'request' - struct {uint32 piece index, uint32 block offset, uint32 block length }
func (p Peer) Read() (event string, extensionId byte, payload interface{}, err error) {
	// covers the whole message (prefix + body); refreshed on every call
	p.conn.SetReadDeadline(time.Now().Add(ReadTimeout))

	l := make([]byte, 4)
	_, err = io.ReadFull(p.conn, l)
	if err != nil {
		return "", 0, nil, fmt.Errorf(
			"can't read length from peer %s: %v",
			p.conn.RemoteAddr().String(),
			err,
		)
	}
	length := binary.BigEndian.Uint32(l)

	if length == 0 {
		return "keepalive", 0, nil, nil
	}

	message := make([]byte, 4+length)
	copy(message[0:4], l)
	_, err = io.ReadFull(p.conn, message[4:])
	if err != nil {
		return "", 0, nil, fmt.Errorf(
			"can't read payload from peer %s: %v",
			p.conn.RemoteAddr().String(),
			err,
		)
	}

	id := message[4]
	// choke, unchoke, interested, not interested
	if id < 4 {
		return getNameById(int(id)), 0, nil, nil
	}

	switch id {
	case 4:
		index := binary.BigEndian.Uint32(message[5:9])
		return "have", 0, index, nil
	case 5:
		return "bitfield", 0, parseBitfieldMessage(message), nil
	case 6:
		return "request", 0, parseRequestMessage(message), nil
	case 7:
		return "piece", 0, parsePieceMessage(message), nil
	case 20:
		return parseExtensionMessage(message)
	default:
		return "", 0, nil, fmt.Errorf("unknown message id: %d", id)
	}
}
