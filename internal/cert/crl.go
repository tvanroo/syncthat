package cert

import "crypto/x509"

// CRL manages the certificate revocation list for a swarm.
// Revoked agent serials are distributed via memberlist gossip.
type CRL struct {
	// RevokedSerials tracks revoked certificate serial numbers (hex-encoded).
	RevokedSerials map[string]bool
}

// NewCRL creates an empty certificate revocation list.
func NewCRL() *CRL {
	return &CRL{
		RevokedSerials: make(map[string]bool),
	}
}

// Revoke adds a certificate serial to the revocation list.
func (c *CRL) Revoke(serial string) {
	c.RevokedSerials[serial] = true
}

// IsRevoked checks if a certificate has been revoked.
func (c *CRL) IsRevoked(cert *x509.Certificate) bool {
	return c.RevokedSerials[cert.SerialNumber.Text(16)]
}

// Encode serializes the CRL for gossip transmission.
func (c *CRL) Encode() ([]byte, error) {
	// TODO: implement JSON or protobuf encoding
	panic("not implemented")
}

// DecodeCRL deserializes a CRL received via gossip.
func DecodeCRL(data []byte) (*CRL, error) {
	// TODO: implement
	panic("not implemented")
}
