package p2p

// Peer is an interface thats represents the remote node
type Peer interface {
}

// Transport is anything that handles de comunnitacion between nodes
// can be (htpp, tcp, websockets, etc)
type Transport interface {
	ListenAndAccept() error
	startAscceptLoop()
}
