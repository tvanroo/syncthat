package cert

import (
	"crypto/ecdsa"
	"crypto/x509"
)

// GenerateSwarmCA creates a new ECDSA P-384 CA certificate and private key
// for a customer swarm. The CA is self-signed with a 10-year validity.
func GenerateSwarmCA(commonName string) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	// TODO: implement
	// - Generate ECDSA P-384 key pair
	// - Create self-signed x509 certificate template:
	//   - IsCA: true, KeyUsage: CertSign | CRLSign
	//   - Subject CN = commonName (e.g. "Acme Corp Swarm CA")
	//   - 10-year NotAfter
	//   - Serial from crypto/rand
	// - Sign with own key
	panic("not implemented")
}

// IssueAgentCert creates a new agent certificate signed by the Swarm CA.
// Each agent gets a unique cert with the swarm's CA as issuer.
func IssueAgentCert(caCert *x509.Certificate, caKey *ecdsa.PrivateKey, agentName string) (certPEM, keyPEM []byte, err error) {
	// TODO: implement
	// - Generate ECDSA P-384 key pair for agent
	// - Create x509 certificate template:
	//   - IsCA: false
	//   - KeyUsage: DigitalSignature | KeyEncipherment
	//   - ExtKeyUsage: ClientAuth, ServerAuth (for mTLS both directions)
	//   - Subject CN = agentName
	//   - 1-year NotAfter
	//   - SAN: DNS = agentName
	// - Sign with CA key
	// - PEM-encode cert and key
	panic("not implemented")
}

// SavePEM writes PEM-encoded certificate and key to separate files.
func SavePEM(certPEM, keyPEM []byte, certPath, keyPath string) error {
	// TODO: implement
	// - Write cert PEM to certPath (0644)
	// - Write key PEM to keyPath (0600)
	panic("not implemented")
}
