package torrent

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/network"
)

type Peer struct {
	address string   // address in format <ip:port>
	conn    net.Conn // tcp connection

	choke      bool
	interested bool

	piecesAvailable []bool
	id              []byte

	totalPiecesCount int
	infoHash         []byte

	closeSignal chan struct{}
}

type PieceDownloadInfo struct {
	index, length uint32
	sha           []byte // 20 bytes sha1 of piece
}

type PieceInfo struct {
	index uint32
	data  []byte
}

func NewPeer(address string, totalPiecesCount int, infoHash []byte) *Peer {
	return &Peer{
		address:         address,
		choke:           true,
		interested:      false,
		piecesAvailable: nil,
		id:              nil,

		totalPiecesCount: totalPiecesCount,
		infoHash:         infoHash,

		closeSignal: make(chan struct{}),
	}
}

func (p *Peer) Start(piecesRequired chan *PieceDownloadInfo, results chan PieceInfo) {
	go func() {
		hadIssuesBefore := false
		for {
			select {
			case <-p.closeSignal:
				if p.conn != nil {
					_ = p.conn.Close()
				}
				return
			case it := <-piecesRequired:
				// work channel closed
				if it == nil {
					if p.conn != nil {
						_ = p.conn.Close()
					}
					return
				} else {
					data, have, err := p.DownloadPiece(it.index, it.length, it.sha)
					if err != nil {
						piecesRequired <- it
						if hadIssuesBefore {
							fmt.Fprintf(
								os.Stderr,
								"peer %s can't download piece: %v for the second time, closing connection...\n",
								p.address,
								err,
							)
							if p.conn != nil {
								_ = p.conn.Close()
							}
							return
						}
						time.Sleep(1 * time.Second)
						hadIssuesBefore = true
						continue
					}
					if !have {
						piecesRequired <- it
						time.Sleep(1 * time.Second)
						continue
					}
					hadIssuesBefore = false
					results <- PieceInfo{data: data, index: it.index}
				}
			}
		}
	}()
}

func (p *Peer) DownloadPiece(
	pieceIndex, pieceLength uint32,
	pieceSha []byte,
) (piece []byte, have bool, err error) {
	if p.conn == nil {
		conn, peerId, err := network.FromPeerAddress(p.address).
			Handshake(p.infoHash, false)
		if err != nil {
			return nil, false, fmt.Errorf("can't connect to peer %s: %w", p.address, err)
		}
		p.conn = conn
		p.id = peerId
	}
	peerNetwork := network.FromPeerConn(p.conn)

	// if no pieces - wait for bitfield
	if p.piecesAvailable == nil {
		for {
			event, _, payload, err := peerNetwork.Read()
			if err != nil {
				return nil, false, fmt.Errorf("can't read from peer %s: %w", p.address, err)
			}

			if event == "bitfield" {
				p.piecesAvailable = payload.([]bool)[:p.totalPiecesCount]
				break
			}
		}
	}

	// if peer doesn't have piece - exit
	if !p.piecesAvailable[pieceIndex] {
		return nil, false, nil
	}

	if p.choke {
		// if 'choked' send 'interested' and wait for 'unchoke'
		if err := peerNetwork.Interested(); err != nil {
			return nil, false, fmt.Errorf("can't send interested to peer %s: %w", p.address, err)
		}
		for {
			event, _, _, err := peerNetwork.Read()
			if err != nil {
				return nil, false, fmt.Errorf("can't read from peer %s: %w", p.address, err)
			}
			if event == "unchoke" {
				p.choke = false
				break
			}
		}
	}

	blockOffset := uint32(0)
	blockLength := uint32(16384)
	received := uint32(0)
	piece = make([]byte, pieceLength)
	for {
		if err := peerNetwork.
			Request(
				pieceIndex,
				blockOffset,
				min(blockLength, pieceLength-received),
			); err != nil {
			return nil, false, fmt.Errorf(
				"can't request piece %d from peer %s: %w",
				pieceIndex,
				p.address,
				err,
			)
		}

		for {
			event, _, payload, err := peerNetwork.Read()
			if err != nil {
				return nil, false, fmt.Errorf("can't read from peer %s: %w", p.address, err)
			}

			switch event {
			case "piece":
				piecePayload := payload.(network.PiecePayload)
				copy(piece[piecePayload.Begin:], piecePayload.Block)
				received += uint32(len(piecePayload.Block))
				blockOffset += uint32(len(piecePayload.Block))
			case "choke":
				p.choke = true
				if err := p.waitForUnchoke(); err != nil {
					return nil, false, fmt.Errorf(
						"peer %s died while choking us: %w",
						p.address,
						err,
					)
				}
			}

			// if 'piece' - we got what we wanted
			// if 'choke' - prev 'request' was voided and needs repeating
			if event == "piece" || event == "choke" {
				break
			}
		}

		if received == pieceLength {
			break
		}
	}

	sha := sha1.Sum(piece)
	if !bytes.Equal(sha[:], pieceSha) {
		return nil, false, fmt.Errorf("piece %d is corrupted", pieceIndex)
	}

	return piece, true, nil
}

func (p *Peer) Close() {
	close(p.closeSignal)
}

func (p *Peer) waitForUnchoke() error {
	for {
		event, _, _, err := network.FromPeerConn(p.conn).Read()
		if err != nil {
			return err
		}
		if event == "unchoke" {
			p.choke = false
			return nil
		}
	}
}
