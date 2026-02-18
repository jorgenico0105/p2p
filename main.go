package main

import (
	"file/p2p"
	"fmt"
	"log"
)

func main() {

	port := ":3000"
	tr := p2p.NewTCPTransport(port)
	if err := tr.ListenAndAccept(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("hola desde golangg jeje")
	select {}
}
