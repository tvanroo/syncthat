// Package sync implements the file synchronization engine including change
// detection, block-level delta transfers, and multi-peer scheduling.
package sync

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// FileEvent represents a detected file change ready for processing.
type FileEvent struct {
	Path    string
	Size    int64
	ModTime int64 // Unix nanoseconds
	IsDir   bool
	Deleted bool
}

// Scanner performs parallel directory walks, streaming discovered files
// to the output channel immediately so transfers can begin before the
// scan completes.
type Scanner struct {
	workers    int
	stateDB    *StateDB
	merkleTree *MerkleTree
}

// NewScanner creates a scanner with the given number of workers.
// If workers is 0, defaults to runtime.NumCPU().
func NewScanner(workers int, stateDB *StateDB, merkle *MerkleTree) *Scanner {
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	return &Scanner{
		workers:    workers,
		stateDB:    stateDB,
		merkleTree: merkle,
	}
}

// Scan walks the given root directory in parallel, comparing against stored
// state to emit only changed files. Results are streamed to the output channel.
// The channel is closed when the scan completes.
func (s *Scanner) Scan(ctx context.Context, root string) (<-chan FileEvent, error) {
	out := make(chan FileEvent, 1000)
	dirs := make(chan string, 1000)

	// Seed with root directory.
	dirs <- root

	var wg sync.WaitGroup
	var dirsWg sync.WaitGroup
	dirsWg.Add(1)

	// Start worker pool.
	for i := 0; i < s.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for dir := range dirs {
				s.scanDir(ctx, dir, dirs, out, &dirsWg)
			}
		}()
	}

	// Close dirs channel when all directories are processed.
	go func() {
		dirsWg.Wait()
		close(dirs)
	}()

	// Close output when all workers finish.
	go func() {
		wg.Wait()
		close(out)
	}()

	return out, nil
}

func (s *Scanner) scanDir(ctx context.Context, dir string, dirs chan<- string, out chan<- FileEvent, dirsWg *sync.WaitGroup) {
	defer dirsWg.Done()

	// Check if this subtree's merkle hash has changed.
	// If unchanged, skip the entire subtree.
	if s.merkleTree != nil {
		if !s.merkleTree.IsSubtreeChanged(dir) {
			return
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return // log and continue
	}

	for _, entry := range entries {
		select {
		case <-ctx.Done():
			return
		default:
		}

		path := filepath.Join(dir, entry.Name())

		if entry.IsDir() {
			dirsWg.Add(1)
			dirs <- path
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Quick check: compare mtime + size against stored state.
		// Only emit if changed (avoids expensive hashing for unchanged files).
		if s.stateDB != nil && !s.isFileChanged(path, info) {
			continue
		}

		out <- FileEvent{
			Path:    path,
			Size:    info.Size(),
			ModTime: info.ModTime().UnixNano(),
			IsDir:   false,
		}
	}
}

func (s *Scanner) isFileChanged(path string, info fs.FileInfo) bool {
	// TODO: implement
	// - Look up path in stateDB
	// - Compare mtime and size
	// - Return true if changed or not found
	_ = path
	_ = info
	return true // assume changed until state DB is implemented
}
