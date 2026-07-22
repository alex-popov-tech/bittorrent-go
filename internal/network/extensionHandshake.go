package network

import (
	"encoding/binary"
	"fmt"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/bencode"
)

// byte:      0     1     2     3     4     5     6  ...
//
//	┌─────┬─────┬─────┬─────┬─────┬─────┬──────────────────────────┐
//	│       length (BE)     │ 20  │  0  │ d1:md11:ut_metadatai1eee │
//	└─────┴─────┴─────┴─────┴─────┴─────┴──────────────────────────┘
//	└─── = 2 + dict len ────┘└ id ┘└ ext ┘└──── bencoded dict ─────┘
//	                                 id
//
// Example dict: {"m": {"ut_metadata": 1}} → d1:md11:ut_metadatai1eee (26 bytes) → length prefix = 28.
func (p Peer) ExtensionHandshake(extensionsIdMap map[string]byte) error {
	payload, err := bencode.Marshall(map[string]interface{}{"m": extensionsIdMap})
	if err != nil {
		return fmt.Errorf("can't marshal extensions: %w", err)
	}
	length := uint32(2 + len(payload))

	message := make([]byte, length+4)
	// put length
	binary.BigEndian.PutUint32(message[0:4], length)
	// put top-level id for extension message
	message[4] = 20
	// put sub-level id for extension 'handshake' message
	message[5] = 0
	// put extensions id's map
	copy(message[6:], payload)
	_, err = p.conn.Write(message)
	if err != nil {
		return fmt.Errorf("can't write extension handshake: %w", err)
	}
	return nil
}

type M struct {
	UtMetadata int
}

type ExtensionHandshakePayload struct {
	MetadataSize int
	M            M
}

func parseExtensionHandshake(message []byte) ExtensionHandshakePayload {
	// extensionId := message[5]
	extensions, _, err := bencode.Unmarshall(string(message[6:]), 0)
	if err != nil {
		panic(fmt.Sprintf("can't unmarshall extensions: %v", err))
	}

	ms := extensions.(map[string]interface{})["metadata_size"].(int)
	m := extensions.(map[string]interface{})["m"].(map[string]interface{})
	utMetadata := m["ut_metadata"].(int)

	return ExtensionHandshakePayload{
		MetadataSize: ms,
		M: M{
			UtMetadata: utMetadata,
		},
	}
}
