# Application Protocol Design for GoFileTransfer

## What is Application Protocol Design?

An application protocol design (often called as application layer protocol) is a set of rules that defines how software apps format, send and receive data over a network. It sits at the top of the networking models - like layer 7 in the OSI model or the application layer in the TCP/IP model.

Common e.g.

- **HTTP / HTTPS:** Loads web pages and handles web traffic betn a client and a server (HTTPS adds encryption)
- **SMTP, IMAP and POP3:** Sends and retrieves emails.
- **FTP / SFTP:** Transfers files between computers or servers.
- **DNS:** Translates human-friendly domain names (like example.com) into IP addresses.
- **SSH / Telnet:** Lets you connect to and control remote systems over a network.

Usual Questions we must ask ourselves while designing such a protocol:

1. What operations the protocol supports?
2. How clients and servers communicate?
3. How messages are represented as bytes?
4. How msg boundaries are identified?
5. How files are transferred?
6. How errors and connection failures are handled?
7. How the protocol can evolve?

## 1. Top-Down Approach: First, Understand What We are Designing

Consider the command:
```
gftp upload report.pdf
```

At the application level, it looks simple. However, TCP doesn't understand the meaning of:
- upload
- report.pdf
- File size
- File metadata
- Transfer completion
- Success or failure

Think of TCP like a dumb service which only knows how to transport an ordered stream of bytes, whatsoever it is fed with.

> Our application protocol must define how those bytes are interpreted.

For e.g. the server needs to distinguish between:
```
UPLOAD REQUEST
FILE METADATA
FILE CONTENTS
TRANSFER COMPLETE
```

Without an agreed protocol between the client and the server, the server cannot reliably interpret the data it receives.

This is the fundamental problem we're solving when designing the application protocol.

## 2. Protocol Scope and Design Decisions

Boundaries of GFTP v1

| Property | Decision |
| ----------- | ----------- |
| Protocol Name | GFTP |
| Version | 1 |
| Transport Layer | TCP |
| Architecture | Centralized client-server |
| Default port | 9000 |
| Supported operations | UPLOAD, DOWNLOAD, LIST |
| Data encoding | Binary framing with JSON metadata |
| Byte order | Big-endian |
| File integrity | SHA-256 |
| Authentication | Not supported |
| Encryption | Not supported |
| Concurrent clients | Supported |
| Concurrent transfers per connection | Not supported | 
| File transfers per connection | One |
| File storage | Server filesystem |

## 3. Define the Protocol Operations

We need three operations.

### Operation 1: UPLOAD

The client uploads a file to the central server.

Expected communication:

```mermaid
sequenceDiagram
    actor CLIENT
    participant SERVER

    CLIENT->>SERVER: Connect
    CLIENT->>SERVER: UPLOAD_REQUEST
    SERVER-->>CLIENT: READY
    CLIENT->>SERVER: FILE_DATA
    SERVER-->>CLIENT: SUCCESS
    CLIENT->>SERVER: Connection closes
```

#### Responsibilities

**Client:**
1. Open the file
2. Calculate the SHA-256 checksum
3. Send the upload request
4. Wait for the server Acceptance
5. Stream the file
6. Wait for final acknowledgement

**Server:**
1. Validate the request
2. Check filename and size limits
3. Check for filename conflicts
4. Create a temporary destination file
5. Send READY
6. Receive the file
7. Verify its checksum
8. Publish the completed file
9. Send SUCCESS

If validation fails, the server sends an error instead of READY.

### Operation 2: DOWNLOAD

The client downloads an existin file from the server.

```mermaid
sequenceDiagram
    actor Client
    participant Server

    Client->>Server: Connect & DOWNLOAD_REQUEST
    Note over Server: 1. Locate requested file<br/>2. Validate access
    Server-->>Client: File Metadata (size, SHA-256, etc.)
    
    Note over Client: 1. Validate expected file size<br/>2. Create temporary local file
    Client->>Server: READY
    
    Server-->>Client: Stream file contents
    Server-->>Client: Final transfer status (SUCCESS)
    
    Note over Client: 1. Verify SHA-256<br/>2. Publish downloaded file
    Client->>Server: Connection closes
```

#### Responsibilities

**Client:**

1. Request a file
2. Receive metadata
3. Validate the expected file size
4. Create a temporary local file
5. Receive file contents
6. Verify SHA-256
7. Publish the downloaded file

**Server:**

1. Locate the requested file
2. Validate access
3. Return file metadata
4. Wait for READY
5. Stream the file
6. Send a final transfer status

### Operation 3: LIST

The client requests information about available files.

```mermaid
sequenceDiagram
    actor Client
    participant Server

    Client->>Server: Connect
    Client->>Server: LIST_REQUEST
    Server->>Client: LIST_RESPONSE

    Client->>Server: Connection closes
```

**Client:**

1. Request list of available files and their sizes. 

**Server:**

1. Responds with a JSON as follows:

```JSON
{
    "files":[
        {
            "name": "report.pdf",
            "size": 2623200
        },
        {
            "name": "image.png",
            "size": 789280
        }
    ]
}
```

## 4. The Most Important Part: Message Framing

Now we reach the core networking concept.

### Problem: TCP Does No Preserve Message Boundaries

Suppose a client sends two messages:

```Go
conn.Write([]byte("HELLO"))
conn.Write([]byte("WORLD"))
```

One might expect them to arrive first read as HELLO and then WORLD. But TCP does not guarantee this.

The server might receive this:
``` 
Read 1: HELLOWORLD
```

OR

```
Read 1: HE
Read 2: LLOW
Read 3: ORLD
```

Both are valid behaviors. This happens because TCP provides a byte stream, not discrete application messages.

Therefore, we must defin our own message boundaries.

### Our Solution: Length-Prefixed Framing

Every GFTP control message will have:

```
[HEADER][PAYLOAD]
```

The header tells the receiver how to interpret the payload.

For GFTP v1, let's try a fixed-size 12-byte header.

#### Header structure


| Field | Size | Description |
| --------- | ----------- | ----------- |
| Magic    | 4 bytes | Identifies GFTP |
| Version    | 4 bytes | Identifies GFTP |
| Message Type  | 4 bytes | Identifies GFTP |
| Flags    | 4 bytes | Identifies GFTP |
| Payload Length    | 4 bytes | Identifies GFTP |

Total: `12 bytes`

#### Binary Layout

```
Offset  Field
-------------
0-3     Magic
4       Version
5       Message Type
6-7     Flags
8-11    Payload Length
12...   Payload
```

#### Field definitions

**Magic:**

Four ASCII bytes - `GFTP`

**Message Type:**

A numeric identifier representing the operation

**Flags:**

For v1: `0x0000`
Any non-zero flags are rejected.

**Payload Length:**

An unsigned 32-bit integer encoded in network byte order(big-endian)

It specifies the exact number of bytes following the header.

e.g.
Suppose the payload contains: 
```HELLO```

It's length is five bytes.
The frame becomes:

```
47 46 54 50     Magic: GFTP
01              Version: 1
01              Message Type: 1
00 00           Flags
00 00 00 05     Payload Length: 5
48 45 4C 4C 4F  Payload: HELLO
```

The receive knows exactly how many bytes to read.

### Why not use delimiters instead?

We could separate messages using newline characters. However, binary file cna contain arbitrary bytes, including newline chars. Length-prefixed framing is more appropriate for our protocol.

