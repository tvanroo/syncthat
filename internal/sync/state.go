package sync

// StateDB is a bbolt-backed persistent store for file metadata and
// per-block checksums. Keyed by file path for O(1) lookups.
//
// Buckets:
//   "files"       → path → FileState (JSON)
//   "blocks"      → path:blockIndex → blockChecksum (hex)
//   "merkle"      → path → merkle hash (hex)
type StateDB struct {
	path string
	// db *bbolt.DB // TODO: uncomment after adding bbolt dep
}

// FileState stores the last known state of a file.
type FileState struct {
	Path        string `json:"path"`
	Inode       uint64 `json:"inode"`
	Size        int64  `json:"size"`
	ModTime     int64  `json:"mtime"`     // Unix nanoseconds
	ContentHash string `json:"content_hash"` // SHA-256 of entire file
	BlockSize   int    `json:"block_size"`
	BlockCount  int    `json:"block_count"`
}

// OpenStateDB opens or creates the state database at the given path.
func OpenStateDB(path string) (*StateDB, error) {
	// TODO: implement
	// - Open bbolt DB
	// - Create buckets if they don't exist: "files", "blocks", "merkle"
	return &StateDB{path: path}, nil
}

// GetFileState returns the stored state for a file path, or nil if not tracked.
func (s *StateDB) GetFileState(path string) (*FileState, error) {
	// TODO: implement bbolt read from "files" bucket
	panic("not implemented")
}

// PutFileState stores the state for a file path.
func (s *StateDB) PutFileState(state *FileState) error {
	// TODO: implement bbolt write to "files" bucket
	panic("not implemented")
}

// GetBlockChecksum returns the stored checksum for a specific block.
func (s *StateDB) GetBlockChecksum(filePath string, blockIndex int) (string, error) {
	// TODO: implement bbolt read from "blocks" bucket
	// Key format: "filePath:blockIndex"
	panic("not implemented")
}

// PutBlockChecksum stores the checksum for a specific block.
func (s *StateDB) PutBlockChecksum(filePath string, blockIndex int, checksum string) error {
	// TODO: implement bbolt write to "blocks" bucket
	panic("not implemented")
}

// DeleteFile removes all state and block checksums for a file path.
func (s *StateDB) DeleteFile(path string) error {
	// TODO: implement
	// - Delete from "files" bucket
	// - Delete all "blocks" entries with this path prefix
	panic("not implemented")
}

// Close closes the database.
func (s *StateDB) Close() error {
	// TODO: return s.db.Close()
	return nil
}
