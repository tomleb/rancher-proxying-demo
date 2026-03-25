# Example 6: Remotedialer Tunnel (Reversed Roles)

This example mirrors example 5's outcome (HTTP over a tunnel), but uses
`github.com/rancher/remotedialer` instead of `wireguard-go`.

The roles are intentionally reversed:

- `-mode client` runs the **remotedialer server** and initiates the HTTP
  request.
- `-mode server` runs the **remotedialer client** and hosts the target HTTP
  server.

## Flow

```mermaid
flowchart LR
    A[client\nmode=client\nremotedialer server] -->|HTTP over tunnel| B[remotedialer server]
    B -->|dial via tunnel session| C[remotedialer client\nmode=server]
    C -->|local dial via custom net.Listener| D[target HTTP server\nin-memory via net.Pipe]
```

Concretely:

1. `client` starts a remotedialer server on `127.0.0.1:18123` (`/connect`).
2. `server` dials `ws://127.0.0.1:18123/connect` as remotedialer client.
3. `client` gets a `DialContext` from `server.Dialer("demo-tunnel")`.
4. `client` does `GET http://in-memory-backend/` through that dialer.
5. `server` side remotedialer client dials a custom in-memory `net.Listener`
   (implemented with `net.Pipe`) and returns the response.

## Run

Start the remotedialer server side first:

```bash
make example6-client
```

Then start the remotedialer client / target server side:

```bash
make example6-server
```
