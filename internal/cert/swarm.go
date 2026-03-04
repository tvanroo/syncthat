// Package cert handles swarm certificate authority operations, agent certificate
// issuance, and certificate revocation. The Swarm CA is the root of trust for
// all agents in a customer swarm.
package cert

import (
	"crypto/ecdsa"
	"crypto/x509"
)

// SwarmIdentity represents a customer swarm's cryptographic identity.
// The SwarmID is deterministically derived from the CA public key,
// making it usable as a discovery token without exposing secrets.
type SwarmIdentity struct {
	// SwarmID is SHA-256(CA public key DER bytes), hex-encoded.
	// Used for rendezvous discovery and memberlist gossip key derivation.
	SwarmID string

	// CACert is the swarm's root certificate (ECDSA P-384).
	// Distributed to all agents; used to verify peer certificates via mTLS.
	CACert *x509.Certificate

	// CAKey is the CA private key. Only present on the admin CLI;
	// never included in agent installers. In high-security mode,
	// this is nil and operations go through Azure Key Vault.
	CAKey *ecdsa.PrivateKey
}

// DeriveSwarmID computes the SwarmID from a CA certificate's public key.
// SwarmID = hex(SHA-256(SubjectPublicKeyInfo DER bytes))
func DeriveSwarmID(caCert *x509.Certificate) string {
	// TODO: implement
	// - Marshal caCert.PublicKey to DER (x509.MarshalPKIXPublicKey)
	// - SHA-256 hash
	// - Hex encode
	panic("not implemented")
}

// LoadSwarmIdentity loads a swarm identity from PEM-encoded CA cert and
// optional private key files. If keyPath is empty, CAKey will be nil.
func LoadSwarmIdentity(certPath, keyPath string) (*SwarmIdentity, error) {
	// TODO: implement
	// - Read and parse PEM cert
	// - Optionally read and parse PEM key
	// - Derive SwarmID
	panic("not implemented")
}

// GossipKey derives a 32-byte AES key from the SwarmID for memberlist
// gossip encryption. All agents in the same swarm derive the same key.
func (s *SwarmIdentity) GossipKey() []byte {
	// TODO: implement HKDF-SHA256(SwarmID, salt="syncthat-gossip", info="memberlist-v1")
	panic("not implemented")
}
