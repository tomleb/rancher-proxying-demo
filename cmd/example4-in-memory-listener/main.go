package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
)

const responseBody = "Hello from in-memory listener!"

func main() {
	listener := newInMemoryListener("example4")

	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, responseBody)
		}),
	}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- server.Serve(listener)
	}()

	transport := &http.Transport{
		DialContext:       listener.DialContext,
		DisableKeepAlives: true,
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{Transport: transport}

	resp, err := client.Get("http://definitely-not-a-real-host.invalid/hello")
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

	if body != responseBody {
		log.Fatalf("unexpected body: got %q, want %q", body, responseBody)
	}

	if err := server.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("closing server failed: %v", err)
	}

	if err := <-serveDone; err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server exited with error: %v", err)
	}

	fmt.Println("in-memory listener + dial OK")
}

type inMemoryListener struct {
	addr      net.Addr
	incoming  chan net.Conn
	closed    chan struct{}
	closeOnce sync.Once
}

func newInMemoryListener(name string) *inMemoryListener {
	return &inMemoryListener{
		addr:     memoryAddr{name: name},
		incoming: make(chan net.Conn),
		closed:   make(chan struct{}),
	}
}

func (l *inMemoryListener) Accept() (net.Conn, error) {
	select {
	case <-l.closed:
		return nil, net.ErrClosed
	case conn := <-l.incoming:
		if conn == nil {
			return nil, net.ErrClosed
		}
		return conn, nil
	}
}

func (l *inMemoryListener) Close() error {
	l.closeOnce.Do(func() {
		close(l.closed)
	})
	return nil
}

func (l *inMemoryListener) Addr() net.Addr {
	return l.addr
}

func (l *inMemoryListener) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	clientConn, serverConn := net.Pipe()

	select {
	case <-ctx.Done():
		_ = clientConn.Close()
		_ = serverConn.Close()
		return nil, ctx.Err()
	case <-l.closed:
		_ = clientConn.Close()
		_ = serverConn.Close()
		return nil, net.ErrClosed
	case l.incoming <- serverConn:
		return clientConn, nil
	}
}

type memoryAddr struct {
	name string
}

func (a memoryAddr) Network() string {
	return "in-memory"
}

func (a memoryAddr) String() string {
	return a.name
}

var _ net.Listener = (*inMemoryListener)(nil)
