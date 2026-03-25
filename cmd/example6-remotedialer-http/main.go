package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/rancher/remotedialer"
)

const (
	tunnelID               = "demo-tunnel"
	remotedialerListenAddr = "127.0.0.1:18123"
	remotedialerConnectURL = "ws://127.0.0.1:18123/connect"

	backendServiceAddr = "in-memory-backend:80"
	backendURL         = "http://in-memory-backend/"
)

func main() {
	mode := flag.String("mode", "", `Role to run: "server" or "client"`)
	flag.Parse()

	switch *mode {
	case "server":
		if err := runServerMode(); err != nil {
			log.Fatalf("server mode failed: %v", err)
		}
	case "client":
		if err := runClientMode(); err != nil {
			log.Fatalf("client mode failed: %v", err)
		}
	default:
		log.Fatalf("invalid -mode %q (expected \"server\" or \"client\")", *mode)
	}
}

func runServerMode() error {
	listener := newPipeListener("example6-in-memory-backend")

	backendServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, "Hello from remotedialer target server!\n")
		}),
	}

	backendDone := make(chan error, 1)
	go func() {
		backendDone <- backendServer.Serve(listener)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = backendServer.Shutdown(shutdownCtx)
		_ = listener.Close()
	}()

	log.Printf("target HTTP server listening on custom in-memory listener")
	log.Printf("allowed tunneled dial target: %s", backendServiceAddr)
	log.Printf("remotedialer client connecting to %s", remotedialerConnectURL)

	headers := http.Header{"X-Tunnel-ID": []string{tunnelID}}
	allowDial := func(proto, address string) bool {
		return proto == "tcp" && address == backendServiceAddr
	}
	localDialer := func(ctx context.Context, network, address string) (net.Conn, error) {
		if network != "tcp" || address != backendServiceAddr {
			return nil, fmt.Errorf("unexpected dial target %s/%s", network, address)
		}
		return listener.DialContext(ctx, network, address)
	}
	onConnect := func(ctx context.Context, _ *remotedialer.Session) error {
		log.Printf("remotedialer tunnel established: id=%q", remotedialer.ValueFromContext(ctx))
		return nil
	}

	connectDone := make(chan error, 1)
	go func() {
		connectDone <- runClientConnectLoop(ctx, headers, allowDial, localDialer, onConnect)
	}()

	for {
		select {
		case backendErr := <-backendDone:
			if backendErr != nil && !errors.Is(backendErr, http.ErrServerClosed) {
				return fmt.Errorf("target HTTP server failed: %w", backendErr)
			}
			return nil
		case connectErr := <-connectDone:
			if connectErr != nil {
				return fmt.Errorf("remotedialer client failed: %w", connectErr)
			}
			return nil
		}
	}
}

func runClientConnectLoop(
	ctx context.Context,
	headers http.Header,
	auth remotedialer.ConnectAuthorizer,
	localDialer remotedialer.Dialer,
	onConnect func(context.Context, *remotedialer.Session) error,
) error {
	for {
		err := remotedialer.ConnectToProxyWithDialer(ctx, remotedialerConnectURL, headers, auth, nil, localDialer, onConnect)
		if err == nil || errors.Is(err, context.Canceled) {
			return nil
		}

		log.Printf("remotedialer connect failed, retrying: %v", err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(1 * time.Second):
		}
	}
}

func runClientMode() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	authorizer := func(req *http.Request) (string, bool, error) {
		id := req.Header.Get("x-tunnel-id")
		return id, id != "", nil
	}

	rdServer := remotedialer.New(authorizer, remotedialer.DefaultErrorWriter)
	mux := http.NewServeMux()
	mux.Handle("/connect", rdServer)

	httpServer := &http.Server{
		Addr:    remotedialerListenAddr,
		Handler: mux,
	}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- httpServer.ListenAndServe()
	}()

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		err := <-serveDone
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("remotedialer server shutdown error: %v", err)
		}
	}()

	log.Printf("remotedialer server listening on %s", remotedialerListenAddr)
	log.Printf("waiting for tunnel %q to connect", tunnelID)
	log.Printf("will keep retrying until tunnel is ready")

	if err := waitForTunnel(ctx, rdServer, tunnelID); err != nil {
		return err
	}

	client := &http.Client{
		Transport: &http.Transport{
			DialContext:       rdServer.Dialer(tunnelID),
			DisableKeepAlives: true,
		},
		Timeout: 5 * time.Second,
	}

	for {
		resp, err := client.Get(backendURL)
		if err != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(1 * time.Second):
				log.Printf("request failed, retrying: %v", err)
				continue
			}
		}

		bodyBytes, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(1 * time.Second):
				log.Printf("reading response failed, retrying: %v", readErr)
				continue
			}
		}

		fmt.Printf("status: %s\n", resp.Status)
		fmt.Printf("body:   %q\n", string(bodyBytes))
		fmt.Println("remotedialer tunnel request OK")
		return nil
	}
}

func waitForTunnel(ctx context.Context, server *remotedialer.Server, id string) error {
	for {
		if server.HasSession(id) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

type pipeListener struct {
	addr      net.Addr
	incoming  chan net.Conn
	closed    chan struct{}
	closeOnce sync.Once
}

func newPipeListener(name string) *pipeListener {
	return &pipeListener{
		addr:     pipeAddr{name: name},
		incoming: make(chan net.Conn),
		closed:   make(chan struct{}),
	}
}

func (l *pipeListener) Accept() (net.Conn, error) {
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

func (l *pipeListener) Close() error {
	l.closeOnce.Do(func() {
		close(l.closed)
	})
	return nil
}

func (l *pipeListener) Addr() net.Addr {
	return l.addr
}

func (l *pipeListener) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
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

type pipeAddr struct {
	name string
}

func (a pipeAddr) Network() string {
	return "pipe"
}

func (a pipeAddr) String() string {
	return a.name
}
