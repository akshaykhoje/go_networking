package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	// resolve the UDP address
	addr, err := net.ResolveUDPAddr("udp", "0.0.0.0:8080")
	if err != nil {
		log.Fatalf("Failed to resolve UDP address: %v", err)
	}

	// create a UDP socket
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalf("Failed to listen on UDP address: %v", err)
	}
	defer conn.Close()

	fmt.Println("Starting UDP Echo server on port 8080...")

	// buffer for incoming datagrams
	buffer := make([]byte, 1024)

	for {
		// receive datagram
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("Error receiving data: %v", err)
			continue
		}

		fmt.Printf("Received %d bytes from %s: %s\n", n, clientAddr, string(buffer[:n]))

		// echo the datagram back to the client
		_, err = conn.WriteToUDP(buffer[:n], clientAddr)
		if err != nil {
			log.Printf("Write error: %v", err)
			continue
		}
	}
}