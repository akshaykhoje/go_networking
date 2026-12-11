package main

import (
	"bufio"
	"fmt"
	"net"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Print("Starting TCP Chat Room client...")
	// connect to the TCP echo server

	err := godotenv.Load("../../.env")
	if err != nil {
		fmt.Println("Error loading .env file:", err)
		os.Exit(1)
	}

	server_port := os.Getenv("SERVER_PORT")
	localhost_ip := os.Getenv("LOCALHOST_IP")
	protocol := os.Getenv("PROTOCOL")

	if server_port == "" || localhost_ip == "" || protocol == "" {
		fmt.Println("SERVER_PORT, SERVER_IP or PROTOCOL not set in .env file. Terminating client...")
		os.Exit(1)
	}

	conn, err := net.Dial(protocol, localhost_ip+":"+server_port)
	if err != nil {
		fmt.Println("Failed to connect to server:", err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Println("Server address:", conn.RemoteAddr().String())

	// Read server responses in a separate goroutine while stdin is being read.
	serverReader := bufio.NewReader(conn)
	go func() {
		for {
			response, err := serverReader.ReadString('\n')
			if err != nil {
				return
			}
			fmt.Print(response)
		}
	}()

	fmt.Println("Type a message and press Enter to send it. Type 'exit' to quit.")

	// read user input from stdin terminal
	stdinScanner := bufio.NewScanner(os.Stdin)

	for stdinScanner.Scan() {
		message := stdinScanner.Text()
		if message == "exit" || message == "quit" {
			fmt.Println("Exiting client...")
			break
		}

		// send the message to the server
		_, err := conn.Write([]byte(message + "\n"))
		if err != nil {
			fmt.Println("Error sending message:", err)
			continue
		}

		// wait for the server to broadcast the message
	}

	if err := stdinScanner.Err(); err != nil {
		fmt.Println("Error reading from stdin:", err)
	}
}
