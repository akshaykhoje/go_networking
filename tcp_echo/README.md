# TCP Echo Server in Go

This assignment is a small TCP echo server and client written in Go. The server accepts a TCP connection, reads a line of text, and sends the same text back to the client.

I built this assignment as a way to get started with network programming in Go and learn how basic client-server communication works at the socket level.

## What it does

- Starts a TCP server on port `8080`
- Handles each client connection in its own goroutine
- Reads messages line by line
- Sends each message back to the client
- Lets the user close the client by typing `exit`

## Running it

Make sure Go is installed, then open two terminals in the project directory.

Start the server in the first terminal:

```bash
go run ./cmd/server
```

The server will listen on `0.0.0.0:8080`.

In the second terminal, start the client:

```bash
go run ./cmd/client
```

Type a message and press Enter. The server will echo it back. For example:

```text
Hello, server
Echoed: Hello, server
```

Type `exit` to stop the client.

## Built with

- Go standard library
- `net` for TCP connections
- `bufio` for reading text input
- `log/slog` for server logging
