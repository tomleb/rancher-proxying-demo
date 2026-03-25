package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

const helloBody = "Hello, world!"

const rawHTTPResponse = "HTTP/1.1 200 OK\r\n" +
	"Content-Length: 13\r\n" +
	"Content-Type: text/plain; charset=utf-8\r\n" +
	"Connection: close\r\n" +
	"\r\n" +
	helloBody

func main() {
	transport := &http.Transport{
		DialContext: helloDialContext,
		// DisableKeepAlives ensures a connect only answers a single request
		DisableKeepAlives: true,
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{Transport: transport}

	resp, err := client.Get("http://definitely-not-a-real-host.invalid/any-path")
	if err != nil {
		log.Fatalf("GET failed: %v", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("reading response body failed: %v", err)
	}

	body := string(bodyBytes)
	fmt.Printf("status: %s\n", resp.Status)
	fmt.Printf("body:   %q\n", body)

	if body != helloBody {
		log.Fatalf("unexpected body: got %q, want %q", body, helloBody)
	}

	fmt.Println("custom dial + conn OK")
}

func helloDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return &helloConn{
		reader: bytes.NewReader([]byte(rawHTTPResponse)),
		local:  fixedAddr{network: network, address: "client"},
		remote: fixedAddr{network: network, address: address},
	}, nil
}

type helloConn struct {
	mu     sync.Mutex
	reader *bytes.Reader
	closed bool
	local  net.Addr
	remote net.Addr
}

func (c *helloConn) Read(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return 0, net.ErrClosed
	}

	return c.reader.Read(b)
}

func (c *helloConn) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return 0, net.ErrClosed
	}

	return len(b), nil
}

func (c *helloConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.closed = true
	return nil
}

func (c *helloConn) LocalAddr() net.Addr {
	return c.local
}

func (c *helloConn) RemoteAddr() net.Addr {
	return c.remote
}

func (c *helloConn) SetDeadline(t time.Time) error {
	return nil
}

func (c *helloConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (c *helloConn) SetWriteDeadline(t time.Time) error {
	return nil
}

type fixedAddr struct {
	network string
	address string
}

func (a fixedAddr) Network() string {
	return a.network
}

func (a fixedAddr) String() string {
	return a.address
}
