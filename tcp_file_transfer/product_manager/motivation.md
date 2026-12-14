# Building a TCP-Based File Transfer System from Scratch

Since our primary objective is to understand computer networking deeply through hands-on implementation in Go, it's a good idea to build this project without relying on HTTP, FTP or an existing file transfer libraries.

The objective is not simply to transfer a file successfully.

> The goal is to understand how apps reliably transfer large amounts of binary data across n/ws, how TCP behaves during transmission and how to design our own application-layer protocol.

In our earlier discussions, we covered socket programming, a multi-client TCP chat server, etc. This one is a natural progression because it introduces binary data transmission, TCP stream handling, file I/O, protocol design.
