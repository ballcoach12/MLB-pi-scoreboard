package emulator

import (
	"sync"
	"time"
)

// ClientInfo holds metadata about a connected WebSocket client
type ClientInfo struct {
	ID          string    `json:"id"`
	ConnectedAt time.Time `json:"connected_at"`
	RemoteAddr  string    `json:"remote_addr"`
	UserAgent   string    `json:"user_agent"`
	LastSeen    time.Time `json:"last_seen"`
}

// ClientTracker manages metadata for all connected emulator clients
type ClientTracker struct {
	mu      sync.RWMutex
	clients map[string]*ClientInfo
}

// NewClientTracker creates a new client tracking instance
func NewClientTracker() *ClientTracker {
	return &ClientTracker{
		clients: make(map[string]*ClientInfo),
	}
}

// Add registers a new client connection
func (ct *ClientTracker) Add(id, remoteAddr, userAgent string) {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	now := time.Now()
	ct.clients[id] = &ClientInfo{
		ID:          id,
		ConnectedAt: now,
		RemoteAddr:  remoteAddr,
		UserAgent:   userAgent,
		LastSeen:    now,
	}
}

// Remove unregisters a client connection
func (ct *ClientTracker) Remove(id string) {
	ct.mu.Lock()
	defer ct.mu.Unlock()
	delete(ct.clients, id)
}

// UpdateLastSeen updates the last activity timestamp for a client
func (ct *ClientTracker) UpdateLastSeen(id string) {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	if client, exists := ct.clients[id]; exists {
		client.LastSeen = time.Now()
	}
}

// Get retrieves client metadata by ID
func (ct *ClientTracker) Get(id string) (*ClientInfo, bool) {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	client, exists := ct.clients[id]
	if !exists {
		return nil, false
	}

	// Return a copy to prevent external mutation
	clientCopy := *client
	return &clientCopy, true
}

// GetAll returns a snapshot of all connected clients
func (ct *ClientTracker) GetAll() []*ClientInfo {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	snapshot := make([]*ClientInfo, 0, len(ct.clients))
	for _, client := range ct.clients {
		clientCopy := *client
		snapshot = append(snapshot, &clientCopy)
	}

	return snapshot
}

// Count returns the number of tracked clients
func (ct *ClientTracker) Count() int {
	ct.mu.RLock()
	defer ct.mu.RUnlock()
	return len(ct.clients)
}

// PruneStale removes clients that haven't been seen for the specified duration
func (ct *ClientTracker) PruneStale(timeout time.Duration) int {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	cutoff := time.Now().Add(-timeout)
	pruned := 0

	for id, client := range ct.clients {
		if client.LastSeen.Before(cutoff) {
			delete(ct.clients, id)
			pruned++
		}
	}

	return pruned
}

var (
	clientTrackerInstance *ClientTracker
	clientTrackerOnce     sync.Once
)

// GetClientTracker returns the global client tracker singleton
func GetClientTracker() *ClientTracker {
	clientTrackerOnce.Do(func() {
		clientTrackerInstance = NewClientTracker()
	})
	return clientTrackerInstance
}
