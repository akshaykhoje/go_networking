# UDP Echo Server in Go

This project is a small UDP echo server and client written in Go. The client sends a message as a UDP datagram, and the server sends that datagram back to the sender.

I built this as part of getting started with network programming in Go. It is a simple way to explore UDP communication, understand datagrams, and compare them with the TCP version in this repository.

## What it does

- Starts a UDP server on port `8080`
- Receives individual datagrams from clients
- Sends each datagram back to the address it came from
- Uses an existing UDP socket for communication
- Stops the client when the user types `exit`

UDP is connectionless, so the server does not create a dedicated connection for each client or receive a disconnect notification. This implementation also sets a three-second read timeout in the client so it does not wait indefinitely for a response.

## Running it

Make sure Go is installed, then open two terminals in the project directory.

Start the server in the first terminal:

```bash
go run ./cmd/server
```

The server listens on `0.0.0.0:8080`.

In a second terminal, start the client:

```bash
go run ./cmd/client
```

The client currently sends messages to `127.0.0.1:8080`, so it works when both programs run on the same machine. Type a message and press Enter to see the server echo it back:

```text
hello
Echoed: hello
```

Type `exit` to close the client.

## Built with

- Go standard library
- `net` for UDP sockets and datagrams
- `bufio` for reading text input
- `log/slog` for server logging
