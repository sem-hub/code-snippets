package main

import (
    "crypto/hmac"
    "crypto/sha256"
    "fmt"
)

func main() {
    key := []byte("secret-key")
    message := []byte("Hello, HMAC!")

    h := hmac.New(sha256.New, key)
    h.Write(message)
    signature := h.Sum(nil)

    fmt.Printf("%x\n", signature)
}
