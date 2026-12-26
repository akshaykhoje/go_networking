package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"testing"
	"time"
)

const testTimeout = 2 * time.Second

// chanWriter sends every log line to a channel, so tests can wait for
// events from other goroutines without sleeps or data races.
type chanWriter chan string

func (w chanWriter) Write(p []byte) (int, error) {
	w <- string(p)
	return len(p), nil
}

func newTestLogger() (*log.Logger, chanWriter) {
	lines := make(chanWriter, 32)
	return log.New(lines, "", 0), lines
}

// waitForLog fails the test unless the next log line contains want.
func waitForLog(t *testing.T, lines chanWriter, want string) {
	t.Helper()
	select {
	case got := <-lines:
		if !strings.Contains(got, want) {
			t.Fatalf("log line = %q, want it to contain %q", got, want)
		}
	case <-time.After(testTimeout):
		t.Fatalf("timed out waiting for log containing %q", want)
	}
}

// fakeListener always fails Accept with the given error.
type fakeListener struct {
	net.Listener
	err error
}

func (f fakeListener) Accept() (net.Conn, error) { return nil, f.err }

// failingConn fails on Read and records whether it was closed.
type failingConn struct {
	net.Conn
	readErr error
	closed  bool
}

func (c *failingConn) Read([]byte) (int, error) { return 0, c.readErr }
func (c *failingConn) Close() error             { c.closed = true; return nil }
func (c *failingConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1234}
}

func TestRunInvalidPort(t *testing.T) {
	tests := []struct {
		name string
		port int
	}{
		{"negative", -1},
		{"zero", 0},
		{"above max", 65536},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, _ := newTestLogger()
			err := run(context.Background(), tt.port, logger)
			if err == nil || !strings.Contains(err.Error(), "invalid port") {
				t.Fatalf("run(%d) error = %v, want invalid port error", tt.port, err)
			}
		})
	}
}

func TestRunPortInUse(t *testing.T) {
	busy, err := net.Listen("tcp", ":0") // the OS picks a free port
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer busy.Close()

	logger, _ := newTestLogger()
	err = run(context.Background(), busy.Addr().(*net.TCPAddr).Port, logger)

	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		t.Fatalf("run() error = %v, want wrapped *net.OpError", err)
	}
}

func TestServeReturnsNilWhenListenerClosed(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	logger, _ := newTestLogger()

	done := make(chan error, 1)
	go func() { done <- serve(listener, logger) }()
	listener.Close()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve() error = %v, want nil", err)
		}
	case <-time.After(testTimeout):
		t.Fatal("serve() did not return after listener was closed")
	}
}

func TestServeReturnsAcceptError(t *testing.T) {
	acceptErr := errors.New("boom")
	logger, _ := newTestLogger()

	err := serve(fakeListener{err: acceptErr}, logger)
	if !errors.Is(err, acceptErr) {
		t.Fatalf("serve() error = %v, want it to wrap %v", err, acceptErr)
	}
}

func TestServeHandlesClientsConcurrently(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()
	logger, lines := newTestLogger()
	go serve(listener, logger)

	first, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("dial first: %v", err)
	}
	defer first.Close()
	waitForLog(t, lines, "Client connected: "+first.LocalAddr().String())

	// The first client is still open; a blocking server would stall here.
	second, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("dial second: %v", err)
	}
	defer second.Close()
	waitForLog(t, lines, "Client connected: "+second.LocalAddr().String())

	secondAddr := second.LocalAddr().String()
	second.Close()
	waitForLog(t, lines, "Client disconnected: "+secondAddr)

	firstAddr := first.LocalAddr().String()
	first.Close()
	waitForLog(t, lines, "Client disconnected: "+firstAddr)
}

func TestHandleConnectionDrainsDataAndCloses(t *testing.T) {
	server, client := net.Pipe() // in-memory connection, no real network
	defer client.Close()
	logger, lines := newTestLogger()

	done := make(chan struct{})
	go func() {
		defer close(done)
		handleConnection(server, logger)
	}()
	waitForLog(t, lines, "Client connected")

	client.SetDeadline(time.Now().Add(testTimeout))
	if _, err := client.Write(make([]byte, 64*1024)); err != nil {
		t.Fatalf("write: %v", err)
	}
	client.Close()

	// The very next line must be the disconnect, so no error was logged.
	waitForLog(t, lines, "Client disconnected")
	<-done

	if _, err := server.Read(make([]byte, 1)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("server conn read error = %v, want %v", err, io.ErrClosedPipe)
	}
}

func TestHandleConnectionLogsReadError(t *testing.T) {
	conn := &failingConn{readErr: errors.New("connection reset")}
	logger, lines := newTestLogger()

	handleConnection(conn, logger)

	waitForLog(t, lines, "Client connected")
	waitForLog(t, lines, "Connection error for 127.0.0.1:1234: connection reset")
	waitForLog(t, lines, "Client disconnected")
	if !conn.closed {
		t.Fatal("connection was not closed")
	}
}

// freePort asks the OS for an unused port, then releases it for the test to use.
func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestRunCLIExitCodes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"help", []string{"-h"}, 0},
		{"unknown flag", []string{"-nope"}, 2},
		{"non-numeric port", []string{"-port=abc"}, 2},
		{"port out of range", []string{"-port=70000"}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runCLI(context.Background(), tt.args, io.Discard); got != tt.want {
				t.Fatalf("runCLI(%q) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}

func TestRunCLIServesUntilCancelled(t *testing.T) {
	port := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lines := make(chanWriter, 32)

	done := make(chan int, 1)
	go func() { done <- runCLI(ctx, []string{fmt.Sprintf("-port=%d", port)}, lines) }()
	waitForLog(t, lines, "Listening on")

	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	waitForLog(t, lines, "Client connected")
	conn.Close()
	waitForLog(t, lines, "Client disconnected")

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
	case <-time.After(testTimeout):
		t.Fatal("server did not stop after cancel")
	}
}
