# Example 1: Custom `net.Conn` Echo

This example shows the smallest useful custom `net.Conn` implementation.

It dials a custom connection, writes `"Hello world"`, then reads the same bytes
back.

## What this demonstrates

- You can satisfy the `net.Conn` interface with your own type.
- `DialContext` does not need to open a TCP socket; it can return any
  `net.Conn` implementation.
- A connection can be a plain in-memory object.

## How it works

- `customDialContext` returns `*echoConn` directly.
- `echoConn.Write` appends bytes to an internal buffer.
- `echoConn.Read` copies bytes back from that buffer.
- `LocalAddr`/`RemoteAddr` return simple custom `net.Addr` values.
- `SetDeadline`, `SetReadDeadline`, and `SetWriteDeadline` are no-ops here to
  keep the example focused.

This is intentionally minimal and not a full network-grade connection
implementation.

## Run

```bash
make example1
```
