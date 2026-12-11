# Multi-client TCP Chat Room

A terminal-based chat application written in Go. A TCP server accepts multiple clients and broadcasts messages through the server to every connected client.

## Project Structure

```text
.
├── cmd
│   ├── client
│   │   └── main.go
│   └── server
│       └── main.go
├── go.mod
├── go.sum
├── README.md
└── requirements.md
```

## Requirements

- Go 1.27 or newer
- A local `.env` file

Create a `.env` file in the project root or use the one here:

```dotenv
SERVER_IP=127.0.0.1
SERVER_PORT=5000
LOCALHOST_IP=127.0.0.1
PROTOCOL=tcp
```

The server IP and client IP may be changed for a network deployment. `PROTOCOL` must be `tcp`.

## Running the Server

From the project root:

```bash
cd cmd/server
go run main.go
```

The server loads `../../.env`, binds to `SERVER_IP:SERVER_PORT`, and starts accepting connections. Stop it with `Ctrl+C`.

## Running a Client

Open a separate terminal for each client:

```bash
cd cmd/client
go run main.go
```

At connection time, the client requests a username:

```text
Enter username:
Alice
Welcome to the chat room!
```

Then enter a message and press Enter.

## Message Behavior

- The sender receives the message as `You: <message>`.
- Other clients receive `<username>: <message>`.
- A server log records the sender, message, and active client count.
- Clients communicate only through the server; clients do not connect directly to each other.

Example:

```text
Alice sends: Hello everyone!

Alice sees: You: Hello everyone!
Bob sees:   Alice: Hello everyone!
Charlie sees: Alice: Hello everyone!
```

## Disconnecting

Enter `exit` or `quit` in the client terminal:

```text
Exiting client...
```

This closes the client's TCP connection. The server removes the username, closes its connection context, continues serving other clients, and logs the remaining active client count.

## Handled Edge Cases

- **Multiple clients:** Connections are handled in separate goroutines, so an idle client does not block others.
- **Duplicate usernames:** The server rejects the name and prompts the client to enter another username.
- **Empty usernames:** Whitespace-only usernames are rejected with a re-prompt.
- **Empty messages:** The client refuses to send whitespace-only messages. The server also ignores them as a defensive check.
- **Unknown or extra input:** Normal text is treated as a chat message.
- **Unexpected client disconnect:** The server detects EOF or socket read errors, unregisters the client, and continues running.
- **Broken connections:** Broadcast write failures are logged without crashing the server.
- **Connection refused:** The client reports that the server is unavailable or refused the connection.
- **Connection timeout:** The client connection attempt has a timeout and reports timeout failures clearly.
- **Server shutdown:** `Ctrl+C` or `SIGTERM` triggers graceful shutdown. The server sends `SERVER_SHUTDOWN` to clients, closes connections, clears the active client collection, and stops the listener.
- **Server shutdown from the client side:** Clients recognize `SERVER_SHUTDOWN`; unexpected socket closure is also reported as a possible server shutdown.

## Structured Logging

The server uses Go's `log/slog` package and logs:

- Server startup and listening address
- Environment and listener errors
- Client registration and rejection
- Active client counts on join and leave
- Received messages
- Broadcast failures
- Connection read failures
- Graceful shutdown

## Testing

Run all project packages from the project root:

```bash
go test ./...
```

## Manual Multi-client Test

1. Start the server.
2. Start at least three clients in separate terminals.
3. Enter a different username in each client.
4. Send a message from one client.
5. Verify other clients receive `<username>: <message>`.
6. Verify the sender receives `You: <message>`.
7. Exit one client and verify the server active-client count decreases.
8. Stop the server and verify connected clients receive a shutdown notice.
