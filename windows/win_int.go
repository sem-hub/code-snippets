package main

import (
	"fmt"
	"syscall"

	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

func main() {
	addrs, err := winipcfg.GetAdaptersAddresses(syscall.AF_INET, winipcfg.GAAFlagDefault)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	for _, addr := range addrs {
		fmt.Println("Address:", addr.AdapterName())
	}
}
