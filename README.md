# Rancher Proxying Demo

This repository contains small Go examples used in a presentation about
`remotedialer` and tunnels in Rancher.

The goal is to show, step by step, how `net.Conn`, `net.Listener`, custom
dialers, and tunnel-backed transports can be composed to carry HTTP and API
traffic without relying on ordinary socket dialing behavior.

## Examples

- `example1` (`cmd/example1-echo-conn`): minimal custom `net.Conn` that echoes
  written bytes back to the reader.
- `example2` (`cmd/example2-http-custom-dial`): `net/http` client using a
  custom dialer + custom `net.Conn` to always return a hardcoded HTTP response.
- `example3` (`cmd/example3-client-go-custom-dial`): Kubernetes `client-go`
  Pod listing with `rest.Config.WrapTransport` injecting a custom dialer and
  hardcoded API response.
- `example4` (`cmd/example4-in-memory-listener`): fully in-memory custom
  `net.Listener` (via `net.Pipe`) serving real HTTP requests.
- `example5` (`cmd/example5-wireguard-http`): WireGuard-backed tunnel between
  client and server, with HTTP served and consumed over the tunnel.

## Running

Use `make exampleN` for examples 1-4:

```bash
make example1
make example2
make example3
make example4
```

For example 5, run server and client separately:

```bash
go run ./cmd/example5-wireguard-http -mode server
go run ./cmd/example5-wireguard-http -mode client
```
