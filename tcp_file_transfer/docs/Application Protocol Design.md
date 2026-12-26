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
    Server-->>Client: TRANSFER_END
    
    Note over Client: 1. Verify SHA-256<br/>2. Publish downloaded file
    Client->>Server: SUCCESS or ERROR acknowledgement
    Server->>Client: Connection closes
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
| Version    | 4 bytes | Protocol version |
| Message Type  | 4 bytes | Identifies the control message |
| Flags    | 4 bytes | Reserved; zero in GFTP v1 |
| Payload Length    | 4 bytes | Length of the control payload |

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

## Define Message Types

Every protocol message needs a unique identifier.

Let's define the following messages bytes.

| Hex code | Message type | Direction |
| -------- | -------- | -------- |
| 0x01  | UPLOAD_REQUEST | Client -> Server |
| 0x02  | DOWNLOAD_REQUEST | Client -> Server |
| 0x03  | LIST_REQUEST  | Client -> Server |
| 0x04  | READY  | Either direction |
| 0x05  | FILE_METADATA  | Server -> Client |
| 0x06  | LIST_RESPONSE  | Server -> Client |
| 0x07  | SUCCESS  | Either direction (server for upload, client for download) |
| 0x08  | ERROR  | Either direction |
| 0x09  | TRANSFER_END  | Server -> Client |

### Why isn't FILE_DATA included here?

Because file contents will use a separate transfer phase.

We will not wrap every file chunk in a GFTP control-message header.

Instead the protocol will swtich temporarily from framed control msgs to fixed-length raw byte stream.

## 6. Control Messages vs File Data

Out protocol will have two types of transmission.

### Type A: Control Messages

Examples:

- UPLOAD_REQUEST
- DOWNLOAD_REQUEST
- READY
- SUCCESS
- ERROR

These use the 12-byte header. The payload contains JSON.

```JSON
{
    "filename": "report.pdf",
    "size": 2621000,
    "sha256": "..."
}
```

### Type B: File Data

File contents are transmitted as raw bytes.

e.g.

```
[12-byte UPLOAD_REQUEST header]
[JSON metadata]

[12-byte READY header]
[READY payload]

[Raw file bytes]
```
> The server knows how many file bytes to read because the metadat contains the file size - from the `size` field of the metadata.

After receiving those bytes, it returns to reading framed control messages.

### Why this design?

Suppose we're transferring a 1 GiB file.

We could have added a protocol header to every 64 KiB chunk. However, that would only add overhead and complexity to implementation, without providing much 'learning' benefits.

Using this raw stream allows us to focus on:

- TCP stream behavior
- Buffered reads and writes
- Partial writes
- File I/O
- Transfer integrity

> NOTE: A 64 KiB applicaiton buffer is not a network packet boundary. TCP may segment and combine writes independently.

## 7. Detailed UPLOAD Protocol

Let's define the upload operation precisely.

### Step 1: Client sends UPLOAD_REQUEST

Message type:
```
0x01
```

Payload:
```JSON
{
    "filename": "report.pdf",
    "size": 2126400,
    "sha256": "64-char-lowercase-hex-sha256"
}
```

The `sha256` value must contian a real 64-char hexadecimal digest.

#### Server validation

The server checks:
1. Filename is valid
2. File size is nonnegative
3. File size is within the configured limit
4. Checksum has the expected format
5. Destination filename is available
6. Storage is available

For GFTP v1, let's go with:
- Max file size: 1GiB
- Max control-message payload: 1MiB
- Max filename length: 255 UTF-8 bytes
- No directory separators in filenames

The server must reject invalid requests before reading file contents.

### Step 2: Server sends READY

Message type:
```
0x04
```

Payload:
```JSON
{
    "status": "ready"
}
```

The client must wait for this msg before sending file data.

### Step 3: Client streams file contents

The client sends exactly the declared no. of bytes.

For e.g.
```
2126400
```

No additional file-data header is needed. The server must consume exactly this many bytes.

### Step 4: Server verifies the file

The server checks:

```
Actual bytes received === Declared file size
Actual SHA-256 === Declared SHA-256
```

The file is stored temporarily until verification succeeds.

### Step 5: Server sends SUCCESS

Message type:
```
0x07
```

Payload:
```JSON
{
    "status": "success",
    "filename": "report.pdf",
    "bytes_received": 2624100,
    "checksum_verified": true
}
```

The server should send this only after the completed file has been successfully published. The client then reports a successful upload!

## 8. Detailed DOWNLOAD Protocol

Downloads reverse the direction of the file data.

### Step 1: Client sends DOWNLOAD_REQUEST

Message type:
```
0x02
```

Payload:
```JSON
{
    "filename": "report.pdf"
}
```

### Step 2: Server sends FILE_METADATA

Message type:
```
0x05
```

Payload:
```JSON
{
    "filename": "report.pdf",
    "size": 2624100,
    "sha256": "..."
}
```

If the file doesn't exist, the server sends ERROR instead.

### Step 3: Client sends READY

Message type:
```
0x04
```

Payload:
```JSON
{
    "status": "ready"
}
```

This indicates that the client has prepared it's destination file.

### Step 4: Server streams file contents

The server sends exactly the no. of bytes declared in FILE_METADATA.


### Step 5: Server sends TRANSFER_END

Message type:
```
0x09
```

Payload:
```JSON
{
    "status": "complete"
}
```

### Step 6: Client validates sha256 of the received file

After receiving the complete file, the client independently calculates it's SHA-256 checksum.

### Step 7: Client sends acknowledgement to server

The client must acknowledge the server that the verification of SHA256 with SUCCESS or ERROR.

### Step 8: Server closes connection

The server then closes the connection.

#### Successful verification should look like this:

Client sends:

```JSON
{
    "status": "success",
    "checksum_verified": true,
    "bytes_received": 2624100
}
```

#### Failed verificaiton should look like this:

> If the verificaiton fails, display a message to the client on the cli that there's a mismatch.

Client sends:
```JSON
{
    "code": "CHECKSUM_MISMATCH",
    "message": "Downloaded file checksum doesn't match the expected checksum"
}
```

We can reuse the existing SUCCESS (0x07) and ERROR (0x08) message types.

The server should wait for the final acknowledgement before recording the download as client-confirmed successful.

If the acknowledgement never arrives, the server records the result as unconfirmed after waiting for 10 minutes.

## 9. LIST Protocol

The LIST operation is simpler because it does not transfer raw file data.

### Request

Message type:
```
0x03
```

Payload:
```JSON
{}
```

### Response

Message type:
```
0x06
```

Payload:
```JSON
{
    "files": [
        {
            "filename": "report.pdf",
            "size": 2621400
        },
        {
            "filename": "image.png",
            "size": 524800
        }
    ]
}
```

The complete response must fit within the 1MiB control-payload limit.

For GFTP v1, if the directory listing exceeds this limit, the server must return an error.

We can add pagination later.

## 10. Error Handling

A protocol must define how failures are communicated.

### TODO:
Define error codes as you go. Account for both ***application-level*** and ***transport-level*** failures.

## 11. Protocol State Machines

This is essential for preventing invalid message sequences.

### Upload states

```
CONNECTED 
    |
    v
UPLOAD_REQUEST_RECEIVED
    |
    v
VALIDATING
    |
    +-----Invalid ----> ERROR -----> CLOSED
    |
    v
READY_SET
    |
    v
RECEIVING_FILE
    |
    v
VERIFYING_FILE
    |
    +-----Failed ----> ERROR -----> CLOSED
    |
    v
FILE_COMMITTED
```


### Downlaod states

```
CONNECTED
    |
    v
DOWNLOAD_REQUEST_RECEIVED
    |
    v
FILE_LOOKUP
    |
    +---- Not Found ---> ERROR ---> CLOSED
    |
    v
METADATA_SENT
    |
    v
WAITING_FOR_READY
    |
    v
SENDING_FILE
    |
    v
TRANSFER_END_SENT
    |
    v
WAITING_FOR_ACKNOWLEDGEMENT
    |
    +---- Failed ---> ERROR (display error msg) ---> CLOSED
    |
    v
CLOSED
```

## 12. Where to start from? (TODO)

Thinking in terms of what may help us build next things in verificaiton...

Since everything depends on correctly interpreting messages, I believe our first implementation milestone should be:

**Build the GFTP message framing layer.**

Thus, we will be implementing the following first:
- The 12-byte header structure.
- Big-endian encoding
- Message serialization
- Message deserialization
- Magic-byte validation
- Protocol-version validation
- Message-type validation
- Payload-length validation

Followed by unit tests for:

| Test | Expected result |
| ----------- | ----------- |
| Encode valid message | Correct binary representation |
| Decode valid message | Original message reconstructed |
| Invalid magic bytes | Rejected |
| Unsupported version | Rejected |
| Unknown message type | Rejected |
| Oversized payload | Rejected |
| Incomplete header | Error |
| Truncated payload | Error |
| Fragmented reads | Successfully reconstructed |

**NOTE:** The GFTP protocol uses two framing mechanism:

1. **Control messages:** Fixed header + length-prefixed JSON payload.
2. **File transfers:** Raw bytes with the exactl length declared in metadata.
