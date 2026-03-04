package sync

import (
	"context"
	"log"
	"sync"
	"time"
)

// TransferRequest represents a block that needs to be fetched from peers.
type TransferRequest struct {
	Block       DirtyBlock
	DatasetID   string
	Priority    int   // lower = higher priority (small files get 0)
	EnqueuedAt  time.Time
}

// PeerStats tracks latency and load for peer selection.
type PeerStats struct {
	NodeName       string
	AvgLatencyMs   float64
	ActiveTransfers int
	BandwidthBps   int64 // estimated available bandwidth
}

// Scheduler manages the transfer queue and assigns blocks to peers
// using a BitTorrent-style parallel fetching strategy.
type Scheduler struct {
	mu              sync.Mutex
	queue           []*TransferRequest
	workers         int
	bandwidthLimit  int64 // bytes per second, 0 = unlimited
	peerStatsFunc   func() map[string]*PeerStats // callback to get peer stats
	fetchFunc       func(ctx context.Context, peerName string, req *TransferRequest) ([]byte, error)
}

// NewScheduler creates a transfer scheduler.
func NewScheduler(workers int, bandwidthLimit int64) *Scheduler {
	if workers <= 0 {
		workers = 4
	}
	return &Scheduler{
		workers:        workers,
		bandwidthLimit: bandwidthLimit,
	}
}

// SetPeerStatsFunc sets the callback for retrieving current peer stats.
func (s *Scheduler) SetPeerStatsFunc(fn func() map[string]*PeerStats) {
	s.peerStatsFunc = fn
}

// SetFetchFunc sets the callback for fetching a block from a peer.
func (s *Scheduler) SetFetchFunc(fn func(ctx context.Context, peerName string, req *TransferRequest) ([]byte, error)) {
	s.fetchFunc = fn
}

// Enqueue adds blocks to the transfer queue.
// Small files (< 1 block) are given higher priority.
func (s *Scheduler) Enqueue(datasetID string, blocks []DirtyBlock) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range blocks {
		priority := 1 // normal
		if b.BlockIndex == 0 && b.BlockSize < BlockSizeDefault {
			priority = 0 // small file, high priority
		}
		s.queue = append(s.queue, &TransferRequest{
			Block:      b,
			DatasetID:  datasetID,
			Priority:   priority,
			EnqueuedAt: time.Now(),
		})
	}
	// TODO: sort queue by priority
}

// Run starts the scheduler workers. Blocks until context is cancelled.
func (s *Scheduler) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	for i := 0; i < s.workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			s.workerLoop(ctx, workerID)
		}(i)
	}
	wg.Wait()
	return ctx.Err()
}

func (s *Scheduler) workerLoop(ctx context.Context, workerID int) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		req := s.dequeue()
		if req == nil {
			// No work available, back off.
			time.Sleep(100 * time.Millisecond)
			continue
		}

		peer := s.selectPeer(req)
		if peer == "" {
			// No peer available, re-enqueue with backoff.
			s.mu.Lock()
			s.queue = append(s.queue, req)
			s.mu.Unlock()
			time.Sleep(500 * time.Millisecond)
			continue
		}

		if s.fetchFunc == nil {
			log.Printf("worker %d: no fetch function configured", workerID)
			continue
		}

		data, err := s.fetchFunc(ctx, peer, req)
		if err != nil {
			log.Printf("worker %d: fetch block %s:%d from %s failed: %v",
				workerID, req.Block.FilePath, req.Block.BlockIndex, peer, err)
			// Re-enqueue on failure.
			s.mu.Lock()
			s.queue = append(s.queue, req)
			s.mu.Unlock()
			continue
		}

		// Apply block locally.
		if err := ApplyBlock(req.Block.FilePath, req.Block.BlockOffset, data); err != nil {
			log.Printf("worker %d: apply block failed: %v", workerID, err)
		}
	}
}

func (s *Scheduler) dequeue() *TransferRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 {
		return nil
	}
	// Take the highest priority (lowest number) item.
	bestIdx := 0
	for i, r := range s.queue {
		if r.Priority < s.queue[bestIdx].Priority {
			bestIdx = i
		}
	}
	req := s.queue[bestIdx]
	s.queue = append(s.queue[:bestIdx], s.queue[bestIdx+1:]...)
	return req
}

// selectPeer picks the best peer to fetch a block from based on
// latency, active transfers, and available bandwidth.
func (s *Scheduler) selectPeer(req *TransferRequest) string {
	if s.peerStatsFunc == nil {
		return ""
	}
	stats := s.peerStatsFunc()
	if len(stats) == 0 {
		return ""
	}

	// Simple heuristic: pick the peer with lowest (latency * activeTransfers).
	// This naturally load-balances across peers.
	var bestPeer string
	bestScore := float64(1<<63 - 1)
	for name, ps := range stats {
		score := ps.AvgLatencyMs * float64(ps.ActiveTransfers+1)
		if score < bestScore {
			bestScore = score
			bestPeer = name
		}
	}
	return bestPeer
}

// QueueLen returns the current number of pending transfers.
func (s *Scheduler) QueueLen() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.queue)
}
