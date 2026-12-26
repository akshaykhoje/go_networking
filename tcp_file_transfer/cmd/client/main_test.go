package main

import (
	"bytes"
	"errors"
	"io"
	"log"
	"net"
	"strings"
	"testing"
	"time"
)

const testTimeout = 2 * time.Second

func newTestLogger() (*log.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return log.New(&buf, "", 0), &buf
}

func listen(t *testing.T) *net.TCPListener {
	t.Helper()
	l, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}) // port 0: any free port
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { l.Close() })
	return l
}

func TestConnectRejectsBadInput(t *testing.T) {
	tests := []struct {
		name    string
		address string
		timeout time.Duration
		wantErr string
	}{
		{"zero timeout", "127.0.0.1:9000", 0, "timeout must be greater than zero"},
		{"negative timeout", "127.0.0.1:9000", -time.Second, "timeout must be greater than zero"},
		{"empty address", "", time.Second, "invalid server address"},
		{"missing port", "127.0.0.1", time.Second, "invalid server address"},
		{"too many colons", "127.0.0.1:90:00", time.Second, "invalid server address"},
		{"IPv6 without brackets", "::1:9000", time.Second, "invalid server address"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, logs := newTestLogger()
			err := connect(tt.address, tt.timeout, logger)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("connect() error = %v, want it to contain %q", err, tt.wantErr)
			}
			if logs.Len() != 0 {
				t.Errorf("logs = %q, want none before validation passes", logs.String())
			}
		})
	}
}

func TestConnectSucceedsAndClosesConnection(t *testing.T) {
	listener := listen(t)
	address := listener.Addr().String()
	logger, logs := newTestLogger()

	// The OS completes the handshake and queues the connection,
	// so connect() can finish before we call Accept.
	if err := connect(address, testTimeout, logger); err != nil {
		t.Fatalf("connect() error = %v", err)
	}

	for _, want := range []string{"Connecting to " + address, "Connected to " + address} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("logs = %q, want them to contain %q", logs.String(), want)
		}
	}

	listener.SetDeadline(time.Now().Add(testTimeout))
	conn, err := listener.Accept()
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	defer conn.Close()

	// EOF on the server side proves the client closed its end.
	conn.SetReadDeadline(time.Now().Add(testTimeout))
	if _, err := conn.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("server read error = %v, want EOF", err)
	}
}

func TestConnectDialFailure(t *testing.T) {
	listener := listen(t)
	address := listener.Addr().String()
	listener.Close() // nothing is listening on this port now

	logger, logs := newTestLogger()
	err := connect(address, testTimeout, logger)

	var opErr *net.OpError
	if !errors.As(err, &opErr) || opErr.Op != "dial" {
		t.Fatalf("connect() error = %v, want wrapped dial *net.OpError", err)
	}
	if strings.Contains(logs.String(), "Connected to") {
		t.Errorf("logs = %q, should not report success", logs.String())
	}
}

func TestConnectTimeout(t *testing.T) {
	listener := listen(t)
	logger, _ := newTestLogger()

	// 1ns expires before any dial can complete.
	err := connect(listener.Addr().String(), time.Nanosecond, logger)

	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("connect() error = %v, want timeout error", err)
	}
}

func TestRunCLIExitCodes(t *testing.T) {
	up := listen(t).Addr().String()
	closed := listen(t)
	down := closed.Addr().String()
	closed.Close()

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"success", []string{"-server=" + up}, 0},
		{"help", []string{"-h"}, 0},
		{"unknown flag", []string{"-nope"}, 2},
		{"bad duration", []string{"-timeout=soon"}, 2},
		{"zero timeout", []string{"-timeout=0s"}, 1},
		{"server down", []string{"-server=" + down}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runCLI(tt.args, io.Discard); got != tt.want {
				t.Fatalf("runCLI(%q) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}
