package sync

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"sync"
)

// MerkleTree maintains a hash tree over the directory structure.
// Each directory's hash = SHA-256(sorted child hashes). On startup,
// walking top-down and comparing directory hashes allows skipping
// entire unchanged subtrees.
type MerkleTree struct {
	mu    sync.RWMutex
	nodes map[string]string // path → hash (hex)
}

// NewMerkleTree creates an empty merkle tree.
func NewMerkleTree() *MerkleTree {
	return &MerkleTree{
		nodes: make(map[string]string),
	}
}

// SetFileHash sets the hash for a file path.
// This triggers an upward recalculation of parent directory hashes.
func (m *MerkleTree) SetFileHash(path, hash string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nodes[path] = hash
	// TODO: walk upward recomputing parent dir hashes
}

// SetDirHash computes and stores the hash for a directory based on its children.
func (m *MerkleTree) SetDirHash(dirPath string, childPaths []string) string {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Collect child hashes, sorted for determinism.
	childHashes := make([]string, 0, len(childPaths))
	for _, cp := range childPaths {
		if h, ok := m.nodes[cp]; ok {
			childHashes = append(childHashes, h)
		}
	}
	sort.Strings(childHashes)

	// Compute directory hash.
	hasher := sha256.New()
	for _, h := range childHashes {
		hasher.Write([]byte(h))
	}
	dirHash := hex.EncodeToString(hasher.Sum(nil))
	m.nodes[dirPath] = dirHash
	return dirHash
}

// GetHash returns the stored hash for a path.
func (m *MerkleTree) GetHash(path string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	h, ok := m.nodes[path]
	return h, ok
}

// IsSubtreeChanged compares the stored hash for a directory against
// a freshly computed one. Returns true if changed or not yet tracked.
func (m *MerkleTree) IsSubtreeChanged(dirPath string) bool {
	m.mu.RLock()
	_, exists := m.nodes[dirPath]
	m.mu.RUnlock()
	// If we have no stored hash, it's new/changed.
	if !exists {
		return true
	}
	// TODO: compare stored hash against freshly computed hash from disk.
	// For now, assume changed (will be optimized when state DB is wired).
	return true
}

// Serialize exports the merkle tree for persistence to bbolt.
func (m *MerkleTree) Serialize() map[string]string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string]string, len(m.nodes))
	for k, v := range m.nodes {
		result[k] = v
	}
	return result
}

// LoadFromMap restores a merkle tree from persisted data.
func (m *MerkleTree) LoadFromMap(data map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nodes = data
}
