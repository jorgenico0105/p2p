package p2p

import (
	"fmt"
	"net"
	"sync"
)

// TCPPeer represents the remote node over a TCP established connection
type TCPPeer struct {
	// conn is the underline connection of the peer
	conn net.Conn

	// if we dial and retrive a conn -> outbound == true
	// if we accept and retrive a conn -> outbound == false
	outbound bool
}

type TCPTransport struct {
	listenAddres string
	listener     net.Listener
	shakeHands   HandShakeFunc

	mu   sync.RWMutex
	peer map[net.Addr]Peer
}

func NewTCPPeer(conn net.Conn, outbound bool) *TCPPeer {
	return &TCPPeer{
		conn:     conn,
		outbound: outbound,
	}
}

func NewTCPTransport(listenAddr string) *TCPTransport {
	return &TCPTransport{
		shakeHands:   NOPHandShakeFunc,
		listenAddres: listenAddr,
	}
}

func (t *TCPTransport) ListenAndAccept() error {

	var err error
	t.listener, err = net.Listen("tcp", t.listenAddres)
	if err != nil {
		return err
	}
	go t.startAscceptLoop()
	fmt.Printf("Start tcp at addr at: %s\n", t.listenAddres)
	return nil
}

func (t *TCPTransport) startAscceptLoop() {
	for {
		conn, err := t.listener.Accept()
		if err != nil {
			fmt.Printf("TCP accept err : %s\n", err)
		}
		go t.handleConn(conn)
	}
}

func (t *TCPTransport) handleConn(conn net.Conn) {

	peer := NewTCPPeer(conn, true)
	if err := t.shakeHands(conn); err != nil {
		conn.Close()
	}

	fmt.Printf("new incoming conn%+v\n", peer.conn)

}
