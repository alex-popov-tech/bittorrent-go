package cmd

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/bencode"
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
	parsed, _, err := bencode.Unmarshall(string(fileb), 0)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	data, _ := parsed.(map[string]interface{})

	trackerUrl := data["announce"].(string)
	length := data["info"].(map[string]interface{})["length"].(int)
	fmt.Printf("Tracker URL: %s\n", trackerUrl)
	fmt.Printf("Length: %d\n", int(length))

	infoBencode, err := bencode.Marshall(data["info"])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	shaBytes := sha1.Sum([]byte(infoBencode))
	hexSha := hex.EncodeToString(shaBytes[:])
	fmt.Printf("Info Hash: %s\n", hexSha)

	pieceLength := data["info"].(map[string]interface{})["piece length"].(int)
	fmt.Printf("Piece Length: %d\n", pieceLength)

	pieceHashes := data["info"].(map[string]interface{})["pieces"].(string)
	fmt.Println("Piece Hashes:")
	for i := 0; i < len(pieceHashes); i += 20 {
		shaBytes := pieceHashes[i : i+20]
		fmt.Printf("%s\n", hex.EncodeToString([]byte(shaBytes)))
	}
}
