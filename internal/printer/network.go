package printer

import (
	"net"
	"time"
)

// NetworkPrinter handles TCP connections to thermal printers.
type NetworkPrinter struct {
	conn net.Conn
}

// NewNetworkPrinter creates a new TCP-based printer connection.
func NewNetworkPrinter(address string) (*NetworkPrinter, error) {
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		return nil, err
	}
	return &NetworkPrinter{conn: conn}, nil
}

func (n *NetworkPrinter) Write(p []byte) (int, error) {
	return n.conn.Write(p)
}

func (n *NetworkPrinter) Close() error {
	if n.conn != nil {
		return n.conn.Close()
	}
	return nil
}
