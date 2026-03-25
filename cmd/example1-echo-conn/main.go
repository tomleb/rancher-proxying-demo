package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"
)

func main() {
	// Note that network and address doesn't matter here
	conn, err := customDialContext(context.Background(), "echo", "example1")
	if err != nil {
		log.Fatalf("dial failed: %v", err)
	}
	defer conn.Close()

	msg := "Hello world"
	if _, err := conn.Write([]byte(msg)); err != nil {
		log.Fatalf("write failed: %v", err)
	}

	buf := make([]byte, len(msg))
	n, err := conn.Read(buf)
	if err != nil {
		log.Fatalf("read failed: %v", err)
	}

	received := string(buf[:n])
	fmt.Printf("sent:     %q\n", msg)
	fmt.Printf("received: %q\n", received)

	if received != msg {
		log.Fatalf("unexpected response: got %q, want %q", received, msg)
	}

	fmt.Println("echo OK")
}

func customDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return &echoConn{
		local:  echoAddr{network: network, address: "local"},
		remote: echoAddr{network: network, address: address},
	}, nil
}

type echoConn struct {
	mu     sync.Mutex
	data   []byte
	closed bool
	local  net.Addr
	remote net.Addr
}

func (c *echoConn) Read(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.data) == 0 {
		if c.closed {
			return 0, net.ErrClosed
		}
		return 0, io.EOF
	}

	n := copy(b, c.data)
	c.data = c.data[n:]
	return n, nil
}

func (c *echoConn) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return 0, net.ErrClosed
	}

	c.data = append(c.data, b...)
	return len(b), nil
}

func (c *echoConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.closed = true
	return nil
}

func (c *echoConn) LocalAddr() net.Addr {
	return c.local
}

func (c *echoConn) RemoteAddr() net.Addr {
	return c.remote
}

func (c *echoConn) SetDeadline(t time.Time) error {
	return nil
}

func (c *echoConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (c *echoConn) SetWriteDeadline(t time.Time) error {
	return nil
}

type echoAddr struct {
	network string
	address string
}

func (a echoAddr) Network() string {
	return a.network
}

func (a echoAddr) String() string {
	return a.address
}
