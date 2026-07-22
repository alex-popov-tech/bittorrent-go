package cmd

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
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
		downloadPiece(args[1:])
	case "download":
		download(args[1:])
	case "magnet_parse":
		magnetParse(args[1:])
	case "magnet_handshake":
		magnetHandshake(args[1:])
	case "magnet_info":
		magnetInfo(args[1:])
	case "magnet_download_piece":
		magnetDownloadPiece(args[1:])
	case "magnet_download":
		magnetDownload(args[1:])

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

	conn, peerId, err := network.FromPeerAddress(peer).
		Handshake(tf.InfoSha, false)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Printf("Peer ID: %s\n", hex.EncodeToString(peerId))
}

func downloadPiece(args []string) {
	// download_piece -o /tmp/test-piece sample.torrent <piece_index>
	outputFilepath := args[1]
	torrentFilePath := args[2]
	pieceIndex, _ := strconv.Atoi(args[3])
	t, err := torrent.NewTorrentFromFile(torrentFilePath, outputFilepath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err = t.Start([]int{pieceIndex}); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func download(args []string) {
	// download -o /tmp/test.txt sample.torrent
	outputFilepath := args[1]
	torrentFilePath := args[2]
	t, err := torrent.NewTorrentFromFile(torrentFilePath, outputFilepath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err = t.Start(nil); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func magnetDownloadPiece(args []string) {
	// magnet_download_piece -o /tmp/test-piece-0 <magnet_link> <piece_index>
	outputFilepath := args[1]
	magnetLink := args[2]
	pieceIndex, _ := strconv.Atoi(args[3])
	t, err := torrent.NewTorrentFromMagnet(magnetLink, outputFilepath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err = t.Start([]int{pieceIndex}); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func magnetDownload(args []string) {
	// magnet_download -o /tmp/sample <magnet_link>
	outputFilepath := args[1]
	magnetLink := args[2]
	t, err := torrent.NewTorrentFromMagnet(magnetLink, outputFilepath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err = t.Start(nil); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func magnetParse(args []string) {
	// 		magnet:?xt=urn:btih:ad42ce8109f54c99613ce38f9b4d87e70f24a165&dn=magnet1.gif&tr=http%3A%2F%2Fbittorrent-test-tracker.codecrafters.io%2Fannounce
	//     xt: urn:btih: followed by the 40-char hex-encoded info hash (example: urn:btih:ad42ce8109f54c99613ce38f9b4d87e70f24a165)
	//     dn: The name of the file to be downloaded (example: magnet1.gif)
	//     tr: The tracker URL (example: http://bittorrent-test-tracker.codecrafters.io/announce)
	url, _ := url.Parse(args[0])
	fmt.Println("Info Hash:", url.Query().Get("xt")[9:])
	fmt.Println("Tracker URL:", url.Query().Get("tr"))
}

func magnetHandshake(args []string) {
	// $ ./your_program.sh magnet_handshake <magnet-link>
	// Peer ID: 0102030405060708090a0b0c0d0e0f1011121314
	//
	// Your program will need to:
	//
	//     Parse the magnet link to get the tracker URL
	//     Perform the tracker GET request to get a list of peers
	//     Establish a TCP connection with a peer, and perform a handshake
	//         In this handshake, your program will need to set the correct reserved bit to indicate support for extensions
	//     Print the peer ID received during the handshake
	url, _ := url.Parse(args[0])
	fmt.Println("Info Hash:", url.Query().Get("xt")[9:])
	fmt.Println("Tracker URL:", url.Query().Get("tr"))

	trackerUrl := url.Query().Get("tr")
	infoHash := url.Query().Get("xt")[9:]
	infoHashBytes, err := hex.DecodeString(infoHash)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	_, peers, err := network.FromTracker(trackerUrl).DiscoverPeers(infoHashBytes, 6881, 0, 0, 1, 1)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	conn, peerId, err := network.FromPeerAddress(peers[0]).
		Handshake(infoHashBytes, true)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	peer := network.FromPeerConn(conn)
	defer conn.Close()

	err = peer.ExtensionHandshake(map[string]byte{"ut_metadata": 1})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	utMetadata := 0
	for {
		event, _, payload, err := peer.Read()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if event == "extension-handshake" {
			p := payload.(network.ExtensionHandshakePayload)
			utMetadata = p.M.UtMetadata
			break
		}
	}

	fmt.Printf("Peer ID: %s\n", hex.EncodeToString(peerId))
	fmt.Printf("Peer Metadata Extension ID: %d\n", utMetadata)
}

func magnetInfo(args []string) {
	// $ ./your_program.sh magnet_info <magnet-link>
	// Tracker URL: http://bittorrent-test-tracker.codecrafters.io/announce
	// Length: 92063
	// Info Hash: d69f91e6b2ae4c542468d1073a71d4ea13879a7f
	// Piece Length: 32768
	// Piece Hashes:
	// 6e2275e604a0766656736e81ff10b55204ad8d35
	// e876f67a2a8886e8f36b136726c30fa29703022d
	// f00d937a0213df1982bc8d097227ad9e909acc17
	url, _ := url.Parse(args[0])

	trackerUrl := url.Query().Get("tr")
	infoHash := url.Query().Get("xt")[9:]
	infoHashBytes, err := hex.DecodeString(infoHash)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	_, peers, err := network.FromTracker(trackerUrl).DiscoverPeers(infoHashBytes, 6881, 0, 0, 1, 1)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	conn, _, err := network.FromPeerAddress(peers[0]).
		Handshake(infoHashBytes, true)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	peer := network.FromPeerConn(conn)
	defer conn.Close()

	err = peer.ExtensionHandshake(map[string]byte{"ut_metadata": 1})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	utMetadata := 0
	metadataSize := 0
	for {
		event, _, payload, err := peer.Read()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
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
		err := peer.ExtensionMetadataPiece(byte(utMetadata), 0, i)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		for {
			event, _, payload, err := peer.Read()
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			if event == "extension-metadata-piece" {
				// dict + raw bytes ( if msg_type == 1 ))
				p := payload.([]byte)
				parsed, pointer, err := bencode.Unmarshall(string(p), 0)
				if err != nil {
					fmt.Println(err)
					os.Exit(1)
				}
				dict, ok := parsed.(map[string]interface{})
				if !ok {
					fmt.Printf("Expected dict, got %T\n", parsed)
					continue
				}
				msgType, ok := dict["msg_type"].(int)
				if !ok {
					fmt.Printf("Expected msg_type to be int, got %T\n", dict["msg_type"])
					continue
				}
				if msgType == 2 {
					fmt.Printf("Peer does not have metadata piece %d\n", i)
					os.Exit(1)
				}
				if msgType == 1 {
					copy(acc[i*network.EXTENSION_METADATA_PIECE_SIZE:], p[pointer:])
					break
				}
			}
		}
	}

	expectedInfoHexHash := url.Query().Get("xt")[9:]

	actualSum := sha1.Sum(acc)
	actualInfoHexHash := hex.EncodeToString(actualSum[:])
	if expectedInfoHexHash != actualInfoHexHash {
		fmt.Printf("Expected info hash %s, got %s\n", expectedInfoHexHash, actualInfoHexHash)
		os.Exit(1)
	}

	info, _, err := bencode.Unmarshall(string(acc), 0)
	if err != nil {
		fmt.Printf("Error unmarshalling info: %s\n", err)
		os.Exit(1)
	}

	fmt.Println("info", info)
	// info map[length:79752 name:magnet2.gif piece length:262144 pieces: ׊U�؟�G{ĝ�����@��]

	fmt.Println("Tracker URL:", url.Query().Get("tr"))
	fmt.Println("Length:", info.(map[string]interface{})["length"].(int))
	fmt.Println("Info Hash:", url.Query().Get("xt")[9:])
	fmt.Println("Piece Length:", info.(map[string]interface{})["piece length"].(int))
	fmt.Println("Piece Hashes:")
	hashes := info.(map[string]interface{})["pieces"].(string)
	for i := 0; i < len(hashes); i += 20 {
		shaBytes := hashes[i : i+20]
		sha := hex.EncodeToString([]byte(shaBytes))
		fmt.Println(sha)
	}
	// info map[length:79752 name:magnet2.gif piece length:262144 pieces: ׊U�؟�G{ĝ�����@��]
	// Tracker URL: http://bittorrent-test-tracker.codecrafters.io/announce
	// Length: 92063
	// Info Hash: d69f91e6b2ae4c542468d1073a71d4ea13879a7f
	// Piece Length: 32768
	// Piece Hashes:
	// 6e2275e604a0766656736e81ff10b55204ad8d35
	// e876f67a2a8886e8f36b136726c30fa29703022d
	// f00d937a0213df1982bc8d097227ad9e909acc17
}
