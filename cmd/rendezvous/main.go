// syncthat-rendezvous is the shared rendezvous server that agents use
// to discover peers in their swarm. Runs as an Azure Container App.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tvanroo/syncthat/internal/discovery"
)

var (
	version    = "dev"
	listenAddr = flag.String("listen", ":8443", "listen address")
	peerTTL    = flag.Duration("peer-ttl", 60*time.Second, "peer TTL before expiry")
)

func main() {
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Printf("syncthat-rendezvous %s starting", version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	srv := discovery.NewServer(*listenAddr, *peerTTL)

	go func() {
		sig := <-sigCh
		log.Printf("received signal %v, shutting down", sig)
		shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 10*time.Second)
		defer shutdownCancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown error: %v", err)
		}
		cancel()
	}()

	if err := srv.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}
