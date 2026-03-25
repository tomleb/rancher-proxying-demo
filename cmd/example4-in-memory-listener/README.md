# Example 4: In-Memory `net.Listener` + HTTP Server

This example builds both sides of networking in memory:

- a custom `net.Listener` for the server side
- a matching `DialContext` for the client side

No TCP sockets are opened.

## What this demonstrates

- `http.Server.Serve` can run on any `net.Listener`, not just a TCP listener.
- `DialContext` can return any `net.Conn` implementation.
- `net.Pipe` is a simple way to create an in-memory client/server connection
  pair.

## How it works

- `inMemoryListener` keeps a channel of incoming server-side connections.
- `DialContext` creates `(clientConn, serverConn)` with `net.Pipe()`.
- It sends `serverConn` into the listener channel so `Accept()` can return it
  to the HTTP server.
- It returns `clientConn` to the HTTP client transport.
- The server and client then speak normal HTTP over that in-memory pipe.

The request URL host is fake (`.invalid`) to make it clear no real DNS/IP
resolution is involved.

## Run

```bash
make example4
```
