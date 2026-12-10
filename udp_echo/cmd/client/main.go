package main

import (
	"fmt"
	"log"
	"net"
	"time"
)

func main() {
	// resolve the server address
	serverAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:8080")
	if err != nil {
		log.Fatalf("Failed to resolve server address: %v", err)
	}
	
	// create a UDP socket
	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		log.Fatalf("Failed to dial UDP server: %v", err)
	}
	defer conn.Close()

	// send a message to the server
	message := "Hello, UDP server!"
	_, err = conn.Write([]byte(message))
	if err != nil {
		log.Fatalf("Failed to send message: %v", err)
	}

	fmt.Println("Sent:", string(message))

	// response timeout
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	// buffer for the response
	buffer := make([]byte, 1024)

	// receive the response from the server
	n, _, err := conn.ReadFromUDP(buffer)
	if err != nil {
		log.Fatalf("Failed to read response: %v", err)
	}

	fmt.Printf("Received response from server: %s\n", string(buffer[:n]))
}