// Package swarm manages the P2P mesh of agents within a customer swarm.
// It uses HashiCorp memberlist for gossip-based cluster membership and
// gRPC + mTLS for data transfer between peers.
package swarm

import (
	"crypto/tls"
	"log"
	"sync"

	"github.com/tvanroo/syncthat/internal/cert"
	"github.com/tvanroo/syncthat/internal/discovery"
)

// Swarm represents the local agent's view of the swarm mesh.
type Swarm struct {
	mu       sync.RWMutex
	identity *cert.SwarmIdentity
	// memberlist *memberlist.Memberlist // TODO: uncomment after go mod tidy
	tlsConfig *tls.Config
	delegate  *Delegate
	peers     map[string]*Peer // nodeName → peer
}

// Peer represents a connected peer agent.
type Peer struct {
	NodeName string
	Addr     string
	Port     int
	// grpcConn *grpc.ClientConn // TODO: uncomment after adding grpc dep
}

// Config holds the swarm configuration.
type Config struct {
	NodeName   string
	BindAddr   string
	BindPort   int
	Identity   *cert.SwarmIdentity
	TLSConfig  *tls.Config
}

// New creates a new swarm instance with encrypted gossip.
func New(cfg Config) (*Swarm, error) {
	s := &Swarm{
		identity: cfg.Identity,
		peers:    make(map[string]*Peer),
	}

	s.delegate = NewDelegate(s)

	// TODO: implement memberlist setup
	// mlCfg := memberlist.DefaultWANConfig()
	// mlCfg.Name = cfg.NodeName
	// mlCfg.BindAddr = cfg.BindAddr
	// mlCfg.BindPort = cfg.BindPort
	// mlCfg.SecretKey = cfg.Identity.GossipKey()  // AES-256 from SwarmID
	// mlCfg.GossipVerifyIncoming = true
	// mlCfg.GossipVerifyOutgoing = true
	// mlCfg.Delegate = s.delegate
	// mlCfg.Events = s.delegate
	//
	// list, err := memberlist.Create(mlCfg)
	// s.memberlist = list

	log.Printf("swarm initialized: node=%s swarm_id=%s", cfg.NodeName, cfg.Identity.SwarmID)
	return s, nil
}

// JoinPeers connects to discovered peers from the rendezvous server.
// Called by the discovery client when the peer list updates.
func (s *Swarm) JoinPeers(peers []discovery.PeerInfo) error {
	// TODO: implement
	// - Build list of peer addresses from PeerInfo
	// - Call s.memberlist.Join(addrs)
	// - Log results
	_ = peers
	panic("not implemented")
}

// Members returns the current list of swarm members.
func (s *Swarm) Members() []*Peer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Peer, 0, len(s.peers))
	for _, p := range s.peers {
		result = append(result, p)
	}
	return result
}

// Shutdown gracefully leaves the swarm.
func (s *Swarm) Shutdown() error {
	// TODO: s.memberlist.Leave(5 * time.Second)
	// TODO: s.memberlist.Shutdown()
	// TODO: close all gRPC connections
	return nil
}
