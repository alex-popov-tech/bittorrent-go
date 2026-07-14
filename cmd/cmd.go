package cmd

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/bencode"
	"github.com/codecrafters-io/bittorrent-starter-go/internal/network"
	"github.com/codecrafters-io/bittorrent-starter-go/internal/torrent"
	"github.com/codecrafters-io/bittorrent-starter-go/internal/torrentfile"
)

func Dispatch(args []string) {
	command := args[0]

	switch args[0] {
	case "decode":

		res, err := decode(args[1])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		jsonOutput, _ := json.Marshal(res)
		fmt.Println(string(jsonOutput))
	case "info":
		info(args[1])
	case "peers":
		peers(args[1])
	case "handshake":
		handshake(args[1], args[2])
	case "download_piece":
		// download_piece -o /tmp/test-piece sample.torrent <piece_index>
		outputFilepath := args[2]
		torrentFilePath := args[3]
		pieceIndex, _ := strconv.Atoi(args[4])
		t, err := torrent.NewTorrent(torrentFilePath, outputFilepath)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if err = t.Start([]int{pieceIndex}); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	case "download":
		// download -o /tmp/test.txt sample.torrent
		outputFilepath := args[2]
		torrentFilePath := args[3]
		t, err := torrent.NewTorrent(torrentFilePath, outputFilepath)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if err = t.Start(nil); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	default:
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}

func decode(bencodedValue string) (interface{}, error) {
	decoded, _, err := bencode.Unmarshall(bencodedValue, 0)
	return decoded, err
}

func info(torrentFilePath string) {
	fileb, err := os.ReadFile(torrentFilePath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	tf, err := torrentfile.ParseTorrentFile(fileb)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Tracker URL: %s\n", tf.Announce)
	fmt.Printf("Length: %d\n", tf.Info.Length)
	fmt.Printf("Info Hash: %s\n", hex.EncodeToString(tf.InfoSha))

	fmt.Printf("Piece Length: %d\n", tf.Info.PieceLength)

	fmt.Println("Piece Hashes:")
	for _, it := range tf.Info.Pieces {
		fmt.Printf("%s\n", it)
	}
}

func peers(torrentFilePath string) {
	fileb, err := os.ReadFile(torrentFilePath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	tf, err := torrentfile.ParseTorrentFile(fileb)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	interval, peers, err := network.FromTracker(tf.Announce).DiscoverPeers(
		tf.InfoSha,
		6881,
		0,
		0,
		uint32(tf.Info.Length),
		1,
	)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Interval: %d\n", interval)
	fmt.Println("Peers:")
	for _, it := range peers {
		fmt.Printf("%s\n", it)
	}
}

func handshake(torrentFilePath string, peer string) {
	fileb, err := os.ReadFile(torrentFilePath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	tf, err := torrentfile.ParseTorrentFile(fileb)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	conn, peerId, err := network.FromPeerAddress(peer).Handshake(tf.InfoSha)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Printf("Peer ID: %s\n", hex.EncodeToString(peerId))
}
