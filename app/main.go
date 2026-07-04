package main

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/bittorrent-starter-go/cmd"
)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")
	cmd.Dispatch(os.Args[1:])
}
