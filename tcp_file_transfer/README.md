## Milestone1: TCP server initialization and client connection

Verify the server on linux:
```
cd ./go_networking/tcp_file_transfer
go run ./cmd/server --port 9000
```

Look for a `Listening on` log appear on the terminal. This addres may appear as `[::]:9000` or `0.0.0.0:9000`, depending on the system. The server binds to available network interfaces; clients on the same machine should connect to `127.0.0.1:9000`. If the port is already in use, choose another port in both terminals.

### Verify the Go Client

With the server still running, in another terminal, run the following command:

```
cd ./go_networking/tcp_file_transfer
go run ./cmd/client --server 127.0.0.1:9000 --timeout 5s
```
