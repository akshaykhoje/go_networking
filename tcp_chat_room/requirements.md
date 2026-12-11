# Multi-client TCP Chat Server

Imagine a simple terminal-based chat application.

You start a TCP server on your machine. Multiple clients connect to that server using it's IP address and port.

For e.g.

```
go run server.go

[SERVER] Listening on 127.0.0.1:5000
[SERVER] Alice connected
[SERVER] Bob connected
[SERVER] Charlie connected
```

Client 1: Alice

```
go run client.py

Enter username: Alice
Connected to chat server!!!

Alice: Hello everyone!
Bob: Hey Alice!
Charlie: What's up?
```

Client 2: Bob

```
go run client.py

Enter username: Bob
Connected to chat server!!!

Alice: Hello everyone!
Bob: Hey Alice!
Charlie: What's up?
```

Client 3: Charlie

```
go run client.py

Enter username: Charlie
Connected to chat server!!!

Alice: Hello everyone!
Bob: Hey Alice!
Charlie: What's up?
```

## Expected behaviour

1. The server starts and listens for incoming TCP connections
2. Alice connects to the server
3. Bob connects to the same server
4. Charlie connects to the same server
5. The server receives Alice's message
6. The server forwards that message to Bob and Charlie
7. All three clients can continue communicating independently

### Important

Clients can never communicate directly with each other. All communication goes through the server.

## Functional Requirements

### FR-01: TCP Server Initialization

The server must:

- Create a TCP socket
- Bind to a configurable IP address and port
- Listen for incoming connections
- Accept multiple client connections
- Continue accepting new clients while existing clients communicate

**Acceptance criteria:** At least three clients can connect simultaneously

### FR-02: Client Connection

Each client must:

- Create its own TCP socket
- Connect to the server
- Provide a username
- Receive confirmation of successful connection

**Acceptance criteria:** Multiple independent terminal sessions can connect to the same server

### FR-03: Concurrent Client Handling

This is the most important requirement

The server must handle multiple clients concurrently

For e.g.

- Alice sends msgs continuously
- Bob remains idle
- Charlie sends a msg
- The server must process both Alice's and Charlie's msgs w/o waiting for Bob

**Acceptance criteria:** An idle client must not block communication between other clients.

### FR-04: Message Broadcasting

When a client sends a message:

1. The server receives it
2. The server identifies the sender
3. The server forwards the msg to every other connected client

If Alice sends a msg, Bob and Charlie must receive the msg, Alice need not receive her own msg back.

**Acceptance criteria:** Messages reach all other currently connected clients

### FR-05: Client Disconnection

Clients must be able to disconnect gracefully.

e.g.
```
Alice: /quit
```

Expected server behavrior:
```
[SERVER] Alice disconnected
[SERVER] Active clients: 2
```

The server should:

- Detect disconnected clients
- Close their sockets
- Remove them from the active client collection
- Continue serving other clients

**Acceptance criteria:** Disconnecting one client does not crash the server or interrupt other clients

### FR-06: Error Handling

Your application should handle:

- Connection refused
- Unexpected client disconnection
- Broken connections
- Empty messages
- Invalid usernames
- Server shutdown

**Acceptance criteria:** Common networking failures are handled without crashing the entire application
