package network

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"

	"github.com/codecrafters-io/bittorrent-starter-go/internal/bencode"
)

// Tracker GET request
//
//	info_hash: the info hash of the torrent
//	    20 bytes long, will need to be URL encoded
//	    Note: this is NOT the hexadecimal representation, which is 40 bytes long
//	peer_id: a unique identifier for your client
//	    A string of length 20 that you get to pick.
//	port: the port your client is listening on
//	    You can set this to 6881, you will not have to support this functionality during this challenge.
//	uploaded: the total amount uploaded so far
//	    Since your client hasn't uploaded anything yet, you can set this to 0.
//	downloaded: the total amount downloaded so far
//	    Since your client hasn't downloaded anything yet, you can set this to 0.
//	left: the number of bytes left to download
//	    Since you client hasn't downloaded anything yet, this'll be the total length of the file (you've extracted this value from the torrent file in previous stages)
//	compact: whether the peer list should use the compact representation
//	    For the purposes of this challenge, set this to 1.
//	    The compact representation is more commonly used in the wild, the non-compact representation is mostly supported for backward-compatibility.
func DiscoverPeers(
	trackerUrl string,
	infoHash []byte,
	port int,
	uploaded int,
	downloaded int,
	left int,
	compact int,
) (interval int, peers []string, err error) {
	req, err := http.NewRequest("GET", trackerUrl, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("can't create request: %v", err)
	}

	q := req.URL.Query()
	q.Set("info_hash", string(infoHash))
	q.Set("peer_id", string(PeerId[:]))
	q.Set("port", strconv.Itoa(port))
	q.Set("uploaded", strconv.Itoa(uploaded))
	q.Set("downloaded", strconv.Itoa(downloaded))
	q.Set("left", strconv.Itoa(left))
	q.Set("compact", strconv.Itoa(compact))
	req.URL.RawQuery = q.Encode()

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("can't make request: %v", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return 0, nil, fmt.Errorf("can't read response body: %v", err)
	}

	parsed, _, err := bencode.Unmarshall(string(body), 0)
	if err != nil {
		return 0, nil, fmt.Errorf("can't unmarshall response: %v", err)
	}
	if _, ok := parsed.(map[string]interface{}); !ok {
		return 0, nil, fmt.Errorf("response is not a dict")
	}

	interval = int(parsed.(map[string]interface{})["interval"].(int))
	peersBytes := parsed.(map[string]interface{})["peers"].(string)

	peersAddresses := []string{}
	for i := 0; i < len(peersBytes); i += 6 {
		ip := net.IP(peersBytes[i : i+4])
		port := binary.BigEndian.Uint16([]byte(peersBytes[i+4 : i+6]))
		peersAddresses = append(peersAddresses, fmt.Sprintf("%s:%d\n", ip, port))
	}
	return interval, peersAddresses, nil
}
