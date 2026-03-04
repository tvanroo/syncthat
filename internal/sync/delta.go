package sync

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Block size constants aligned with virtual disk format internals.
const (
	BlockSizeVHDX    = 2 * 1024 * 1024   // 2MB: matches VHDX payload block default
	BlockSizeVHD     = 512 * 1024         // 512KB: VHD sector bitmap granularity
	BlockSizeVMDK    = 512 * 1024         // 512KB: VMware grain size default
	BlockSizeDefault = 512 * 1024         // 512KB: general purpose
)

// DirtyBlock represents a block within a file that has changed.
type DirtyBlock struct {
	FilePath    string
	BlockIndex  int
	BlockOffset int64
	BlockSize   int
	Checksum    string // SHA-256 hex
}

// DeltaEngine computes block-level diffs for files by comparing per-block
// checksums against stored state. Only blocks with changed checksums are
// marked dirty and queued for transfer.
type DeltaEngine struct {
	stateDB  *StateDB
	defaults int // default block size for regular files
}

// NewDeltaEngine creates a delta engine backed by the given state DB.
func NewDeltaEngine(stateDB *StateDB, defaultBlockSize int) *DeltaEngine {
	if defaultBlockSize <= 0 {
		defaultBlockSize = BlockSizeDefault
	}
	return &DeltaEngine{
		stateDB:  stateDB,
		defaults: defaultBlockSize,
	}
}

// BlockSizeForFile returns the appropriate block size based on file extension.
func BlockSizeForFile(path string, overrideSize int) int {
	if overrideSize > 0 {
		return overrideSize
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".vhdx":
		return BlockSizeVHDX
	case ".vhd":
		return BlockSizeVHD
	case ".vmdk":
		return BlockSizeVMDK
	default:
		return BlockSizeDefault
	}
}

// ComputeDirtyBlocks reads a file block-by-block, hashes each block,
// and compares against stored checksums. Returns only the blocks that
// have changed.
func (d *DeltaEngine) ComputeDirtyBlocks(filePath string, blockSize int) ([]DirtyBlock, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}

	var dirty []DirtyBlock
	buf := make([]byte, blockSize)
	blockIndex := 0
	offset := int64(0)

	for offset < info.Size() {
		n, err := io.ReadFull(f, buf)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return nil, err
		}
		if n == 0 {
			break
		}

		// Compute block checksum.
		hash := sha256.Sum256(buf[:n])
		checksum := hex.EncodeToString(hash[:])

		// Compare against stored checksum.
		storedChecksum, stateErr := d.stateDB.GetBlockChecksum(filePath, blockIndex)
		if stateErr != nil || storedChecksum != checksum {
			dirty = append(dirty, DirtyBlock{
				FilePath:    filePath,
				BlockIndex:  blockIndex,
				BlockOffset: offset,
				BlockSize:   n,
				Checksum:    checksum,
			})
		}

		// Update stored checksum.
		_ = d.stateDB.PutBlockChecksum(filePath, blockIndex, checksum)

		blockIndex++
		offset += int64(n)
	}

	return dirty, nil
}

// ApplyBlock writes a received block to the correct offset in the local file.
// Creates the file if it doesn't exist. Only the specified byte range is written;
// the rest of the file is untouched.
func ApplyBlock(filePath string, blockOffset int64, data []byte) error {
	f, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteAt(data, blockOffset)
	return err
}
