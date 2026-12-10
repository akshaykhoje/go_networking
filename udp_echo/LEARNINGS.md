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
