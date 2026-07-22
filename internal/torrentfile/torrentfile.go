package torrentfile

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/bencode"
)

type Info struct {
	Name        string   // suggested file name
	Length      int      // total file size in bytes
	PieceLength int      // piece size in bytes ( except possibly last one )
	Pieces      []string // pieces in sha1 hex hash format
}

type TorrentFile struct {
	Announce string // tracker url
	Info     Info
	InfoSha  []byte // 20 byte sha1 hash
}

func ParseTorrentFile(file []byte) (TorrentFile, error) {
	parsed, _, err := bencode.Unmarshall(string(file), 0)
	dict, ok := parsed.(map[string]interface{})
	if !ok {
		return TorrentFile{}, fmt.Errorf("invalid torrent file")
	}

	announce, ok := dict["announce"].(string)
	if !ok {
		return TorrentFile{}, fmt.Errorf("invalid torrent file - no announce field")
	}

	info, ok := dict["info"].(map[string]interface{})
	if !ok {
		return TorrentFile{}, fmt.Errorf("invalid torrent file - no info field")
	}

	parsedInfo, err := ParseInfoDict(info)
	if err != nil {
		return TorrentFile{}, err
	}

	infoBencode, _ := bencode.Marshall(info)
	shaBytes := sha1.Sum([]byte(infoBencode))

	return TorrentFile{
		Announce: announce,
		Info:     parsedInfo,
		InfoSha:  shaBytes[:],
	}, err
}

func ParseInfoDict(info map[string]interface{}) (Info, error) {
	piecesBytes, ok := info["pieces"].(string)
	if !ok {
		return Info{}, fmt.Errorf("invalid info dict - no pieces field")
	}

	pieceHashes := []string{}
	for i := 0; i < len(piecesBytes); i += 20 {
		shaBytes := piecesBytes[i : i+20]
		sha := hex.EncodeToString([]byte(shaBytes))
		pieceHashes = append(pieceHashes, sha)
	}

	name, ok := info["name"].(string)
	if !ok {
		return Info{}, fmt.Errorf("invalid info dict - no name field")
	}
	length, ok := info["length"].(int)
	if !ok {
		return Info{}, fmt.Errorf("invalid info dict - no length field")
	}
	pieceLength, ok := info["piece length"].(int)
	if !ok {
		return Info{}, fmt.Errorf("invalid info dict - no piece length field")
	}

	return Info{
		Name:        name,
		Length:      length,
		PieceLength: pieceLength,
		Pieces:      pieceHashes,
	}, nil
}
