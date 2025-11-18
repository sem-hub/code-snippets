package main

import (
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"
    "fmt"
    "io"
	"bytes"

	"github.com/yi-jiayu/PRESENT.go"
)

func main() {
    plaintext := []byte("Hello, Go encryption! For long string we can check this cipher. Always not enough.")
    key := []byte("16-byte-key-for!") // 16 bytes

    // Encrypt
    ciphertext, err := encrypt(plaintext, key)
    if err != nil {
        fmt.Println("Encryption error:", err)
        return
    }
    fmt.Printf("Ciphertext len=%d (base64): %s\n", len(ciphertext), base64.StdEncoding.EncodeToString(ciphertext))

    // Decrypt
    decrypted, err := decrypt(ciphertext, key)
    if err != nil {
        fmt.Println("Decryption error:", err)
        return
    }
    fmt.Printf("Decrypted: len=%d %s\n", len(decrypted), decrypted)
}

func encrypt(plaintext, key []byte) ([]byte, error) {
    block, err := present.NewCipher(key)
    if err != nil {
        return nil, err
    }

    // Pad plaintext to block size
    padding := present.BlockSize - len(plaintext)%present.BlockSize
    padtext := append(plaintext, bytes.Repeat([]byte{byte(padding)}, padding)...)

    ciphertext := make([]byte, present.BlockSize+len(padtext))
    iv := ciphertext[:present.BlockSize]
    if _, err := io.ReadFull(rand.Reader, iv); err != nil {
        return nil, err
    }

    mode := cipher.NewCBCEncrypter(block, iv)
    mode.CryptBlocks(ciphertext[present.BlockSize:], padtext)

    return ciphertext, nil
}

func decrypt(ciphertext, key []byte) ([]byte, error) {
    block, err := present.NewCipher(key)
    if err != nil {
        return nil, err
    }

    if len(ciphertext) < present.BlockSize {
        return nil, fmt.Errorf("ciphertext too short")
    }

    iv := ciphertext[:present.BlockSize]
    ciphertext = ciphertext[present.BlockSize:]

    mode := cipher.NewCBCDecrypter(block, iv)
    mode.CryptBlocks(ciphertext, ciphertext)

    // Unpad
    padding := int(ciphertext[len(ciphertext)-1])
    return ciphertext[:len(ciphertext)-padding], nil
}
