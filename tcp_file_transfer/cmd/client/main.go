package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout))
}

// runCLI parses the arguments and returns the process exit code.
func runCLI(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("client", flag.ContinueOnError)
	fs.SetOutput(out)
	server := fs.String("server", "127.0.0.1:9000", "server address in host:port form")
	timeout := fs.Duration("timeout", 5*time.Second, "maximum time to establish a connection")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	logger := log.New(out, "[CLIENT] ", log.LstdFlags)
	if err := connect(*server, *timeout, logger); err != nil {
		logger.Printf("connection failed: %v", err)
		return 1
	}
	return 0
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
