package sync

import (
	"context"
	"io"
	"os"
)

// TransferService handles serving block data to requesting peers
// and fetching blocks from remote peers. Works over gRPC streams.
type TransferService struct {
	stateDB *StateDB
	// TODO: add gRPC server/client fields after proto generation
}

// NewTransferService creates a transfer service.
func NewTransferService(stateDB *StateDB) *TransferService {
	return &TransferService{
		stateDB: stateDB,
	}
}

// ServeBlock reads a block from a local file and returns it.
// Called when a peer requests a specific block from us.
func (t *TransferService) ServeBlock(ctx context.Context, filePath string, blockOffset int64, blockSize int) ([]byte, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buf := make([]byte, blockSize)
	n, err := f.ReadAt(buf, blockOffset)
	if err != nil && err != io.EOF {
		return nil, err
	}

	return buf[:n], nil
}

// FetchBlock requests a specific block from a remote peer.
// Uses gRPC streaming for efficient transfer.
func (t *TransferService) FetchBlock(ctx context.Context, peerAddr string, filePath string, blockOffset int64, blockSize int) ([]byte, error) {
	// TODO: implement gRPC client call
	// - Dial peer with mTLS
	// - Call SyncService.FetchBlocks RPC
	// - Receive block data
	// - Verify checksum
	panic("not implemented")
}

// StreamManifest sends a file's block manifest to a peer so they can
// determine which blocks they need.
func (t *TransferService) StreamManifest(ctx context.Context, filePath string, blockSize int) ([]DirtyBlock, error) {
	// TODO: implement
	// - Read all block checksums from stateDB for this file
	// - Return as slice of DirtyBlock (with checksums, no data)
	panic("not implemented")
}
