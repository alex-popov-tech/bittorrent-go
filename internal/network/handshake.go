package network

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"time"
)

// The handshake is a message consisting of the following parts as described in the peer protocol:
//
// peerAddress - string in format <ip>:<port>
// infoHash - the info hash of the torrent ( 20-bytes version, not hex 40-bytes one )
// returns connection, peerId, error
func (p Peer) Handshake(infoHash []byte, extensionSupported bool) (net.Conn, []byte, error) {
	conn, err := net.DialTimeout("tcp", p.address, DialTimeout)
	if err != nil {
		return nil, nil, fmt.Errorf("can't connect to peer %s: %w", p.address, err)
	}

	handshakeMessage := make([]byte, 68)
	//	length of the protocol string (BitTorrent protocol) which is 19 (1 byte)
	handshakeMessage[0] = 19
	//	the string BitTorrent protocol (19 bytes)
	copy(handshakeMessage[1:20], []byte("BitTorrent protocol"))
	//	eight reserved bytes, which are all set to zero (8 bytes)
	//	or 20th bit flagged
	if extensionSupported {
		copy(handshakeMessage[20:28], []byte{0, 0, 0, 0, 0, 0b00010000, 0, 0})
	}
	//	sha1 infohash (20 bytes) (NOT the hexadecimal representation, which is 40 bytes long)
	copy(handshakeMessage[28:48], infoHash)
	//	peer id (20 bytes) (generate 20 random byte values)
	copy(handshakeMessage[48:68], PeerId[:])

	// the whole write+read exchange shares one deadline; cleared on success
	// so it doesn't linger into regular message reads
	conn.SetDeadline(time.Now().Add(ReadTimeout))

	_, err = conn.Write(handshakeMessage)
	if err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("can't write handshake message: %w", err)
	}

	// After we send a handshake to our peer, we should receive a handshake back in the same format.
	_, err = io.ReadFull(conn, handshakeMessage)
	if err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("can't read return handshake message: %w", err)
	}

	if handshakeMessage[0] != 19 {
		conn.Close()
		return nil, nil, fmt.Errorf("invalid handshake length")
	}

	if string(handshakeMessage[1:20]) != "BitTorrent protocol" {
		conn.Close()
		return nil, nil, fmt.Errorf("invalid handshake protocol")
	}

	if !bytes.Equal(handshakeMessage[28:48], infoHash) {
		conn.Close()
		return nil, nil, fmt.Errorf("info hash mismatch")
	}

	conn.SetDeadline(time.Time{})

	return conn, handshakeMessage[48:68], nil
}
