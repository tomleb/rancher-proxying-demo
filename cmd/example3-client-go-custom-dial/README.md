# Example 3: `client-go` Pod List with `WrapTransport`

This example uses Kubernetes `client-go` to list Pods, but the API response is
fully hardcoded and delivered through a custom `net.Conn`.

## What this demonstrates

- `rest.Config.WrapTransport` lets you intercept and modify the HTTP transport
  used by `client-go`.
- You can inject a custom `DialContext` there, just like with plain
  `net/http`.
- Higher-level clients (`client-go`) still work as long as they receive valid
  HTTP responses.

## How it works

- `rest.Config` points to a fake API host (`.invalid`).
- `WrapTransport` clones the underlying `*http.Transport` and sets
  `DialContext = podListDialContext`.
- `podListDialContext` returns `*staticResponseConn`.
- That connection serves a raw `200 OK` HTTP response with a hardcoded JSON
  `PodList` body.
- `clientset.CoreV1().Pods("default").List(...)` parses that JSON into typed
  Kubernetes objects.

## Why this is useful

This is a practical technique for demos and tests where you want to exercise
real `client-go` code paths without talking to a real Kubernetes API server.

## Run

```bash
make example3
```
