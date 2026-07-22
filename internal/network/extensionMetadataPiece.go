package network

import (
	"encoding/binary"
	"fmt"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/bencode"
)

const EXTENSION_METADATA_PIECE_SIZE = 16384 // 16kb

func (p Peer) ExtensionMetadataPiece(extensionId byte, msgType byte, pieceIndex int) error {
	payload, err := bencode.Marshall(
		map[string]interface{}{"msg_type": msgType, "piece": pieceIndex},
	)
	if err != nil {
		return fmt.Errorf("can't marshal payload: %w", err)
	}
	length := uint32(2 + len(payload))

	message := make([]byte, length+4)
	// put length
	binary.BigEndian.PutUint32(message[0:4], length)
	// put top-level id for extension message
	message[4] = 20
	// put sub-level id for extension 'handshake' message
	message[5] = extensionId
	// put extensions id's map
	copy(message[6:], payload)
	_, err = p.conn.Write(message)
	if err != nil {
		return fmt.Errorf("can't write extension metadata piece: %w", err)
	}
	return nil
}

func parseExtensionMetadataPiece(message []byte) (msgType byte, piece []byte, err error) {
	res, pointer, err := bencode.Unmarshall(string(message[6:]), 0)
	if err != nil {
		return 0, nil, fmt.Errorf("can't unmarshal payload: %w", err)
	}
	msgType = byte(res.(map[string]interface{})["msg_type"].(int))
	return msgType, message[6+pointer:], nil
}
