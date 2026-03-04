package discovery

import (
	"context"
	"log"
	"time"
)

// Client is the agent-side rendezvous client. It periodically registers
// this agent with the rendezvous server and polls for peer updates.
type Client struct {
	rendezvousURL string
	swarmID       string
	registration  PeerRegistration
	onPeersUpdate func([]PeerInfo)
}

// NewClient creates a discovery client that registers with the given
// rendezvous server URL and calls onPeersUpdate when the peer list changes.
func NewClient(rendezvousURL, swarmID string, reg PeerRegistration, onPeersUpdate func([]PeerInfo)) *Client {
	return &Client{
		rendezvousURL: rendezvousURL,
		swarmID:       swarmID,
		registration:  reg,
		onPeersUpdate: onPeersUpdate,
	}
}

// Run starts the registration heartbeat and peer polling loop.
// It blocks until the context is cancelled.
func (c *Client) Run(ctx context.Context, heartbeatInterval time.Duration) error {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	// Register immediately on start.
	if err := c.register(ctx); err != nil {
		log.Printf("initial registration failed: %v (will retry)", err)
	}
	if err := c.pollPeers(ctx); err != nil {
		log.Printf("initial peer poll failed: %v (will retry)", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := c.register(ctx); err != nil {
				log.Printf("registration heartbeat failed: %v", err)
			}
			if err := c.pollPeers(ctx); err != nil {
				log.Printf("peer poll failed: %v", err)
			}
		}
	}
}

func (c *Client) register(ctx context.Context) error {
	// TODO: implement
	// - POST c.rendezvousURL + "/register"
	// - JSON body: c.registration
	// - Expect 200 OK
	_ = ctx
	panic("not implemented")
}

func (c *Client) pollPeers(ctx context.Context) error {
	// TODO: implement
	// - GET c.rendezvousURL + "/peers?swarm_id=" + c.swarmID
	// - Decode PeerListResponse
	// - Call c.onPeersUpdate(response.Peers) if changed
	_ = ctx
	panic("not implemented")
}
