// Package discovery implements the rendezvous protocol for peer discovery.
// Agents register with the rendezvous server using their SwarmID and advertised
// address. The server maintains a TTL-based peer list per swarm.
package discovery

import "time"

// PeerRegistration is sent by an agent to register itself with the rendezvous server.
type PeerRegistration struct {
	SwarmID             string `json:"swarm_id"`
	Addr                string `json:"addr"`
	Port                int    `json:"port"`
	AgentCertFingerprint string `json:"agent_cert_fingerprint"`
	NodeName            string `json:"node_name"`
}

// PeerInfo is a single peer entry returned by the rendezvous server.
type PeerInfo struct {
	Addr                string    `json:"addr"`
	Port                int       `json:"port"`
	NodeName            string    `json:"node_name"`
	AgentCertFingerprint string   `json:"agent_cert_fingerprint"`
	LastSeen            time.Time `json:"last_seen"`
}

// PeerListResponse is the response to a GET /peers request.
type PeerListResponse struct {
	SwarmID string     `json:"swarm_id"`
	Peers   []PeerInfo `json:"peers"`
}
