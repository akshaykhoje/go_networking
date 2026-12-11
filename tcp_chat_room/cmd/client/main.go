package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"
	"time"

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

	address := localhost_ip + ":" + server_port
	// Set a timeout for the connection attempt
	conn, err := net.DialTimeout(protocol, address, 5*time.Second)
	if err != nil {
		var netErr net.Error
		switch {
		case errors.Is(err, syscall.ECONNREFUSED):
			fmt.Printf("Unable to connect: the server at %s is not running or refused the connection.\n", address)
		case errors.As(err, &netErr) && netErr.Timeout():
			fmt.Printf("Unable to connect: connection to %s timed out.\n", address)
		default:
			fmt.Printf("Unable to connect to %s: %v\n", address, err)
		}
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
				fmt.Println("\nServer connection closed. The server may have shut down.")
				os.Exit(0)
			}
			if response == "SERVER_SHUTDOWN\n" {
				fmt.Println("\nServer has shut down. Please reconnect later.")
				os.Exit(0)
			}
			fmt.Print(response)
		}
	}()

	fmt.Println("Type a message and press Enter to send it. Type 'exit' to quit.")

	// read user input from stdin terminal
	stdinScanner := bufio.NewScanner(os.Stdin)

	for stdinScanner.Scan() {
		message := stdinScanner.Text()
		if strings.TrimSpace(message) == "" {
			fmt.Println("Message cannot be empty.")
			continue
		}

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
