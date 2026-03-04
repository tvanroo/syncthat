package crypto

import (
	"context"
)

// AzureKVKeyProvider manages keys via Azure Key Vault.
// Used in high-security mode. Supports managed identity, workload identity,
// and service principal authentication.
type AzureKVKeyProvider struct {
	vaultURL string
	keyName  string
	// TODO: add Azure SDK client fields
	// - azkeys.Client for key operations
	// - azidentity credential chain
}

// AzureKVConfig holds the configuration for Azure Key Vault integration.
type AzureKVConfig struct {
	VaultURL string `yaml:"vault_url"`
	KeyName  string `yaml:"key_name"`
	CertName string `yaml:"cert_name"`
	AuthMode string `yaml:"auth"` // managed-identity, workload-identity, service-principal
}

// NewAzureKVKeyProvider creates a provider backed by Azure Key Vault.
// Auth chain: Managed Identity → Workload Identity → Service Principal (cert) → Service Principal (secret)
func NewAzureKVKeyProvider(cfg AzureKVConfig) (*AzureKVKeyProvider, error) {
	// TODO: implement
	// - Create DefaultAzureCredential (follows auth chain automatically)
	// - Create azkeys.Client with vault URL
	// - Verify connectivity by fetching key metadata
	panic("not implemented")
}

func (p *AzureKVKeyProvider) GetDataKey(ctx context.Context, keyID string) ([]byte, error) {
	// TODO: derive local data key via HKDF-SHA384 using AKV-unwrapped master key
	panic("not implemented")
}

func (p *AzureKVKeyProvider) WrapKey(ctx context.Context, plaintext []byte) ([]byte, error) {
	// TODO: call AKV wrapKey API (RSA-OAEP-256 or AES-KW)
	panic("not implemented")
}

func (p *AzureKVKeyProvider) UnwrapKey(ctx context.Context, ciphertext []byte) ([]byte, error) {
	// TODO: call AKV unwrapKey API
	panic("not implemented")
}

func (p *AzureKVKeyProvider) Rotate(ctx context.Context, keyID string) error {
	// TODO: create new key version in AKV, re-wrap existing data keys
	panic("not implemented")
}

func (p *AzureKVKeyProvider) Mode() SecurityMode {
	return ModeHighSecurity
}
