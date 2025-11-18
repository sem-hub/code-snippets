package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"

	quic "github.com/quic-go/quic-go"
)

func main() {
	addr := "localhost:4242"
	tlsConf := &tls.Config{
		InsecureSkipVerify: true,
		NextProtos:         []string{"quic-example"},
	}

	session, err := quic.DialAddr(context.Background(), addr, tlsConf, nil)
	if err != nil {
		log.Fatal(err)
	}

	stream, err := session.OpenStreamSync(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	_, err = stream.Write([]byte("Hello from client"))
	if err != nil {
		log.Fatal(err)
	}

	buf := make([]byte, 1024)
	n, err := stream.Read(buf)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Response from server: %s\n", string(buf[:n]))
	stream.Close()
}
