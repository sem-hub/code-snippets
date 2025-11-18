package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
)

func main() {
	alicePrivateKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	alicePublicKey := alicePrivateKey.PublicKey()
	bobPrivateKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	bobPublicKey := bobPrivateKey.PublicKey()

	aliceSharedSecret, err := alicePrivateKey.ECDH(bobPublicKey)
	if err != nil {
		panic(err)
	}
	bobSharedSecret, err := bobPrivateKey.ECDH(alicePublicKey)
	if err != nil {
		panic(err)
	}
	// Both shared secrets should be equal
	fmt.Println("Alice's shared secret:", aliceSharedSecret)
	fmt.Println("Bob's shared secret:  ", bobSharedSecret)

	// Generate a new key pair
	sessionPublicKey, sessionPrivateKey, err := ed25519.GenerateKey(
		bytes.NewReader(aliceSharedSecret))
	if err != nil {
		panic(err)
	}
	_ = sessionPrivateKey
	fmt.Println("Common session key:", sessionPublicKey)

	sessionPublicKey1, sessionPrivateKey1, err := ed25519.GenerateKey(
		bytes.NewReader(bobSharedSecret))
	if err != nil {
		panic(err)
	}
	_ = sessionPrivateKey1
	fmt.Println("Common session key:", sessionPublicKey1)
}
