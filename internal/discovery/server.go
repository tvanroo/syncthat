package discovery

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"
)

// Server is the rendezvous HTTP server. It maintains an in-memory map of
// swarm peers with TTL-based expiration. No authentication required —
// the swarm_id is not secret, and mTLS handles trust at connection time.
type Server struct {
	mu      sync.RWMutex
	peers   map[string][]peerEntry // swarmID → entries
	peerTTL time.Duration
	srv     *http.Server
}

type peerEntry struct {
	info    PeerInfo
	expires time.Time
}

// NewServer creates a rendezvous server with the given peer TTL.
func NewServer(listenAddr string, peerTTL time.Duration) *Server {
	s := &Server{
		peers:   make(map[string][]peerEntry),
		peerTTL: peerTTL,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", s.handleRegister)
	mux.HandleFunc("GET /peers", s.handlePeers)
	mux.HandleFunc("GET /health", s.handleHealth)

	s.srv = &http.Server{
		Addr:    listenAddr,
		Handler: mux,
	}

	return s
}

// Start begins serving and starts the TTL reaper goroutine.
func (s *Server) Start() error {
	go s.reapExpired()
	log.Printf("rendezvous server listening on %s", s.srv.Addr)
	return s.srv.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	// - Decode PeerRegistration from JSON body
	// - Upsert into s.peers[reg.SwarmID] with TTL
	// - Respond 200 OK
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func (s *Server) handlePeers(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	// - Read swarm_id from query param
	// - Look up non-expired peers
	// - Respond with PeerListResponse JSON
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) reapExpired() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for swarmID, entries := range s.peers {
			alive := entries[:0]
			for _, e := range entries {
				if now.Before(e.expires) {
					alive = append(alive, e)
				}
			}
			if len(alive) == 0 {
				delete(s.peers, swarmID)
			} else {
				s.peers[swarmID] = alive
			}
		}
		s.mu.Unlock()
	}
}
