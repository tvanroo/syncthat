package sync

// Journal is a write-ahead log for in-progress transfers.
// On crash, replay the journal to resume partial transfers
// instead of restarting from scratch.
type Journal struct {
	path string
	// db *bbolt.DB // shares the state DB or separate file
}

// JournalEntry records a pending block transfer operation.
type JournalEntry struct {
	ID          string `json:"id"`           // unique operation ID
	FilePath    string `json:"file_path"`
	BlockOffset int64  `json:"block_offset"`
	BlockSize   int    `json:"block_size"`
	BlockHash   string `json:"block_hash"`
	SourcePeer  string `json:"source_peer"`
	Status      string `json:"status"` // "pending", "in-progress", "complete"
}

// OpenJournal opens or creates the WAL journal.
func OpenJournal(path string) (*Journal, error) {
	// TODO: implement
	return &Journal{path: path}, nil
}

// Begin records a new transfer operation in the journal.
func (j *Journal) Begin(entry *JournalEntry) error {
	// TODO: write entry to bbolt with status "pending"
	panic("not implemented")
}

// MarkInProgress updates the entry status to "in-progress".
func (j *Journal) MarkInProgress(id string) error {
	// TODO: update status in bbolt
	panic("not implemented")
}

// Complete marks the entry as done and removes it from the journal.
func (j *Journal) Complete(id string) error {
	// TODO: delete from bbolt
	panic("not implemented")
}

// Recover returns all incomplete entries for replay on startup.
func (j *Journal) Recover() ([]*JournalEntry, error) {
	// TODO: scan bbolt for entries with status != "complete"
	panic("not implemented")
}

// Close closes the journal.
func (j *Journal) Close() error {
	return nil
}
