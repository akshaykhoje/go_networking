package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	log.Println("Starting TCP Echo client...")

	// connect to the TCP echo server
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal("Failed to connect to server:", err)
	}
	defer conn.Close()

	fmt.Println("Server address:", conn.RemoteAddr().String())
	fmt.Println("Type a message and press Enter to send it. Type 'exit' to quit.")

	// read user input from stdin terminal
	stdinScanner := bufio.NewScanner(os.Stdin)

	// read response from the server
	serverReader := bufio.NewReader(conn)

	for stdinScanner.Scan() {
		message := stdinScanner.Text()
		if message == "exit" {
			log.Println("Exiting client...")
			break
		}

		// send the message to the server
		_, err := conn.Write([]byte(message + "\n"))
		if err != nil {
			log.Println("Error sending message:", err)
			continue
		}

		// wait for and read the server's echoed response up to the newline
		response, err := serverReader.ReadString('\n')
		if err != nil {
			log.Fatalf("Failed to read response from server: %v", err)
		}

		fmt.Printf("Echoed: %s", response)
	}

	if err := stdinScanner.Err(); err != nil {
		log.Println("Error reading from stdin:", err)
	}
}
