package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"

	"golang.org/x/net/quic"
)

func main() {
	addr := "localhost:4242"
	cert, err := tls.LoadX509KeyPair("server.crt", "server.key")
	if err != nil {
		panic("no certificate file found")
	}
	cfg := &quic.Config{
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS13,
			Certificates: []tls.Certificate{cert},
			NextProtos:   []string{"quic-example"},
		},
		MaxBidiRemoteStreams: 10,
	}

	fmt.Println("Server listen on " + addr)
	ep, err := quic.Listen("udp", addr, cfg)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	defer ep.Close(context.Background())

	for {
		conn, err := ep.Accept(context.Background())
		if err != nil {
			log.Fatalf("failed to accept: %v", err)
		}
		stream, err := conn.AcceptStream(context.Background())
		if err != nil {
			log.Fatalf("failed to open stream: %v", err)
		}
		go func(s *quic.Stream) {
			buf := make([]byte, 2048)
			n, err := s.Read(buf)
			if err != nil {
				log.Fatalf("read error: %v", err)
			}
			fmt.Println("Client text:", string(buf[:n]))
			msg := []byte("Hello world with QUIC!")
			_, err = s.Write(msg)
			if err != nil {
				log.Fatalf("failed to write: %v", err)
			}

			s.Flush()
			conn.Wait(context.Background())
			stream.Close()
		}(stream)
	}
}
