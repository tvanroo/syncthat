// Package config defines the YAML configuration schema for all syncthat components.
package config

import (
	"os"
	"time"

	"github.com/tvanroo/syncthat/internal/crypto"
)

// AgentConfig is the top-level configuration for a syncthat agent.
type AgentConfig struct {
	// NodeName is the unique name for this agent within the swarm.
	NodeName string `yaml:"node_name"`

	// Security configuration.
	Security SecurityConfig `yaml:"security"`

	// Rendezvous server URL for peer discovery.
	RendezvousURL string `yaml:"rendezvous_url"`

	// Listen addresses.
	GRPCListenAddr     string `yaml:"grpc_listen_addr"`      // default: "0.0.0.0:7945"
	MemberlistBindAddr string `yaml:"memberlist_bind_addr"`   // default: "0.0.0.0:7946"
	MemberlistBindPort int    `yaml:"memberlist_bind_port"`   // default: 7946

	// Datasets to sync.
	Datasets []DatasetConfig `yaml:"datasets"`

	// Sync engine tuning.
	Sync SyncConfig `yaml:"sync"`
}

// SecurityConfig defines the security mode and related settings.
type SecurityConfig struct {
	Mode crypto.SecurityMode `yaml:"mode"` // "standard" or "high-security"

	// Standard mode settings.
	LocalKeystorePath string `yaml:"local_keystore"` // e.g. /etc/syncthat/keys.enc

	// High-security mode settings.
	AzureKeyVault crypto.AzureKVConfig `yaml:"azure_keyvault"`

	// Certificate paths (embedded by installer).
	SwarmCACertPath string `yaml:"swarm_ca_cert"`
	AgentCertPath   string `yaml:"agent_cert"`
	AgentKeyPath    string `yaml:"agent_key"`
}

// DatasetConfig defines a dataset that this agent participates in.
type DatasetConfig struct {
	// ID is the unique dataset identifier within the swarm.
	ID string `yaml:"id"`

	// LocalPath is the filesystem path to sync.
	LocalPath string `yaml:"local_path"`

	// Direction: "bidirectional", "push-only", "pull-only"
	Direction string `yaml:"direction"`

	// BlockSize override in bytes (0 = auto-detect by file type).
	BlockSize int `yaml:"block_size"`

	// BandwidthLimit in bytes/sec (0 = unlimited).
	BandwidthLimit int64 `yaml:"bandwidth_limit"`
}

// SyncConfig tunes the sync engine behavior.
type SyncConfig struct {
	// ScanWorkers is the number of parallel directory walkers.
	// Default: runtime.NumCPU()
	ScanWorkers int `yaml:"scan_workers"`

	// TransferWorkers is the number of parallel block transfers per dataset.
	// Default: 4
	TransferWorkers int `yaml:"transfer_workers"`

	// DefaultBlockSize is the block size for regular files (bytes).
	// Default: 524288 (512KB)
	DefaultBlockSize int `yaml:"default_block_size"`

	// WatchDebounce is the debounce duration for fsnotify events.
	// Default: 500ms
	WatchDebounce time.Duration `yaml:"watch_debounce"`

	// StateDBPath is the path to the bbolt state database.
	// Default: /var/lib/syncthat/state.db (Linux), C:\ProgramData\syncthat\state.db (Windows)
	StateDBPath string `yaml:"state_db_path"`
}

// RendezvousConfig is the configuration for the rendezvous server.
type RendezvousConfig struct {
	ListenAddr string        `yaml:"listen_addr"` // default: "0.0.0.0:8443"
	TLSCert    string        `yaml:"tls_cert"`
	TLSKey     string        `yaml:"tls_key"`
	PeerTTL    time.Duration `yaml:"peer_ttl"` // default: 60s
}

// LoadAgentConfig reads and parses a YAML config file.
func LoadAgentConfig(path string) (*AgentConfig, error) {
	// TODO: implement
	// - Read file
	// - yaml.Unmarshal
	// - Apply defaults for zero values
	_ = os.ReadFile // suppress unused import
	panic("not implemented")
}

// LoadRendezvousConfig reads and parses the rendezvous server config.
func LoadRendezvousConfig(path string) (*RendezvousConfig, error) {
	// TODO: implement
	panic("not implemented")
}
