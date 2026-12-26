# Project Overview

## TL;DR

We are building a centralized client-server file storage system, where files can be uploaded to or downloaded from. Basically we can say this is going to act as our artifactory to store files. The underlying transport layer protocol that is going to be used is the TCP; the app being built in golang, with a client-server architecture. Clients can connect to this server to either upload files or download files on the server. Since our goal here is to learn networking and thoroughly understand the difference between the transport and the application layer, we are not going to use the HTTP or FTP or any existing libraries for file transfer. The clients can be unauthorized (anonymous).

## Project Name: GoFileTransfer

- Type: Client-server networking app
- Language: Golang
- Transport Layer Protocol: TCP
- Interface: CLI
- Architecture: Client-server
- Primary Goal: Build a reliable file transfer application using TCP sockets

## What are we building?

Imagine two computers connected over a network:

- Computer A: Runs the file-transfer client
- Computer B: Runs the file-transfer server

### The client should be able to:

1. Connect to the server using it's IP address and port.
2. Select a file from its local filesystem.
3. Send information about the file.
4. Transfer the file over a TCP conn.
5. Receive confirmation that the server successfully received it.
6. Verify that the transferred file is identical to the original.

### The server should be able to:

1. Listen for incoming TCP connections.
2. Accept the file transfer requests.
3. Receive file metadata.
4. Receive the file in chunks.
5. Save the file to its local filesystem.
6. Verify file integrity.
7. Report whether the transfer succeeded or failed.

### Example

#### Start the server:

```
go run ./cmd/server --port 9000 --dir ./uploads
```

Expected output:

```
[SERVER] Listening on 0.0.0.0:9000
[SERVER] Upload directory: ./uploads
[SERVER] Waiting for connections...
```

#### Start the client:

```
go run ./cmd/client --server 192.168.1.20:9000 --file ./documents/report.pdf
```

Expected output:

```
[CLIENT] Connecting to 192.168.1.20:9000
[CLIENT] Connected successfully

File: report.pdf
Size: 25 MB

[CLIENT] Sending file metadata...
[CLIENT] Server accepted transfer.

[CLIENT] Transferring file...

Progress: 25%
Progress: 50%
Progress: 75%
Progress: 100%

[CLIENT] Waiting for verificaiton...

[CLIENT] Transfer successful!
[CLIENT] SHA-256 checksum verified
```

# What are the Learning Expectations?

Before discussions requirements, let's establish what you should understand after completing the project.

| Area | Expected understanding |
| ----------- | ----------- |
| TCP sockets | How apps establish conns and xchg data |
| TCP streams | Why TCP doesn't preserver application message boundaries | 
| Binary transmission | How files are represeneted and transmitted as bytes | 
| Protocol design | How to define messages, metadata and control signals | 
| File I/O | HHow to read and write large files efficiently | 
| Buffering | How buffers affect memory usage and performance | 
| Concurrency | How a server handles multiple simultaneous transfers | 
| Error handling | How apps respond to disconnections and failures | 
| Integrity | How checksums detect corrupted or incomplete files | 
| Performance | How to measure throughput and identify bottlenecks | 
| Security | How to prevent unsafe uploads and resource exhaustion | 

**The most important learning outcome is understanding the difference between TCP's responsibilities and your app's responsibilities.**
