# 1. What is a TCP Echo Server?

A TCP Echo server is a simple network application that:
1. Listens for incoming TCP connections.
2. Accepts connections from clients.
3. Receives data sent by a client.
4. Sends the exact same data back to that client.

Suppose you have two programs running:

- **Server:** Listening on 127.0.0.1:8080
- **Client:** Listening on 127.0.0.1:8080

```
CLIENT
SERVER

|----------------- TCP Connection ----------------->| 
|                                                   |
|----------------- "Hello Server" ----------------->| 
|                                                   |
|<---------------- "Hello Server" ------------------|
|                                                   |
|----------------- "How are you?" ----------------->|
|                                                   |
|<---------------- "How are you?" ------------------|
|                                                   |
```

> NOTE: Here, the client and server both are the same machine since they are running on the loopback interface i.e. localhost.

## TCP Client

A **TCP Client** is an application that initiates a connection to a TCP server.

Its responsibilites are:

1. Establish a TCP conection with the server.
2. Send data over that connection.
3. Receive the server's response.
4. Close the connection when finished.

For example when we open a website using browser, the browser acts as a client communicating with a server, often using TCP underneath HTTP.

An echo client is much simpler because it just sends messages and reads them back.

### Important concept: TCP is a byte stream

Suppose our client sends:
```
Hello
World
```

We might expect the server to receive two separate messages.
But TCP doesn't preserve message boundaries.

The server might receieve:
```
"HelloWorld"
```

OR
```
"Hel"
"loW"
"orld"
```

Both are valid TCP behaviors.

## Under the hood

Before sending application data, TCP establishes a conection using the three-way handshake.

### Step 1: SYN

The client requests a connection.

### Step 2: SYN-ACK

The server acknowledges the request and responds.

### Step 3: ACK

The client acknowledges the server.

The connection is now estd.

```
CLIENT
|--------------------- SYN ------------------------>| 
|                                                   |
|<-------------------- SYN-ACK ---------------------| 
|                                                   |
|--------------------- ACK ------------------------>|
|                                                   |
|               connection ready                    |
|--------------------- DATA ----------------------->|
|                                                   |
|<------------------ ECHO --------------------------|
|                                                   |
```

> Important Detail: The TCP stack handles the three-way handshake. It isn't handled at the application layer, but at the Transport Layer.

Applications can only interact with TCP through socket APIs.