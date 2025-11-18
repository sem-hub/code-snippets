package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"time"

	quic "github.com/quic-go/quic-go"
)

func main() {
	addr := "localhost:4242"

	cert, err := tls.LoadX509KeyPair("server.crt", "server.key")
	if err != nil {
		log.Fatal(err)
	}
	tlsConf := &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"quic-example"},
	}

	listener, err := quic.ListenAddr(addr, tlsConf, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Listening on", addr)

	for {
		session, err := listener.Accept(context.Background())
		if err != nil {
			log.Println("Accept error:", err)
			continue
		}
		go func(session *quic.Conn) {
			stream, err := session.AcceptStream(context.Background())
			if err != nil {
				log.Println(err)
				return
			}
			buf := make([]byte, 1024)
			n, err := stream.Read(buf)
			if err != nil {
				log.Println(err)
				return
			}
			fmt.Printf("Received: %s\n", string(buf[:n]))

			_, err = stream.Write([]byte("Hello from server"))
			if err != nil {
				log.Println(err)
			}
			time.Sleep(1 * time.Second)
			stream.Close()
		}(session)
	}
}
