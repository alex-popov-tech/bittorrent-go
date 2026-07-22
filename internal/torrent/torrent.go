package torrent

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/network"
	"github.com/codecrafters-io/bittorrent-starter-go/internal/torrentfile"
)

type Torrent struct {
	trackerUrl string

	info     torrentfile.Info
	infoHash []byte

	outputFilepath string

	uploaded   atomic.Uint32
	downloaded atomic.Uint32

	peers []*Peer
}

func NewTorrent(
	trackerUrl string,
	info torrentfile.Info,
	infoHash []byte,
	outputFilepath string,
) (*Torrent, error) {
	t := &Torrent{
		trackerUrl:     trackerUrl,
		info:           info,
		infoHash:       infoHash,
		outputFilepath: outputFilepath,
		// TODO: maybe read file and see how much downloaded?
		uploaded:   atomic.Uint32{},
		downloaded: atomic.Uint32{},
	}

	return t, nil
}

func NewTorrentFromFile(torrentFilePath string, outputFilepath string) (*Torrent, error) {
	fileb, err := os.ReadFile(torrentFilePath)
	if err != nil {
		return nil, fmt.Errorf("can't read torrent file: %w", err)
	}
	tf, err := torrentfile.ParseTorrentFile(fileb)
	if err != nil {
		return nil, fmt.Errorf("can't parse torrent file: %w", err)
	}

	t := &Torrent{
		trackerUrl:     tf.Announce,
		info:           tf.Info,
		infoHash:       tf.InfoSha,
		outputFilepath: outputFilepath,
		// TODO: maybe read file and see how much downloaded?
		uploaded:   atomic.Uint32{},
		downloaded: atomic.Uint32{},
	}

	return t, nil
}

// Start downloads the given pieces into the output file.
// nil means "download everything".
func (t *Torrent) Start(piecesToDownload []int) error {
	// TODO: add current state checking, if download is not from scratch
	// for now just pretend we don't have anything
	totalPiecesCount := len(t.info.Pieces)
	if piecesToDownload == nil {
		piecesToDownload = make([]int, totalPiecesCount)
		for i := range piecesToDownload {
			piecesToDownload[i] = i
		}
	}
	work := make(chan *PieceDownloadInfo, totalPiecesCount)
	defer close(work)
	results := make(chan PieceInfo, totalPiecesCount)

	// start peers refreshing
	// open connections to all peers
	// start them listening for work
	stopPeersRefreshing, err := t.startPeersRefreshing(work, results)
	if err != nil {
		return err
	}
	defer stopPeersRefreshing()

	for _, i := range piecesToDownload {
		sha, _ := hex.DecodeString(t.info.Pieces[i])
		// last piece might be short
		length := t.info.PieceLength
		if i == totalPiecesCount-1 {
			if l := t.info.Length % t.info.PieceLength; l != 0 {
				length = l
			}
		}
		work <- &PieceDownloadInfo{index: uint32(i), length: uint32(length), sha: sha}
	}
	downloadedThisSession := 0

	for it := range results {
		offset := int64(it.index) * int64(t.info.PieceLength)
		// temporary for codecrafters: a single requested piece is written
		// standalone, so it goes at the start of the output file
		if len(piecesToDownload) == 1 {
			offset = 0
		}
		err := t.savePiece(offset, it.data)
		if err != nil {
			return err
		}
		downloadedThisSession++
		t.downloaded.Add(1)
		if downloadedThisSession == len(piecesToDownload) {
			break
		}
	}

	return nil
}

func (t *Torrent) startPeersRefreshing(
	piecesRequired chan *PieceDownloadInfo,
	results chan PieceInfo,
) (stop func(), err error) {
	interval, err := t.refreshPeers(piecesRequired, results)
	if err != nil {
		return nil, err
	}

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	done := make(chan struct{})

	go func() {
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				_, err := t.refreshPeers(piecesRequired, results)
				if err != nil {
					fmt.Fprintf(os.Stderr, "can't refresh peers: %v\n", err)
				}
			}
		}
	}()

	return func() {
		ticker.Stop()
		close(done)
	}, nil
}

func (t *Torrent) refreshPeers(
	piecesRequired chan *PieceDownloadInfo,
	results chan PieceInfo,
) (interval int, err error) {
	uploaded := t.uploaded.Load()
	downloaded := t.downloaded.Load()
	left := uint32(t.info.Length - int(t.downloaded.Load())*t.info.PieceLength)
	infoHash := t.infoHash
	piecesLength := len(t.info.Pieces)

	interval, peersAddresses, err := network.FromTracker(t.trackerUrl).DiscoverPeers(
		infoHash, 6881, uploaded, downloaded, left, 1,
	)
	if err != nil {
		return 0, fmt.Errorf("can't discover peers: %w", err)
	}

	// close peers that tracker doesn't have
	peers := []*Peer{}
	for _, peer := range t.peers {
		if !slices.Contains(peersAddresses, peer.address) {
			peer.Close()
		} else {
			peers = append(peers, peer)
		}
	}
	t.peers = peers

	// open peers we don't have
	for _, peerAddress := range peersAddresses {
		if slices.ContainsFunc(t.peers, func(peer *Peer) bool {
			return peer.address == peerAddress
		}) {
			continue
		}
		peer := NewPeer(peerAddress, piecesLength, infoHash)
		t.peers = append(t.peers, peer)
		peer.Start(piecesRequired, results)
	}

	return interval, nil
}

func (t *Torrent) savePiece(offset int64, piece []byte) error {
	err := os.MkdirAll(filepath.Dir(t.outputFilepath), 0o755)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(t.outputFilepath, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteAt(piece, offset)
	return err
}
