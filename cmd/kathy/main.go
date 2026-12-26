package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/August-Icekimo/kathy-sos/internal/api"
	"github.com/August-Icekimo/kathy-sos/internal/library"
	"github.com/August-Icekimo/kathy-sos/web"
)

func demoAddress(lanIP string) (string, error) {
	if lanIP == "" {
		return "127.0.0.1:8098", nil
	}
	ip, err := netip.ParseAddr(lanIP)
	if err != nil || !ip.Is4() || !ip.IsPrivate() {
		return "", fmt.Errorf("-lan-ip requires a private IPv4 address")
	}
	return net.JoinHostPort(ip.String(), "8098"), nil
}

func main() {
	lanIP := flag.String("lan-ip", "", "serve the demo on this private IPv4 address for device testing")
	scan := flag.Bool("scan", true, "scan configured local music sources once at startup")
	index := flag.Bool("index-only", false, "refresh local SQLite index without serving HTTP")
	force := flag.Bool("rebuild", false, "re-probe all media (requires -index-only)")
	retry := flag.Bool("retry", false, "retry offline sources in the index worker")
	flag.Parse()
	if *index {
		result, err := library.Refresh(context.Background(), ".kathy", library.Options{Force: *force, Retry: *retry})
		if result != nil {
			log.Printf("Music index: ready=%d probed=%d reused=%d missing=%d skipped=%d offline=%d", result.Ready, result.Probed, result.Reused, result.Missing, result.Skipped, result.Offline)
		}
		if err != nil {
			log.Fatal("Music index update failed. Check source access, configuration and FFprobe.")
		}
		return
	}
	if *force || *retry {
		log.Fatal("-rebuild and -retry require -index-only")
	}
	addr, err := demoAddress(*lanIP)
	if err != nil {
		log.Fatal(err)
	}
	assets, err := fs.Sub(web.Assets, "dist")
	if err != nil {
		log.Fatal(err)
	}
	srv := http.Server{Addr: addr, Handler: api.Handler(assets), ReadHeaderTimeout: 5 * time.Second}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); srv.Close() }()
	if *scan {
		done := make(chan struct{})
		go func() { defer close(done); startIndexer(ctx) }()
		defer func() {
			select {
			case <-done:
			case <-time.After(2 * time.Second):
			}
		}()
	}
	log.Printf("Kathy demo http://%s", srv.Addr)
	if err := srv.Serve(listener); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// Only the worker touches NFS. A blocked filesystem call cannot hold up
// the HTTP listener or keep the web process from shutting down.
func startIndexer(ctx context.Context) {
	cmd := exec.CommandContext(ctx, "/proc/self/exe", "-index-only", "-retry")
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if err := cmd.Run(); err != nil && ctx.Err() == nil {
		log.Print("Music index worker exited with an error.")
	}
}
