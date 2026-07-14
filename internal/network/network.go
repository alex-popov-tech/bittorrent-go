package network

import (
	"fmt"
	"net"
	"time"
)

const (
	// DialTimeout limits how long we wait for a peer to accept the TCP
	// connection — trackers routinely hand out dead peers.
	DialTimeout = 5 * time.Second
	// ReadTimeout is the max silence tolerated while waiting for a single
	// message; alive peers send keep-alives every ~2 minutes.
	ReadTimeout = 30 * time.Second
)

type Tracker struct {
	url string
}

func FromTracker(url string) Tracker {
	return Tracker{url}
}

var ids []string = []string{
	"choke",
	"unchoke",
	"interested",
	"not interested",
	"have",
	"bitfield",
	"request",
	"piece",
	"cancel",
}

func getIdByName(name string) byte {
	for i, id := range ids {
		if id == name {
			return byte(i)
		}
	}
	panic(fmt.Sprintf("Unknown id: %s", name))
}

func getNameById(id int) string {
	return ids[id]
}

type Peer struct {
	address string   // <ip:port>, usually when constructed before handshake
	conn    net.Conn // usually when constructed after handshake
}

func FromPeerConn(conn net.Conn) Peer {
	return Peer{address: "", conn: conn}
}

func FromPeerAddress(address string) Peer {
	return Peer{address: address, conn: nil}
}
