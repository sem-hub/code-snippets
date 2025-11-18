package main

import (
	"crypto/rand"
	"fmt"
	"log"

	"golang.org/x/crypto/chacha20poly1305"
)

func encrypt(plaintext, key []byte) (nonce, ciphertext []byte, err error) {
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, nil, err
	}

	nonce = make([]byte, chacha20poly1305.NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}

	ciphertext = aead.Seal(nil, nonce, plaintext, nil)
	return nonce, ciphertext, nil
}

func decrypt(nonce, ciphertext, key []byte) (plaintext []byte, err error) {
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}

	plaintext, err = aead.Open(nil, nonce, ciphertext, nil)
	return plaintext, err
}

func main() {
	var key [32]byte
	plaintext := []byte("Hello, World!")

	if _, err := rand.Read(key[:]); err != nil {
		log.Fatalf("Error generating random nonce: %v", err)
	}

	nonce, ciphertext, err := encrypt(plaintext, key[:])
	if err != nil {
		log.Fatalf("Error encrypting: %v", err)
	}

	fmt.Printf("Ciphertext: %x\n", ciphertext)
	fmt.Printf("Nonce: %x\n", nonce)

	// Join nonce and ciphertext for save or transfer and extract them later

	decryptedText, err := decrypt(nonce, ciphertext, key[:])
	if err != nil {
		log.Fatalf("Error decrypting: %v", err)
	}

	fmt.Printf("Decrypted Text: %s\n", decryptedText)
}
