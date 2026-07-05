package network

import (
	"fmt"
	"io"
	"net"
)

// The handshake is a message consisting of the following parts as described in the peer protocol:
//
// peerAddress - string in format <ip>:<port>
// infoHash - the info hash of the torrent ( 20-bytes version, not hex 40-bytes one )
func PeerHandshake(peerAddress string, infoHash []byte) (net.Conn, []byte, error) {
	conn, err := net.Dial("tcp", peerAddress)
	if err != nil {
		return nil, nil, fmt.Errorf("can't connect to peer %s: %w", peerAddress, err)
	}

	handshakeMessage := make([]byte, 68)
	//	length of the protocol string (BitTorrent protocol) which is 19 (1 byte)
	handshakeMessage[0] = 19
	//	the string BitTorrent protocol (19 bytes)
	copy(handshakeMessage[1:20], []byte("BitTorrent protocol"))
	//	eight reserved bytes, which are all set to zero (8 bytes)
	//	NOP
	//	sha1 infohash (20 bytes) (NOT the hexadecimal representation, which is 40 bytes long)
	copy(handshakeMessage[28:48], infoHash)
	//	peer id (20 bytes) (generate 20 random byte values)
	copy(handshakeMessage[48:68], PeerId[:])

	_, err = conn.Write(handshakeMessage)
	if err != nil {
		return nil, nil, fmt.Errorf("can't write handshake message: %w", err)
	}

	// After we send a handshake to our peer, we should receive a handshake back in the same format.
	_, err = io.ReadFull(conn, handshakeMessage)
	if err != nil {
		return nil, nil, fmt.Errorf("can't read return handshake message: %w", err)
	}

	return conn, handshakeMessage[48:68], nil
}
