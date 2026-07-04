package network

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

var PeerId = [20]byte{}

func init() {
	num, _ := rand.Int(rand.Reader, big.NewInt(9999))
	copy(PeerId[:], fmt.Sprintf("-GO%d-", num))
	_, _ = rand.Read(PeerId[8:])
}
