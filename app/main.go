package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/bencode"
)

// Ensures gofmt doesn't remove the "os" encoding/json import (feel free to remove this!)
var _ = json.Marshal

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	command := os.Args[1]

	if command == "decode" {
		bencodedValue := os.Args[2]

		decoded, _, err := bencode.ParseSingleValue(bencodedValue, 0)
		if err != nil {
			fmt.Println(err)
			return
		}

		jsonOutput, _ := json.Marshal(decoded)
		fmt.Println(string(jsonOutput))
	} else if command == "info" {
		filePath := os.Args[2]
		fileb, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println(err)
			return
		}
		parsed, _, err := bencode.ParseSingleValue(string(fileb), 0)
		if err != nil {
			fmt.Println(err)
			return
		}

		info, _ := parsed.(map[string]interface{})

		trackerUrl := info["announce"].(string)
		length := info["info"].(map[string]interface{})["length"].(int)
		fmt.Printf("Tracker URL: %s\n", trackerUrl)
		fmt.Printf("Length: %d\n", int(length))

	} else {
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}
