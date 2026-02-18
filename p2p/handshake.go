package p2p

// Handshake func is ....?
type HandShakeFunc func(any) error

func NOPHandShakeFunc(any) error {
	return nil
}
