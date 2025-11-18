package main

import (
	"fmt"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv6"
	"net"
	"os"
)

func main() {
	// Создаем ICMPv6 соединение
	conn, err := icmp.ListenPacket("ip6:ipv6-icmp", "::")
	if err != nil {
		fmt.Println("Error listening:", err)
		os.Exit(1)
	}
	defer conn.Close()

	// Целевой IPv6 адрес (например, DNS-сервер Google)
	target := "2001:4860:4860::8888"
	ipAddr, err := net.ResolveIPAddr("ip6", target)
	if err != nil {
		fmt.Println("Error resolving address:", err)
		os.Exit(1)
	}

	// Создаем ICMPv6 Echo Request сообщение
	msg := icmp.Message{
		Type: ipv6.ICMPTypeEchoRequest,
		Code: 0,
		Body: &icmp.Echo{
			ID:   12345,
			Seq:  1,
			Data: []byte("Hello IPv6!"),
		},
	}

	// Маршалим сообщение в бинарный формат
	data, err := msg.Marshal(nil)
	if err != nil {
		fmt.Println("Error marshaling message:", err)
		os.Exit(1)
	}

	// Отправляем ICMPv6 пакет
	if _, err := conn.WriteTo(data, ipAddr); err != nil {
		fmt.Println("Error sending packet:", err)
		os.Exit(1)
	}

	fmt.Printf("Sent ICMPv6 Echo Request to %s\n", target)

	// Буфер для ответа
	reply := make([]byte, 1500)

	// Читаем ответ
	n, peer, err := conn.ReadFrom(reply)
	if err != nil {
		fmt.Println("Error reading reply:", err)
		os.Exit(1)
	}

	// Парсим ответ
	rm, err := icmp.ParseMessage(ipv6.ICMPTypeEchoReply.Protocol(), reply[:n])
	if err != nil {
		fmt.Println("Error parsing reply:", err)
		os.Exit(1)
	}

	// Обрабатываем ответ
	switch rm.Type {
	case ipv6.ICMPTypeEchoReply:
		fmt.Printf("Got Echo Reply from %s\n", peer)
		if echo, ok := rm.Body.(*icmp.Echo); ok {
			fmt.Printf("ID: %d, Seq: %d, Data: %s\n", echo.ID, echo.Seq, echo.Data)
		}
	default:
		fmt.Printf("Got %+v from %s\n", rm, peer)
	}
}
