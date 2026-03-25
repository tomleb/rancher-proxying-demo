# Example 2: `net/http` with Custom Dial + Custom `net.Conn`

This example uses the standard `net/http` client, but replaces real network
dialing with a custom dial function.

The custom connection always returns an HTTP response whose body is
`"Hello, world!"`.

## What this demonstrates

- `http.Transport.DialContext` is the seam where you can replace socket
  creation.
- The URL host can be fake (`.invalid`) because no real DNS lookup or TCP
  connection is needed.
- `net/http` only needs something that behaves like a `net.Conn`.

## How it works

- `helloDialContext` returns `*helloConn`.
- `helloConn.Read` reads from a `bytes.Reader` that contains a full raw HTTP
  response (`HTTP/1.1 200 OK`, headers, body).
- `helloConn.Write` accepts request bytes and discards them.
- Keep-alives are disabled because each connection serves exactly one hardcoded
  response.

## Why this is useful

This pattern is a great way to learn, test, or prototype behavior around HTTP
clients without running real servers.

## Run

```bash
make example2
```
