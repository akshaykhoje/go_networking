package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
)

func main() {
	port := flag.Int("port", 9000, "TCP listening port (1-65535)")
	flag.Parse()

	logger := log.New(os.Stdout, "[SEVER] ", log.LstdFlags)
	if err := run(*port, logger); err != nil {
		logger.Fatalf("server stopped: %v", err)
	}
}

func run(port int, logger *log.Logger) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid port %d: must be between 1 and 65535", port)
	}

	// empty host listens on the available network interfaces
	address := net.JoinHostPort("", strconv.Itoa(port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", address, err)
	}
	defer listener.Close()

	logger.Printf("Listening on %s", listener.Addr())
	return serve(listener, logger)
}

func serve(listener net.Listener, logger *log.Logger) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return fmt.Errorf("accept connection: %w", err)
		}

		// create new goroutine to handle each new connection independent of the rest
		go handleConnection(conn, logger)
	}
}

func handleConnection(conn net.Conn, logger *log.Logger) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	logger.Printf("Client connected: %s", remote)

	// TODO: call protocol logic
	if _, err := io.Copy(io.Discard, conn); err != nil {
		logger.Printf("Connection error for %s: %v", remote, err)
	}
	logger.Printf("Client disconnected: %s", remote)
}
