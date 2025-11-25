package emulator

import (
	"context"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/logger"
)

// Subscriber is a consumer of DisplayFrames via a channel.
type Subscriber struct {
	id        string
	ch        chan *DisplayFrame
	createdAt time.Time
}

// Hub provides a fan-out publisher for DisplayFrame events to multiple subscribers.
// It is concurrency-safe. Publish is non-blocking per-subscriber; frames may be dropped
// for slow consumers to prevent publisher stalls.
type Hub struct {
	mu      sync.RWMutex
	subs    map[string]*Subscriber
	bufSize int
	latest  *DisplayFrame
	closed  bool
	log     *logger.Logger
}

// NewHub creates a new frame hub. bufSize defines the per-subscriber channel buffer.
func NewHub(log *logger.Logger, bufSize int) *Hub {
	if bufSize <= 0 {
		bufSize = 2 // small buffer; consumers must keep up
	}
	if log == nil {
		log = logger.NewDefault().WithComponent("emulator-hub")
	} else {
		log = log.WithComponent("emulator-hub")
	}
	return &Hub{
		subs:    make(map[string]*Subscriber),
		bufSize: bufSize,
		log:     log,
	}
}

// Subscribe registers a new subscriber and returns its ID, a receive-only channel,
// and an unsubscribe function. The returned channel will receive frames until
// unsubscribe is called or the hub is closed.
func (h *Hub) Subscribe() (string, <-chan *DisplayFrame, func()) {
	sub := &Subscriber{
		id:        h.newID(),
		ch:        make(chan *DisplayFrame, h.bufSize),
		createdAt: time.Now().UTC(),
	}

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		close(sub.ch)
		return sub.id, sub.ch, func() {}
	}
	h.subs[sub.id] = sub
	latest := h.latest
	h.mu.Unlock()

	// Optionally send last known frame immediately (best-effort)
	if latest != nil {
		select {
		case sub.ch <- latest:
		default:
			// drop if subscriber buffer full
		}
	}

	unsub := func() {
		h.mu.Lock()
		if s, ok := h.subs[sub.id]; ok {
			delete(h.subs, sub.id)
			close(s.ch)
		}
		h.mu.Unlock()
	}

	return sub.id, sub.ch, unsub
}

// Publish fans-out a frame to all subscribers. The hub stores the latest frame.
// To avoid data races, callers should treat the frame as immutable after calling Publish.
func (h *Hub) Publish(frame *DisplayFrame) {
	if frame == nil {
		return
	}
	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return
	}
	// Share the same pointer across subscribers as immutable-by-contract to avoid copying.
	// If mutation is needed later, switch to frame.Clone() once per publish.
	h.mu.RUnlock()

	// Update latest under write lock, then deliver to subscribers without holding it.
	h.mu.Lock()
	h.latest = frame
	subs := make([]*Subscriber, 0, len(h.subs))
	for _, s := range h.subs {
		subs = append(subs, s)
	}
	h.mu.Unlock()

	dropped := 0
	for _, s := range subs {
		select {
		case s.ch <- frame:
		default:
			dropped++
		}
	}
	if dropped > 0 {
		h.log.Debug("Dropped %d frames to slow subscribers", dropped)
	}
}

// Latest returns the most recently published frame, if any.
func (h *Hub) Latest() *DisplayFrame {
	h.mu.RLock()
	f := h.latest
	h.mu.RUnlock()
	return f
}

// Count returns the number of active subscribers.
func (h *Hub) Count() int {
	h.mu.RLock()
	n := len(h.subs)
	h.mu.RUnlock()
	return n
}

// Close closes the hub and all subscriber channels.
func (h *Hub) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	subs := h.subs
	h.subs = make(map[string]*Subscriber)
	h.mu.Unlock()
	for _, s := range subs {
		close(s.ch)
	}
}

// Wait drains until context is done. Useful for tying hub lifecycle to app context.
func (h *Hub) Wait(ctx context.Context) {
	<-ctx.Done()
	h.Close()
}

// newID generates a simple unique ID based on time and a counter. Low contention and sufficient
// for in-process subscriber IDs. If needed, switch to uuid.
var (
	idMu sync.Mutex
	idCt uint64
)

func (h *Hub) newID() string {
	idMu.Lock()
	idCt++
	n := idCt
	idMu.Unlock()
	return time.Now().UTC().Format("20060102T150405.000") + "-" + itoa(n)
}

func itoa(n uint64) string {
	// fast small int to string
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
