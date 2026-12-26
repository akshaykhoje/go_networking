package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"
)

func main() {
	server := flag.String("server", "127.0.0.1:9000", "server address in host:port form")
	timeout := flag.Duration("timeout", 5*time.Second, "maximum time to establish a connection")
	flag.Parse()

	logger := log.New(os.Stdout, "[CLIENT] ", log.LstdFlags)
	if err := connect(*server, *timeout, logger); err != nil {
		logger.Fatalf("connection failed: %v", err)
	}
}

// opens a connection and closes it immediately temporarily. Will add protocol logic later
func connect(address string, timeout time.Duration, logger *log.Logger) error {
	if timeout <= 0 {
		return fmt.Errorf("timeout must be greater than zero")
	}
	if _, _, err := net.SplitHostPort(address); err != nil {
		return fmt.Errorf("invalid server address %q (expected host:port): %w", address, err)
	}

	logger.Printf("Connecting to %s", address)
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return fmt.Errorf("dial %s: %w", address, err)
	}
	defer conn.Close()

	logger.Printf("Connected to %s", conn.RemoteAddr())
	return nil
}
