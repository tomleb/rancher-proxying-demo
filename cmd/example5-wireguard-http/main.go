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
	"net/netip"
	"os"
	"os/signal"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
)

const (
	serverTunnelIP = "10.77.0.1"
	clientTunnelIP = "10.77.0.2"
	wgListenPort   = 58120
	httpPort       = 8080
	serverEndpoint = "127.0.0.1:58120"

	serverPrivateKeyHex = "003ed5d73b55806c30de3f8a7bdab38af13539220533055e635690b8b87ad641"
	serverPublicKeyHex  = "c4c8e984c5322c8184c72265b92b250fdb63688705f504ba003c88f03393cf28"
	clientPrivateKeyHex = "087ec6e14bbed210e7215cdc73468dfa23f080a1bfb8665b2fd809bd99d28379"
	clientPublicKeyHex  = "f928d4f6c1b86c12f2562c10b07c555c5c57fd00f59e90c8d8d88767271cbf7c"
)

func main() {
	mode := flag.String("mode", "", `Role to run: "server" or "client"`)
	flag.Parse()

	switch *mode {
	case "server":
		if err := runServer(); err != nil {
			log.Fatalf("server mode failed: %v", err)
		}
	case "client":
		if err := runClient(); err != nil {
			log.Fatalf("client mode failed: %v", err)
		}
	default:
		log.Fatalf("invalid -mode %q (expected \"server\" or \"client\")", *mode)
	}
}

func runServer() error {
	tnet, wgDevice, err := newWireGuardNode(serverTunnelIP, serverConfig())
	if err != nil {
		return err
	}
	defer wgDevice.Close()

	listener, err := tnet.ListenTCP(&net.TCPAddr{IP: net.ParseIP(serverTunnelIP), Port: httpPort})
	if err != nil {
		return fmt.Errorf("creating tunnel listener failed: %w", err)
	}

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, "Hello from WireGuard over netstack!\n")
		}),
	}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- httpServer.Serve(listener)
	}()

	log.Printf("wireguard server ready")
	log.Printf("- UDP endpoint: %s", serverEndpoint)
	log.Printf("- HTTP URL inside tunnel: http://%s:%d/", serverTunnelIP, httpPort)
	log.Printf("press Ctrl+C to stop")

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	select {
	case err := <-serveDone:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serving HTTP failed: %w", err)
		}
		return nil
	case <-signalCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutting down HTTP server failed: %w", err)
		}
		err := <-serveDone
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serving HTTP failed: %w", err)
		}
		return nil
	}
}

func runClient() error {
	tnet, wgDevice, err := newWireGuardNode(clientTunnelIP, clientConfig())
	if err != nil {
		return err
	}
	defer wgDevice.Close()

	targetURL := fmt.Sprintf("http://%s:%d/", serverTunnelIP, httpPort)

	transport := &http.Transport{
		DialContext:       tnet.DialContext,
		DisableKeepAlives: true,
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}

	resp, err := client.Get(targetURL)
	if err != nil {
		return fmt.Errorf("GET %s failed: %w", targetURL, err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body failed: %w", err)
	}

	fmt.Printf("status: %s\n", resp.Status)
	fmt.Printf("body:   %q\n", string(bodyBytes))
	fmt.Println("wireguard tunnel request OK")
	return nil
}

func newWireGuardNode(localIP, ipcConfig string) (*netstack.Net, *device.Device, error) {
	localAddr, err := netip.ParseAddr(localIP)
	if err != nil {
		return nil, nil, fmt.Errorf("parsing local tunnel IP %q failed: %w", localIP, err)
	}

	tunDevice, tnet, err := netstack.CreateNetTUN([]netip.Addr{localAddr}, nil, device.DefaultMTU)
	if err != nil {
		return nil, nil, fmt.Errorf("creating netstack TUN failed: %w", err)
	}

	wgDevice := device.NewDevice(tunDevice, conn.NewDefaultBind(), device.NewLogger(device.LogLevelSilent, "example5"))
	if err := wgDevice.IpcSet(ipcConfig); err != nil {
		wgDevice.Close()
		return nil, nil, fmt.Errorf("applying wireguard config failed: %w", err)
	}
	if err := wgDevice.Up(); err != nil {
		wgDevice.Close()
		return nil, nil, fmt.Errorf("bringing wireguard device up failed: %w", err)
	}

	return tnet, wgDevice, nil
}

func serverConfig() string {
	return fmt.Sprintf(`private_key=%s
listen_port=%d
replace_peers=true
public_key=%s
allowed_ip=%s/32
`, serverPrivateKeyHex, wgListenPort, clientPublicKeyHex, clientTunnelIP)
}

func clientConfig() string {
	return fmt.Sprintf(`private_key=%s
replace_peers=true
public_key=%s
allowed_ip=%s/32
endpoint=%s
persistent_keepalive_interval=10
`, clientPrivateKeyHex, serverPublicKeyHex, serverTunnelIP, serverEndpoint)
}
