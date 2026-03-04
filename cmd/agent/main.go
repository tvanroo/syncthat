// syncthat-agent is the sync agent that runs on each machine.
// It connects to the swarm, watches configured datasets, and
// syncs file changes with peers using block-level delta transfers.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

var (
	version   = "dev"
	configPath = flag.String("config", "/etc/syncthat/agent.yaml", "path to agent config file")
)

func main() {
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Printf("syncthat-agent %s starting", version)

	// Set up graceful shutdown.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("received signal %v, shutting down", sig)
		cancel()
	}()

	if err := run(ctx, *configPath); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfgPath string) error {
	// TODO: implement startup sequence:
	// 1. Load config (config.LoadAgentConfig)
	// 2. Initialize KeyProvider (local or AKV based on config)
	// 3. Load swarm identity (cert.LoadSwarmIdentity)
	// 4. Open state DB (sync.OpenStateDB)
	// 5. Recover journal (sync.Journal.Recover)
	// 6. Start discovery client (discovery.NewClient → Run)
	// 7. Create swarm (swarm.New → JoinPeers callback)
	// 8. Start filesystem watcher (sync.NewWatcher → Watch)
	// 9. Run initial scan (sync.NewScanner → Scan)
	// 10. Start transfer scheduler (sync.NewScheduler → Run)
	// 11. Start gRPC server for serving blocks to peers
	// 12. Block until context cancelled
	// 13. Graceful shutdown: leave swarm, close DB, stop watcher

	_ = cfgPath
	log.Println("agent startup sequence not yet implemented")
	<-ctx.Done()
	return nil
}
