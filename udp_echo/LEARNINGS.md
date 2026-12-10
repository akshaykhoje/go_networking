# What is a UDP echo server?

This is similar to the TCP echo server from the user's perspective, where the client will send a text msg to the server and server will send the same message back to the client. The only difference here would be that, the Transport layer protocol to be used here is going to be the UDP and not TCP.

```
CLIENT
SERVER

|--------------------- Datagram ------------------->| 
|                                                   |
|<----------------- Echo Datagram ------------------| 
|                                                   |
```

## NOTE:

> UDP doesn't establish a connection before exchaning data.

There is:
- No TCP three-way handshake.
- No Accept() operation.
- No dedicated connection per client.
- No built-in acknowledgement of successful delivery.
- No guarantee that packets arrive in order.

Instead, UDP apps exchange individual msgs called datagrams.

*In TCP, the server establishes a connection with each client.*

*In UDP, the server simply receives a datagrama and knows where it came from because the datagram includes the sender's IP address and port.*


## Observations:

SERVER
```
└─$ go run main.go
Starting UDP Echo server...
{"time":"2026-12-10T19:15:10.830954034+05:30","level":"INFO","msg":"Server is listening on port 8080"}
{"time":"2026-12-10T19:16:31.104907684+05:30","level":"INFO","msg":"Received message","client":"127.0.0.1:46400","payload":"hello","bytes":6}
{"time":"2026-12-10T19:16:39.58655292+05:30","level":"INFO","msg":"Received message","client":"127.0.0.1:33996","payload":"yooo","bytes":5}
{"time":"2026-12-10T19:17:01.355463531+05:30","level":"INFO","msg":"Received message","client":"127.0.0.1:46400","payload":"Bandoleros","bytes":11}
{"time":"2026-12-10T19:17:08.741113024+05:30","level":"INFO","msg":"Received message","client":"127.0.0.1:33996","payload":"Australia","bytes":10}

```

CLIENT 1
```
2026/12/10 19:16:28 Starting UDP Echo client...
Server address: 127.0.0.1:8080
Type a message and press Enter to send it. Type 'exit' to quit.
hello
Echoed: hello
Bandoleros
Echoed: Bandoleros
exit
2026/12/10 19:17:19 Exiting client...
```

CLIENT 2
```
2026/12/10 19:16:36 Starting UDP Echo client...
Server address: 127.0.0.1:8080
Type a message and press Enter to send it. Type 'exit' to quit.
yooo
Echoed: yooo
Australia
Echoed: Australia
exit
2026/12/10 19:17:11 Exiting client...
```

Here, it was observed that when a client code terminates, the server doesn't care about it. It doesn't get notified that a user has disconnected. Because there's no connection between them as such, it's simply datagram transfer without any handshake.

> This is true to UDP's `connectionless` nature.

#### Q.) In a real life usage like Gaming or VoIP, how does the server then detect if a user has left?

-> For this, at the application layer, disconnect detection logic has to be applied, like polling every few seconds/minutes i.e. the heartbeat packets with an inactivity timeout or an explicity "BYE" control message before closing.