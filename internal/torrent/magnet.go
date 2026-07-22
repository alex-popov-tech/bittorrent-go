package torrent

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/url"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/bencode"
	"github.com/codecrafters-io/bittorrent-starter-go/internal/network"
	"github.com/codecrafters-io/bittorrent-starter-go/internal/torrentfile"
)

func NewTorrentFromMagnet(magnetLink string, outputFilepath string) (*Torrent, error) {
	u, err := url.Parse(magnetLink)
	if err != nil {
		return nil, fmt.Errorf("can't parse magnet link: %w", err)
	}
	trackerUrl := u.Query().Get("tr")
	xt := u.Query().Get("xt")
	if len(xt) != len("urn:btih:")+40 {
		return nil, fmt.Errorf("invalid xt param: %q", xt)
	}
	infoHash, err := hex.DecodeString(xt[len("urn:btih:"):])
	if err != nil {
		return nil, fmt.Errorf("can't decode info hash: %w", err)
	}

	info, err := fetchMetadata(trackerUrl, infoHash)
	if err != nil {
		return nil, fmt.Errorf("can't fetch metadata: %w", err)
	}

	return NewTorrent(trackerUrl, info, infoHash, outputFilepath)
}

// fetchMetadata downloads the info dict from a peer via ut_metadata (BEP 9)
// and verifies it against the magnet link's info hash.
func fetchMetadata(trackerUrl string, infoHash []byte) (torrentfile.Info, error) {
	_, peers, err := network.FromTracker(trackerUrl).DiscoverPeers(infoHash, 6881, 0, 0, 1, 1)
	if err != nil {
		return torrentfile.Info{}, fmt.Errorf("can't discover peers: %w", err)
	}
	if len(peers) == 0 {
		return torrentfile.Info{}, fmt.Errorf("tracker returned no peers")
	}

	conn, _, err := network.FromPeerAddress(peers[0]).Handshake(infoHash, true)
	if err != nil {
		return torrentfile.Info{}, fmt.Errorf("can't handshake with peer %s: %w", peers[0], err)
	}
	defer conn.Close()
	peer := network.FromPeerConn(conn)

	if err := peer.ExtensionHandshake(map[string]byte{"ut_metadata": 1}); err != nil {
		return torrentfile.Info{}, err
	}

	utMetadata := 0
	metadataSize := 0
	for {
		event, _, payload, err := peer.Read()
		if err != nil {
			return torrentfile.Info{}, err
		}
		if event == "extension-handshake" {
			p := payload.(network.ExtensionHandshakePayload)
			utMetadata = p.M.UtMetadata
			metadataSize = p.MetadataSize
			break
		}
	}

	acc := make([]byte, metadataSize)
	pieces := (metadataSize + network.EXTENSION_METADATA_PIECE_SIZE - 1) / network.EXTENSION_METADATA_PIECE_SIZE
	for i := range pieces {
		if err := peer.ExtensionMetadataPiece(byte(utMetadata), 0, i); err != nil {
			return torrentfile.Info{}, err
		}
		for {
			event, _, payload, err := peer.Read()
			if err != nil {
				return torrentfile.Info{}, err
			}
			if event != "extension-metadata-piece" {
				continue
			}
			p := payload.([]byte)
			parsed, pointer, err := bencode.Unmarshall(string(p), 0)
			if err != nil {
				return torrentfile.Info{}, fmt.Errorf("can't unmarshal metadata message: %w", err)
			}
			dict, ok := parsed.(map[string]interface{})
			if !ok {
				continue
			}
			msgType, ok := dict["msg_type"].(int)
			if !ok {
				continue
			}
			if msgType == 2 {
				return torrentfile.Info{}, fmt.Errorf("peer rejected metadata piece %d", i)
			}
			if msgType == 1 {
				copy(acc[i*network.EXTENSION_METADATA_PIECE_SIZE:], p[pointer:])
				break
			}
		}
	}

	sum := sha1.Sum(acc)
	if !bytes.Equal(sum[:], infoHash) {
		return torrentfile.Info{}, fmt.Errorf(
			"metadata hash mismatch: expected %x, got %x", infoHash, sum,
		)
	}

	parsed, _, err := bencode.Unmarshall(string(acc), 0)
	if err != nil {
		return torrentfile.Info{}, fmt.Errorf("can't unmarshal info dict: %w", err)
	}
	dict, ok := parsed.(map[string]interface{})
	if !ok {
		return torrentfile.Info{}, fmt.Errorf("expected info dict, got %T", parsed)
	}
	return torrentfile.ParseInfoDict(dict)
}
