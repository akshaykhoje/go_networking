# Functional Requirements

Functional requirements define **what your app must do.**

## FR-00: Four Primary Operations the server must be able to perform

| Operation | Description | Direction |
| --------- | ----------- | ----------- |
| UPLOAD    | Upload a file to central storage              | Client -> Server |
| DOWNLOAD  | Download an existing file                     | Server -> Client |
| LIST      | Retrieve available files and metadata         | Server -> Client |
| DELETE    | Delete a sorted file (optional, restricted)   | Client -> Server |

For the first complete version, atleast the UPLOAD, DOWNLOAD and LIST functionalities must be implemented.


## FR-01: TCP Server Initialization

The server must:

1. Accept a configurable listening port.
2. Create a TCP listening socket.
3. Bind to the configured network address.
4. Start listening for incoming connections.
5. Accept incoming client conns.
6. Log conn events.
7. Continue accepting conns until shutdown.

Relevant Go APIs:

```Golang
net.Listen()
net.Listener.Accept()
net.Connect
net.Conn.Close()
```

### Acceptance Criteria

- The server successfully starts on port 9000.
- A client can connect to the server.
- The server identifies conn and disconn events.
- Invalid port configs produce meaningful errors.

**Learning objective:** Understand TCP server initialization and socket lifecyel mgmt.

## FR-02: TCP Client Connection

The client must:

1. Accept a server IP address and port.
2. Establish a TCP connection.
3. Detect conn failures
4. Report meaningful errors
5. Close the conn after completing the transfer.

```Golang
net.Dial()
net.DialTimeout()
net.Conn.Close()
```

### Acceptance Criteria

- The client connects successfully when the server is available.
- The client reports conn refusal when the server is unavailable.
- The client doesn't hang indefinitely when the server cannot be reached.

**Learning objective:** Understand conn establishment, conn refusal and n/w timeouts.

## FR-03: File Selection and Validation

The client must allow the user to specify a local file.

e.g.
```
go run ./cmd/client \
    --server localhost:9000 \
    --file ./sample.txt
```

Before transferring, the client must:
- Verify that the file exists
- Verify that it is a regular file
- Verify that it can be opened for reading
- Determine it's Size
- Extract its filename

Relevant Go APIs:
```
os.Open()
os.Stat()
filepath.Base()
```

### Acceptance Criteria

- Valid files are accepted
- Mising files produce errors
- Directories cannot be uploaded as files
- Empty files are supported

**Learning objective:** Understand filesystem operationsa and error handling.

## FR-04: File Metadata Transmission

This is one of the most imp reqs:

Before sending the actual file contents, the client must communicate info about the file.

For e.g.
```Plain Text
Filename: report.pdf
File Size: 2621000 bytes
Checksum: SHA-256 digest
```

The server needs this info to determine:

- What file is being transferred?
- How many bytes should it receive?
- When does the file transfer end?
- How can it verify the received file?

### Important networking concept

**TCP is a byte-stream protocol, not a message-oriented protocol.**

The design of your aplication should clearly separate metadata from file contents.

#### Recommended approach

Use length-prefixed msgs:

For e.g.
```Plain Text
[Metadata length][Metadata][File contents]
```

A more precise initial format could be:

| Field | Encoding |
| ----------- | ----------- |
| Magic identifier | 4 bytes |
| Protocol version | 1 byte | 
| Metadata length | 4 bytes, unsigned, big-endian |
| Metadata | UTF-8 JSON |
| File contents | Exactly `file_size` bytes |

Example metadata:
```JSON
{
    "filename": "report.pdf",
    "file_size": 2621000,
    "checksum_algorithm": "sha256",
    "checksum": "..."
}
```

The checksum field must contain the actual SHA-256 digest.

The server reads the fixed-length header, then the specified metadata length, then exactly the declared number of file bytes.

**Learning objective:** Undersatnd app-layer protocol framing, serialization and binary encoding.

## FR-05: File Transfer Using Chunks

The app must transfer files incrementally, rather than loading the entire file into memory.

- Don't load the entire 1GB file into RAM! That's inefficient usage of resources.
- Read the file in fixed-size buffers and write those bytes to the TCP conn.

For our implementation, use:
```Plain Text
Chunk size: 64 KiB
```

*Can play with different buffer sizes later.*

Relevant Go APIs:
```
os.File.Read()
net.Conn.Write()
io.Copy()
io.CopyBuffer()
```

### Acceptance Criteria

- Small files transfer successfully.
- Large files transfer without being fully loaded into memory.
- Files are reconstructed correctly.
- The app handles partial reads and write errors.

**Learning objective:** Understand buffered I/O, streaming, and the relnship between app writes and TCP transmission.

## FR-06: Fiel Reception and Storage

The server must: 

1. Receive file metadata.
2. Validate the metadata.
3. Create a destination file.
4. Receive the expected number of bytes.
5. Write the received data to disk.
6. Detect incomplete transfers.
7. Close the file correctly.


Relevant Go APIs:
```
os.Create()
os.OpenFile()
io.CopyN()
os.File.Write()
```

It's recommended that we write to a temporary file first. Once complete then rename it to.

For e.g.

`report.pdf.part` -> `report.pdf`

### Acceptance Criteria

- Complete files are saved correctly.
- Incomplete files are not published as successful uploads.
- Disk-write errors are handled.
- Existing files are not silently overwritten.

**Learning objective:** Understand streaming writes, file system safety, and transfer completion.

## FR-07: File Integrity Verification

How do you know that the file received by the server is identical to the original?

Thus, implement SHA-256 checksum verification.

The client must calculate the SHA-256 checksum source file, include it in the metadata and transfer the file to the server.

The server msut receive the file, calculate it's SHA-256 checksum. Compare it with the expected checksum value from the metadata. Accept or reject the transfer.

Relevant Go package:
```
crypto/sha256
```

### Acceptance Criteria

- Identical files produce matching checksums.
- Modified files produce mismatching checksums.
- Checksum mismatches cause the transfer to fail.
- Failed transfers do not replace valid existing files.

**Important:** SHA-256 detects accidental differences, but a checksum sent over an unauthenticated conn doesn't protect against an active attacker who can modify both the file and checksum.

**Learning objective:** Understand data integrity and the distinction between checksums and authenticated communication.

## FR-08: Transfer Status and Acknowledgement:

After receiving and verifying the file, the server must send a response.

e.g.
```JSON
{
    "status": "success",
    "bytes_received": 2621000,
    "checksum_verified": true
}
```

failure e.g.

```JSON
{
    "status": "failed",
    "error": "checksum_mismatch"
}
```

### Acceptance Criteria

- Successful transfers receive Acknowledgement
- Failed transfers receive an error when the conn remains usable.
- Unexpected conn termination is reported as failure or an unkown completion state, not success.

**Learning objective:** Understand app-level Acknowledgements and why TCP Acknowledgements are not equivalent to app success.

## FR-09: Transfer Progress

The client should display upload progress.

e.g.
```
File: archive.zip

Transferred: 300 MB / 500 MB
Progress: 60%
```

Calculate Progress using:
```
Progress = \frac{BytesTransferred}{TotalFileSize} \times 100
```

Handle empty files separately.

Optionally, can also display:
- bytes transferred
- current throughput
- avg throughput

**Learning objective:** Understand transfer accounting and througput measurement.

## FR-10: Mutliple Concurrent Clients

Once the basic implementation works, extend the server to support multiple clients.

e.g.
```
Client A -> uploads report.pdf
Client B -> uploads video.mp4
Client C -> uploads backup.zip
```

All three should be able to transfer files concurrently.

### Implemenation expectations

- Each client conn has an independent handler
- Transfers do not block unrelated clients
- Shared state is synchronized when necessary
- One failed transfer does not termiate the server

### Acceptance Criteria

- At least five clients can transfer files simultaneously in a local test.
- Every transferred file passes checksum verificaiton.
- The server remains operational when one client disconnects.

**Learning objective:** Understand goroutines, concurrent n/w I/O and resource management.

## FR-11: Client-side Download Integrity Verification

The GFTP client must indepdently verify the integration of every downloaded file using SHA-256.
