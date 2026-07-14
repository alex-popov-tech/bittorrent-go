package network

func (p Peer) KeepAlive() error {
	_, err := p.conn.Write([]byte{0, 0, 0, 0, 0})
	return err
}
