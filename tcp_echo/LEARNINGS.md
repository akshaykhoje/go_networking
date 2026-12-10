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

## Additionals

- The `0.0.0.0` binds the server to every available IPv4 network interface. It is not an address clients should use as the destination.
- This server can connect from docker containers, mobile or simply from the same machine as the server, just that they must be all on the same network.
- A client on the same machine can use `127.0.0.1:8080`. Devices on the local network should use the server’s LAN IP and port, such as `192.168.1.10:8080`.

#### Q.) Why is it giving the same IP address for both client and server i.e. `127.0.0.1`, but with different ports?

Observation:

```
SERVER
└─$ go run main.go
Starting TCP Echo server...
{"time":"2026-12-10T16:31:48.441285638+05:30","level":"INFO","msg":"Server is listening on port 8080"}
{"time":"2026-12-10T16:31:56.143255289+05:30","level":"INFO","msg":"Client connected","client":"127.0.0.1:40064"}
{"time":"2026-12-10T16:32:03.69826042+05:30","level":"INFO","msg":"Received message","client":"127.0.0.1:40064","payload":"hello","bytes":5}
{"time":"2026-12-10T16:32:09.386805769+05:30","level":"INFO","msg":"Client disconnected","client":"127.0.0.1:40064"}
^Csignal: interrupt
```

```
CLIENT
└─$ go run main.go 
2026/12/10 16:31:56 Starting TCP Echo client...
Server address: 127.0.0.1:8080
Type a message and press Enter to send it. Type 'exit' to quit.
hello
Echoed: hello
exit
2026/12/10 16:32:09 Exiting client...
```

ANSWER:

> Because both programs are running on the same machine, and both ends are using the loopback interface.

- 127.0.0.1:8080 is the client’s destination: it connects to the server through localhost.
- 127.0.0.1:40064 is the server-side view of the connection: 40064 is an automatically assigned source port chosen by the client.

> If the client ran on another device, the `127.0.0.1` must be replaced with `192.168.1.x`. This address can be found using `hostname -I` or `ifconfig`.
