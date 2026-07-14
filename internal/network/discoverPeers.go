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

// Tracker GET request to list peers ( its also adding you as a peer )
//
//	info_hash: the info hash of the torrent ( 20 bytes )
//	peer_id: a unique identifier for your client ( 20 bytes )
//	port: the port your client is listening on
//	uploaded: the total amount uploaded so far
//	downloaded: the total amount downloaded so far
//	left: the number of bytes left to download
//	compact: whether the peer list should use the compact representation
//	    The compact representation is more commonly used in the wild, the non-compact representation is mostly supported for backward-compatibility.
func (t Tracker) DiscoverPeers(
	infoHash []byte,
	port int,
	uploaded uint32,
	downloaded uint32,
	left uint32,
	compact int,
) (interval int, peers []string, err error) {
	req, err := http.NewRequest("GET", t.url, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("can't create request: %v", err)
	}

	q := req.URL.Query()
	q.Set("info_hash", string(infoHash))
	q.Set("peer_id", string(PeerId[:]))
	q.Set("port", strconv.Itoa(port))
	q.Set("uploaded", strconv.Itoa(int(uploaded)))
	q.Set("downloaded", strconv.Itoa(int(downloaded)))
	q.Set("left", strconv.Itoa(int(left)))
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
		peersAddresses = append(peersAddresses, fmt.Sprintf("%s:%d", ip, port))
	}
	return interval, peersAddresses, nil
}
