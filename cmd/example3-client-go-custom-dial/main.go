package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

const podListBody = `{
  "kind": "PodList",
  "apiVersion": "v1",
  "metadata": {
    "resourceVersion": "1"
  },
  "items": [
    {
      "kind": "Pod",
      "apiVersion": "v1",
      "metadata": {
        "name": "api-0",
        "namespace": "default"
      },
      "status": {
        "phase": "Running"
      }
    },
    {
      "kind": "Pod",
      "apiVersion": "v1",
      "metadata": {
        "name": "worker-0",
        "namespace": "default"
      },
      "status": {
        "phase": "Pending"
      }
    }
  ]
}`

func main() {
	config := &rest.Config{
		Host:    "http://totally-fake-k8s-api.invalid",
		Timeout: 5 * time.Second,
		WrapTransport: func(rt http.RoundTripper) http.RoundTripper {
			transport, ok := rt.(*http.Transport)
			if !ok {
				return rt
			}

			clone := transport.Clone()
			clone.DialContext = podListDialContext
			clone.DisableKeepAlives = true
			return clone
		},
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		log.Fatalf("creating clientset failed: %v", err)
	}

	podList, err := clientset.CoreV1().Pods("default").List(context.Background(), metav1.ListOptions{})
	if err != nil {
		log.Fatalf("listing pods failed: %v", err)
	}

	fmt.Printf("found %d pod(s)\n", len(podList.Items))
	for _, pod := range podList.Items {
		fmt.Printf("- %s (%s)\n", pod.Name, pod.Status.Phase)
	}

	fmt.Println("client-go custom dial OK")
}

func podListDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	rawResponse := fmt.Sprintf(
		"HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",
		len(podListBody),
		podListBody,
	)

	return &staticResponseConn{
		reader: bytes.NewReader([]byte(rawResponse)),
		local:  fixedAddr{network: network, address: "client"},
		remote: fixedAddr{network: network, address: address},
	}, nil
}

type staticResponseConn struct {
	mu     sync.Mutex
	reader *bytes.Reader
	closed bool
	local  net.Addr
	remote net.Addr
}

func (c *staticResponseConn) Read(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return 0, net.ErrClosed
	}

	return c.reader.Read(b)
}

func (c *staticResponseConn) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return 0, net.ErrClosed
	}

	return len(b), nil
}

func (c *staticResponseConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.closed = true
	return nil
}

func (c *staticResponseConn) LocalAddr() net.Addr {
	return c.local
}

func (c *staticResponseConn) RemoteAddr() net.Addr {
	return c.remote
}

func (c *staticResponseConn) SetDeadline(t time.Time) error {
	return nil
}

func (c *staticResponseConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (c *staticResponseConn) SetWriteDeadline(t time.Time) error {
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

var _ net.Conn = (*staticResponseConn)(nil)
