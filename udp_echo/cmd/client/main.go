package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"time"
)

func main() {
	log.Println("Starting UDP Echo client...")

	// Create a "connected" UDP socket bound to the server's address
	conn, err := net.Dial("udp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal("Failed to dial server:", err)
	}
	defer conn.Close()

	fmt.Println("Server address:", conn.RemoteAddr().String())
	fmt.Println("Type a message and press Enter to send it. Type 'exit' to quit.")

	// Read user input from stdin terminal
	stdinScanner := bufio.NewScanner(os.Stdin)

	// Buffer to hold incoming UDP datagrams
	buf := make([]byte, 1024)

	for stdinScanner.Scan() {
		message := stdinScanner.Text()
		if message == "exit" {
			log.Println("Exiting client...")
			break
		}

		// Send the message as a single UDP datagram
		_, err := conn.Write([]byte(message + "\n"))
		if err != nil {
			log.Println("Error sending message:", err)
			continue
		}

		// allow a client to wait for a max of 3 seconds for response from server
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))

		// Read the echoed datagram from the server
		n, err := conn.Read(buf)
		if err != nil {
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				log.Println("Timed out waiting for response from server")
				continue
			}
			log.Fatalf("Failed to read response from server: %v", err)
		}

		fmt.Printf("Echoed: %s", string(buf[:n]))
	}

	if err := stdinScanner.Err(); err != nil {
		log.Println("Error reading from stdin:", err)
	}
}
