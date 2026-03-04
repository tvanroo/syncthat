// Package crypto defines the key management interface and encryption primitives.
// All cryptographic operations flow through KeyProvider, allowing transparent
// switching between local keystore (standard mode) and Azure Key Vault (high-security mode).
package crypto

import "context"

// SecurityMode determines the encryption backend.
type SecurityMode string

const (
	ModeStandard     SecurityMode = "standard"
	ModeHighSecurity SecurityMode = "high-security"
)

// KeyProvider abstracts all key management operations.
// Implementations must be safe for concurrent use.
type KeyProvider interface {
	// GetDataKey retrieves or derives a data encryption key by ID.
	// The returned key is plaintext and must not be persisted to disk.
	GetDataKey(ctx context.Context, keyID string) ([]byte, error)

	// WrapKey encrypts a plaintext key for safe storage.
	WrapKey(ctx context.Context, plaintext []byte) ([]byte, error)

	// UnwrapKey decrypts a wrapped key back to plaintext.
	UnwrapKey(ctx context.Context, ciphertext []byte) ([]byte, error)

	// Rotate triggers key rotation for the given key ID.
	Rotate(ctx context.Context, keyID string) error

	// Mode returns the security mode of this provider.
	Mode() SecurityMode
}

// EncryptBlock encrypts a data block using AES-256-GCM.
// The key must be 32 bytes. Returns nonce prepended to ciphertext.
func EncryptBlock(key, plaintext []byte) ([]byte, error) {
	// TODO: implement AES-256-GCM encryption
	// - Create AES cipher from key
	// - Create GCM wrapper
	// - Generate random nonce
	// - Seal plaintext
	// - Return nonce + ciphertext
	panic("not implemented")
}

// DecryptBlock decrypts data produced by EncryptBlock.
func DecryptBlock(key, ciphertext []byte) ([]byte, error) {
	// TODO: implement AES-256-GCM decryption
	// - Extract nonce from prefix
	// - Open ciphertext
	panic("not implemented")
}
