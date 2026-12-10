package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"net"
	"os"
)

func main() {
	// Initialize a JSON logger writing to standard output
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo, // Set minimum log level (Debug, Info, Warn, Error)
	}))
	slog.SetDefault(logger)

	fmt.Println("Starting TCP Echo server...")

	// Listen for incoming connections on port 8080
	listener, err := net.Listen("tcp", "0.0.0.0:8080")
	if err != nil {
		slog.Error("Error starting server:", err)
		os.Exit(1)
	}
	defer listener.Close()

	slog.Info("Server is listening on port 8080")

	for {
		// Wait for an incoming connection
		conn, err := listener.Accept()
		if err != nil {
			slog.Error("Error accepting connection:", err)
			continue
		}

		// Handle the connection in a new goroutine
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	connLogger := slog.With("client", conn.RemoteAddr().String())
	connLogger.Info("Client connected")

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := scanner.Text()
		connLogger.Info("Received message", "payload", message, "bytes", len(message))

		// write the data recieved from client back to the client conn
		if _, err := conn.Write([]byte(message + "\n")); err != nil {
			connLogger.Error("Error sending response to client", "error", err)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		connLogger.Error("conection read error", "error", err)
	}

	connLogger.Info("Client disconnected")
}
