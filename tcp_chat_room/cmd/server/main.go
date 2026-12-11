package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/joho/godotenv"
)

// globally shared map to store connected clients and their connections
var (
	clients = make(map[string]net.Conn)
	mu      *sync.RWMutex
)

func main() {
	fmt.Println("Starting TCP Chat Room server...")
	mu = &sync.RWMutex{}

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

func registerUser(conn net.Conn, username string) error {
	mu.Lock()
	defer mu.Unlock()

	if _, exists := clients[username]; exists {
		return fmt.Errorf("username %s is already taken", username)
	}

	clients[username] = conn
	return nil
}

func getUsername(conn net.Conn, scanner *bufio.Scanner) (string, error) {
	if _, err := conn.Write([]byte("Enter username: \n")); err != nil {
		return "", err
	}
	for scanner.Scan() {
		username := strings.TrimSpace(scanner.Text())
		if username == "" {
			if _, err := conn.Write([]byte("Username cannot be empty.\nEnter username: \n")); err != nil {
				return "", err
			}
			continue
		}
		if err := registerUser(conn, username); err != nil {
			if _, writeErr := conn.Write([]byte(err.Error() + "\nEnter username: \n")); writeErr != nil {
				return "", writeErr
			}
			continue
		}
		if _, err := conn.Write([]byte("Welcome to the chat room!\n\n")); err != nil {
			unregisterUser(username)
			return "", err
		}
		return username, nil
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", io.EOF
}

func unregisterUser(username string) {
	mu.Lock()
	defer mu.Unlock()

	delete(clients, username)
}

func broadcastMessage(sender net.Conn, senderUsername string, message string) {
	mu.RLock()
	recipients := make([]net.Conn, 0, len(clients))
	for _, conn := range clients {
		recipients = append(recipients, conn)
	}
	mu.RUnlock()

	for _, conn := range recipients {
		prefix := senderUsername + ": "
		if conn == sender {
			prefix = "You: "
		}

		payload := []byte(prefix + message + "\n")
		if _, err := conn.Write(payload); err != nil {
			fmt.Println("Error broadcasting message:", err)
		}
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	username, err := getUsername(conn, scanner)
	if err != nil {
		if err != io.EOF {
			fmt.Println("Error asking for username:", err)
		}
		return
	}

	defer unregisterUser(username)

	fmt.Println("Client connected:", username, conn.RemoteAddr().String())

	// continue processing msgs using the existing scanner
	for scanner.Scan() {
		message := scanner.Text()
		fmt.Println("Received message from", username, ":", message)

		// Send the message to all connected clients, with a sender-specific prefix.
		broadcastMessage(conn, username, message)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Connection read error:", err)
	}

	fmt.Printf("%s has left the chat room\n", username)
}
