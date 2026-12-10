package main

import (
	"bytes"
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

	fmt.Println("Starting UDP Echo server...")

	// Listen for incoming UDP packets on port 8080
	conn, err := net.ListenPacket("udp", "0.0.0.0:8080")
	if err != nil {
		slog.Error("Error starting server", "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	slog.Info("Server is listening on port 8080")

	// Buffer to hold incoming datagrams
	buf := make([]byte, 1024)

	for {
		// Wait for an incoming UDP packet
		n, clientAddr, err := conn.ReadFrom(buf)
		if err != nil {
			slog.Error("Error reading packet", "error", err)
			continue
		}

		// Copy the slice so the main buffer can be safely reused on the next read
		payload := make([]byte, n)
		copy(payload, buf[:n])

		go handlePacket(conn, clientAddr, payload)
	}
}

func handlePacket(conn net.PacketConn, clientAddr net.Addr, data []byte) {
	packetLogger := slog.With("client", clientAddr.String())

	message := string(bytes.TrimRight(data, "\r\n"))
	packetLogger.Info("Received message", "payload", message, "bytes", len(data))

	// echo back the received data to the client
	if _, err := conn.WriteTo(data, clientAddr); err != nil {
		packetLogger.Error("Error sending response to client", "error", err)
		return
	}
}
