package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

// keep main function small to increase code coverage
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := runCLI(ctx, os.Args[1:], os.Stdout)
	stop()
	os.Exit(code)
}

// runCLI parses the arguments and returns the process exit code.
func runCLI(ctx context.Context, args []string, out io.Writer) int {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.SetOutput(out)
	port := fs.Int("port", 9000, "TCP listening port (1-65535)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	logger := log.New(out, "[SERVER] ", log.LstdFlags)
	if err := run(ctx, *port, logger); err != nil {
		logger.Printf("server stopped: %v", err)
		return 1
	}
	return 0
}

func run(ctx context.Context, port int, logger *log.Logger) error {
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

	// closing the listener unblocks Accept, so serve can return
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()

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
