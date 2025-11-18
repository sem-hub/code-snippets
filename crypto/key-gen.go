package main

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
)

func main() {
    key := make([]byte, 32) // 32 bytes for AES-256
    _, err := rand.Read(key)
    if err != nil {
        fmt.Println("Key generation error:", err)
        return
    }
    fmt.Printf("Generated key: %s\n", hex.EncodeToString(key))

    // Output:
    // Generated key: [random 64-character hex string]
}
