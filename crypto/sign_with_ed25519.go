package main

import (
	"crypto/ed25519"
	"fmt"
)

func main() {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		fmt.Println("Error generating keys:", err)
		return
	}
	fmt.Println("Public Key:", publicKey)
	fmt.Println("Private Key:", privateKey)

	// Message to be signed
	message := []byte("This is a secret message")

	// Signing the message
	signature := ed25519.Sign(privateKey, message)
	fmt.Printf("Signature: %x\n", signature)
	fmt.Printf("Signature len: %d\n", len(signature))

	// Verify the signature
	isValid := ed25519.Verify(publicKey, message, signature)
	if isValid {
		fmt.Println("The signature is valid.")
	} else {
		fmt.Println("The signature is invalid.")
	}
}
