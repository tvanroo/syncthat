package swarm

import (
	"encoding/json"
	"log"
	"sync"
)

// DatasetManifest is gossipped between peers to advertise which blocks
// each peer has for each dataset.
type DatasetManifest struct {
	DatasetID string            `json:"dataset_id"`
	// BlockHash → true for blocks this peer has available.
	Blocks    map[string]bool   `json:"blocks"`
}

// Delegate implements memberlist.Delegate and memberlist.EventDelegate
// for handling gossip messages and membership events.
type Delegate struct {
	swarm      *Swarm
	mu         sync.RWMutex
	// peerManifests tracks what blocks each peer has: nodeName → datasetID → manifest
	peerManifests map[string]map[string]*DatasetManifest
	broadcasts    [][]byte
	localState    map[string]*DatasetManifest // datasetID → our manifest
}

// NewDelegate creates a delegate for the given swarm.
func NewDelegate(s *Swarm) *Delegate {
	return &Delegate{
		swarm:         s,
		peerManifests: make(map[string]map[string]*DatasetManifest),
		localState:    make(map[string]*DatasetManifest),
	}
}

// UpdateLocalManifest updates the local manifest for a dataset,
// which will be distributed via gossip to other peers.
func (d *Delegate) UpdateLocalManifest(m *DatasetManifest) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.localState[m.DatasetID] = m
	// Queue broadcast of updated manifest.
	data, err := json.Marshal(m)
	if err != nil {
		log.Printf("failed to marshal manifest: %v", err)
		return
	}
	d.broadcasts = append(d.broadcasts, data)
}

// PeersWithBlock returns a list of peer node names that have the given block.
func (d *Delegate) PeersWithBlock(datasetID, blockHash string) []string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var peers []string
	for nodeName, datasets := range d.peerManifests {
		if m, ok := datasets[datasetID]; ok {
			if m.Blocks[blockHash] {
				peers = append(peers, nodeName)
			}
		}
	}
	return peers
}

// --- memberlist.Delegate interface stubs ---

// NodeMeta returns metadata about this node (up to limit bytes).
func (d *Delegate) NodeMeta(limit int) []byte {
	// TODO: return agent version, role, etc.
	return nil
}

// NotifyMsg handles incoming user messages from other nodes.
func (d *Delegate) NotifyMsg(msg []byte) {
	var m DatasetManifest
	if err := json.Unmarshal(msg, &m); err != nil {
		log.Printf("failed to unmarshal gossip message: %v", err)
		return
	}
	// TODO: determine sender node name from memberlist context
	// For now this is a placeholder
	log.Printf("received manifest update for dataset %s", m.DatasetID)
}

// GetBroadcasts returns pending broadcasts to piggyback on gossip.
func (d *Delegate) GetBroadcasts(overhead, limit int) [][]byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	available := limit - overhead
	var msgs [][]byte
	bytesUsed := 0
	for i, broadcast := range d.broadcasts {
		if bytesUsed+len(broadcast) > available {
			d.broadcasts = d.broadcasts[i:]
			return msgs
		}
		msgs = append(msgs, broadcast)
		bytesUsed += len(broadcast)
	}
	d.broadcasts = nil
	return msgs
}

// LocalState returns the full local state for TCP push/pull sync.
func (d *Delegate) LocalState(join bool) []byte {
	d.mu.RLock()
	defer d.mu.RUnlock()
	data, _ := json.Marshal(d.localState)
	return data
}

// MergeRemoteState merges state received during TCP push/pull.
func (d *Delegate) MergeRemoteState(buf []byte, join bool) {
	var remote map[string]*DatasetManifest
	if err := json.Unmarshal(buf, &remote); err != nil {
		log.Printf("failed to unmarshal remote state: %v", err)
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	// TODO: properly attribute to the sending node
	for datasetID, manifest := range remote {
		_ = datasetID
		_ = manifest
	}
}

// --- memberlist.EventDelegate interface stubs ---

// NotifyJoin is called when a node joins the cluster.
func (d *Delegate) NotifyJoin(nodeName, addr string) {
	log.Printf("peer joined: %s at %s", nodeName, addr)
	d.swarm.mu.Lock()
	d.swarm.peers[nodeName] = &Peer{NodeName: nodeName, Addr: addr}
	d.swarm.mu.Unlock()
}

// NotifyLeave is called when a node leaves the cluster.
func (d *Delegate) NotifyLeave(nodeName string) {
	log.Printf("peer left: %s", nodeName)
	d.swarm.mu.Lock()
	delete(d.swarm.peers, nodeName)
	d.swarm.mu.Unlock()
}

// NotifyUpdate is called when a node's metadata is updated.
func (d *Delegate) NotifyUpdate(nodeName string) {
	log.Printf("peer updated: %s", nodeName)
}
