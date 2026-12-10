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

	err := godotenv.Load("../../.env")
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

func getUsername(conn net.Conn) (string, error) {
	if _, err := conn.Write([]byte("Enter username: " + "\n")); err != nil {
		return "", err
	}
	unameScan := bufio.NewScanner(conn)
	if unameScan.Scan() {
		return unameScan.Text(), nil
	}
	return "", unameScan.Err()
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	username, err := getUsername(conn)
	if err != nil {
		fmt.Println("Error asking for username:", err)
		return
	}
	fmt.Println("Client connected:", username, conn.RemoteAddr().String())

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

	fmt.Printf("%s has left the chat room\n", username)
}

/*
Next step is to maintain a collection of connected clients by their username. When a new client connects, prompt them for a username and store it in a map along with their connection. When broadcasting messages, iterate through the map and send the msg to all the clients except the sender. Also, handle client disconnections by removing them from the map when they disconnect.
*/
