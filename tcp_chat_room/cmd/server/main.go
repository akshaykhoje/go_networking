package main

import (
	"bufio"
	"fmt"
	"net"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Starting TCP Chat Room server...")

	err := godotenv.Load("../.env")
	if err != nil {
		fmt.Println("Error loading .env file:", err)
		os.Exit(1)
	}

	server_port := os.Getenv("SERVER_PORT")
	server_ip := os.Getenv("SERVER_IP")

	if server_port == "" || server_ip == "" {
		fmt.Println("SERVER_PORT or SERVER_IP not set in .env file")
		os.Exit(1)
	}

	listener, err := net.Listen("tcp", server_ip+":"+server_port)
	if err != nil {
		fmt.Println("Error starting server:", err)
		os.Exit(1)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		// Handle the incoming connection in a new goroutine
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := scanner.Text()
		fmt.Println("Received message:", message)

		// broadcast the message to all connected clients except the sender
		// broadcastMessage(conn, message)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Connection read error:", err)
	}
}
