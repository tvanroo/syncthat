// Package dataset manages the datasets that an agent participates in.
// Datasets are discovered via swarm gossip and selectively joined by operators.
package dataset

import (
	"fmt"
	"sync"
)

// Dataset represents a named collection of files synced across agents.
type Dataset struct {
	ID        string `json:"id"`
	LocalPath string `json:"local_path"`
	Direction string `json:"direction"` // "bidirectional", "push-only", "pull-only"
	BlockSize int    `json:"block_size"` // 0 = auto-detect per file
	Active    bool   `json:"active"`
}

// Registry tracks all known and subscribed datasets.
type Registry struct {
	mu          sync.RWMutex
	datasets    map[string]*Dataset // ID → dataset
	subscribed  map[string]bool     // IDs this agent is actively syncing
}

// NewRegistry creates an empty dataset registry.
func NewRegistry() *Registry {
	return &Registry{
		datasets:   make(map[string]*Dataset),
		subscribed: make(map[string]bool),
	}
}

// Register adds or updates a dataset in the registry.
// Called when a dataset is discovered via gossip or configured locally.
func (r *Registry) Register(ds *Dataset) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.datasets[ds.ID] = ds
}

// Subscribe opts this agent into syncing a dataset.
func (r *Registry) Subscribe(datasetID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.datasets[datasetID]; !ok {
		return fmt.Errorf("dataset %q not found in registry", datasetID)
	}
	r.subscribed[datasetID] = true
	r.datasets[datasetID].Active = true
	return nil
}

// Unsubscribe opts this agent out of syncing a dataset.
func (r *Registry) Unsubscribe(datasetID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.subscribed, datasetID)
	if ds, ok := r.datasets[datasetID]; ok {
		ds.Active = false
	}
}

// ActiveDatasets returns all datasets this agent is currently syncing.
func (r *Registry) ActiveDatasets() []*Dataset {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*Dataset
	for id := range r.subscribed {
		if ds, ok := r.datasets[id]; ok {
			result = append(result, ds)
		}
	}
	return result
}

// AllDatasets returns all known datasets (subscribed or not).
func (r *Registry) AllDatasets() []*Dataset {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*Dataset, 0, len(r.datasets))
	for _, ds := range r.datasets {
		result = append(result, ds)
	}
	return result
}

// Get returns a dataset by ID.
func (r *Registry) Get(id string) (*Dataset, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ds, ok := r.datasets[id]
	return ds, ok
}
