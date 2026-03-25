# Example 5: WireGuard Tunnel with In-Memory TCP Stack

This example uses `wireguard-go` and `netstack` to create a small encrypted
tunnel between two peers in userspace.

- In `server` mode, it brings up a WireGuard peer and starts an HTTP server
  listening on a tunnel IP.
- In `client` mode, it brings up the matching peer and performs an HTTP request
  through the WireGuard tunnel.

## Why this example matters

This demonstrates that once a tunnel is established, normal Go networking code
(`http.Server`, `http.Client`, `net.Listener`, `DialContext`) can run on top of
it with very little special handling.

It is intentionally simple for demo purposes:

- static peer keys baked into the example
- static endpoint (`127.0.0.1:58120`)
- static tunnel IPs (`10.77.0.1` and `10.77.0.2`)

## Run

Start server in one terminal:

```bash
go run ./cmd/example5-wireguard-http -mode server
```

Run client in another terminal:

```bash
go run ./cmd/example5-wireguard-http -mode client
```
