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
	ctx := context.Background()

	cfg := &quic.Config{
		TLSConfig: &tls.Config{
			InsecureSkipVerify: true,
			MinVersion:         tls.VersionTLS13,
			NextProtos:         []string{"quic-example"},
		},
		MaxBidiRemoteStreams: 10,
	}

	ep, err := quic.Listen("udp", ":0", nil)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	defer ep.Close(context.Background())
	conn, err := ep.Dial(ctx, "udp", addr, cfg)
	if err != nil {
		log.Fatalf("failed to dial: %v", err)
	}
	defer conn.Close()
	stream, err := conn.NewStream(ctx)
	if err != nil {
		log.Fatalf("failed to open stream: %v", err)
	}
	defer stream.Close()

	msg := []byte("Hello from QUIC client!")
	_, err = stream.Write(msg)
	if err != nil {
		log.Fatalf("write error: %v", err)
	}
	stream.Flush()

	//stream.CloseWrite()

	buf := make([]byte, 2048)
	n, err := stream.Read(buf)
	if err != nil {
		log.Fatalf("read error: %v", err)
	}

	fmt.Println("Server reply:", string(buf[:n]))

	// Wait for server connection close
	//conn.Wait(ctx)
}
