package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/joho/godotenv"
)

// globally shared map to store connected clients and their connections
var (
	clients = make(map[string]net.Conn)
	mu      *sync.RWMutex
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	slog.Info("starting TCP chat room server")
	mu = &sync.RWMutex{}

	err := godotenv.Load("../../.env")
	if err != nil {
		slog.Error("failed to load environment file", "error", err)
		os.Exit(1)
	}

	server_port := os.Getenv("SERVER_PORT")
	server_ip := os.Getenv("SERVER_IP")

	if server_port == "" || server_ip == "" {
		slog.Error("SERVER_PORT or SERVER_IP is not set")
		os.Exit(1)
	}

	address := server_ip + ":" + server_port
	listener, err := net.Listen("tcp", address)
	if err != nil {
		slog.Error("failed to start TCP listener", "address", address, "error", err)
		os.Exit(1)
	}
	defer listener.Close()

	slog.Info("TCP chat room server listening", "address", address)

	// Channel to listen for OS signals
	signalContext, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	go func() {
		<-signalContext.Done()
		slog.Info("shutdown signal received")

		broadcastShutdown()

		mu.Lock()
		connections := make([]net.Conn, 0, len(clients))
		for _, conn := range clients {
			connections = append(connections, conn)
		}
		clear(clients)
		mu.Unlock()

		for _, conn := range connections {
			_ = conn.Close()
		}

		_ = listener.Close()
		slog.Info("server gracefully stopped", "active_clients", 0)
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if signalContext.Err() != nil {
				return
			}
			slog.Error("failed to accept connection", "error", err)
			continue
		}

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
			slog.Warn("client attempted to register with an empty username", "remote_addr", conn.RemoteAddr())
			if _, err := conn.Write([]byte("Username cannot be empty.\nEnter username: \n")); err != nil {
				return "", err
			}
			continue
		}
		if err := registerUser(conn, username); err != nil {
			slog.Warn("username registration rejected", "username", username, "remote_addr", conn.RemoteAddr(), "reason", err)
			if _, writeErr := conn.Write([]byte(err.Error() + "\nEnter username: \n")); writeErr != nil {
				return "", writeErr
			}
			continue
		}
		slog.Info("client registered", "username", username, "remote_addr", conn.RemoteAddr(), "active_clients", getActiveClientCount())
		if _, err := conn.Write([]byte("Welcome to the chat room!\n\n")); err != nil {
			activeClients := unregisterUser(username)
			slog.Info("client disconnected", "username", username, "remote_addr", conn.RemoteAddr(), "active_clients", activeClients)
			return "", err
		}
		return username, nil
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", io.EOF
}

func getActiveClientCount() int {
	mu.RLock()
	defer mu.RUnlock()
	return len(clients)
}

func unregisterUser(username string) int {
	mu.Lock()
	delete(clients, username)
	count := len(clients)
	mu.Unlock()
	return count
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
			slog.Error("failed to broadcast message", "sender", senderUsername, "recipient", conn.RemoteAddr(), "error", err)
		}
	}
}

func broadcastShutdown() {
	mu.RLock()
	connections := make([]net.Conn, 0, len(clients))
	for _, conn := range clients {
		connections = append(connections, conn)
	}
	mu.RUnlock()

	for _, conn := range connections {
		if _, err := conn.Write([]byte("SERVER_SHUTDOWN\n")); err != nil {
			slog.Error("failed to send shutdown message", "recipient", conn.RemoteAddr(), "error", err)
		}
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	username, err := getUsername(conn, scanner)
	if err != nil {
		if err != io.EOF {
			slog.Error("failed to get username", "remote_addr", conn.RemoteAddr(), "error", err)
		}
		return
	}

	defer func() {
		activeClients := unregisterUser(username)
		slog.Info("client disconnected", "username", username, "remote_addr", conn.RemoteAddr(), "active_clients", activeClients)
	}()

	for scanner.Scan() {
		message := scanner.Text()
		if strings.TrimSpace(message) == "" {
			slog.Warn("empty chat message ignored", "username", username, "remote_addr", conn.RemoteAddr())
			continue
		}

		slog.Info("chat message received", "username", username, "remote_addr", conn.RemoteAddr(), "message", message)
		broadcastMessage(conn, username, message)
	}
	if err := scanner.Err(); err != nil {
		slog.Error("connection read failed", "username", username, "remote_addr", conn.RemoteAddr(), "error", err)
	}
}

func clear(clients map[string]net.Conn) {
	for k := range clients {
		delete(clients, k)
	}
}
