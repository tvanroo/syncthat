package crypto

import (
	"context"
	"sync"
)

// LocalKeyProvider manages keys using a PBKDF2-derived master key
// and an encrypted local keystore file. Used in standard security mode.
type LocalKeyProvider struct {
	mu           sync.RWMutex
	keystorePath string
	masterKey    []byte // derived from passphrase via PBKDF2, held in memory only
	keys         map[string][]byte
}

// NewLocalKeyProvider creates a provider backed by an encrypted file.
// passphrase is used to derive the master key via PBKDF2-SHA256.
func NewLocalKeyProvider(keystorePath, passphrase string) (*LocalKeyProvider, error) {
	// TODO: implement
	// - Derive master key from passphrase using PBKDF2 (SHA-256, 600k iterations)
	// - If keystore file exists, decrypt and load keys
	// - If not, create empty keystore
	panic("not implemented")
}

func (p *LocalKeyProvider) GetDataKey(ctx context.Context, keyID string) ([]byte, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	// TODO: look up keyID in p.keys; if missing, derive via HKDF-SHA256 from master key
	panic("not implemented")
}

func (p *LocalKeyProvider) WrapKey(ctx context.Context, plaintext []byte) ([]byte, error) {
	// TODO: encrypt plaintext with master key using AES-256-GCM
	panic("not implemented")
}

func (p *LocalKeyProvider) UnwrapKey(ctx context.Context, ciphertext []byte) ([]byte, error) {
	// TODO: decrypt with master key
	panic("not implemented")
}

func (p *LocalKeyProvider) Rotate(ctx context.Context, keyID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	// TODO: generate new key, re-encrypt keystore, persist
	panic("not implemented")
}

func (p *LocalKeyProvider) Mode() SecurityMode {
	return ModeStandard
}
