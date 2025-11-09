package auth

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/logger"
)

// Session represents an authenticated web session.
type Session struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Roles        []string  `json:"roles"`
	CreatedAt    time.Time `json:"created_at"`
	LastAccessed time.Time `json:"last_accessed"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// Store is an in-memory session store with expiry and background cleanup.
type Store struct {
	mu         sync.RWMutex
	sessions   map[string]*Session
	defaultTTL time.Duration
	janitorCh  chan struct{}
	log        *logger.Logger
}

// NewSessionStore creates a new session store with a default TTL.
func NewSessionStore(defaultTTL time.Duration, log *logger.Logger) *Store {
	if defaultTTL <= 0 {
		defaultTTL = 8 * time.Hour
	}
	s := &Store{
		sessions:   make(map[string]*Session),
		defaultTTL: defaultTTL,
		janitorCh:  make(chan struct{}),
		log:        log.WithComponent("web-session-store"),
	}
	s.startJanitor()
	return s
}

// Start background janitor to purge expired sessions periodically.
func (s *Store) startJanitor() {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		for {
			select {
			case <-s.janitorCh:
				ticker.Stop()
				return
			case <-ticker.C:
				s.purgeExpired()
			}
		}
	}()
}

// Stop stops the background janitor.
func (s *Store) Stop() { close(s.janitorCh) }

// Create initializes a new session returning the token and the session struct.
// If ttl is provided, it overrides the default.
func (s *Store) Create(userID string, roles []string, ttl ...time.Duration) (string, *Session, error) {
	token, err := randomToken(32)
	if err != nil {
		return "", nil, err
	}
	now := time.Now().UTC()
	t := s.defaultTTL
	if len(ttl) > 0 && ttl[0] > 0 {
		t = ttl[0]
	}
	sess := &Session{
		ID:           token,
		UserID:       userID,
		Roles:        append([]string(nil), roles...),
		CreatedAt:    now,
		LastAccessed: now,
		ExpiresAt:    now.Add(t),
	}

	s.mu.Lock()
	s.sessions[token] = sess
	s.mu.Unlock()

	return token, sess, nil
}

// Get returns a session by token if present and not expired. It does not extend expiry.
func (s *Store) Get(token string) (*Session, bool) {
	s.mu.RLock()
	sess, ok := s.sessions[token]
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().UTC().After(sess.ExpiresAt) {
		// Lazy delete expired session
		s.Delete(token)
		return nil, false
	}
	return sess, true
}

// Touch updates LastAccessed and optionally extends the expiry by default TTL when extend is true.
func (s *Store) Touch(token string, extend bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[token]
	if !ok {
		return false
	}
	now := time.Now().UTC()
	if now.After(sess.ExpiresAt) {
		delete(s.sessions, token)
		return false
	}
	sess.LastAccessed = now
	if extend {
		sess.ExpiresAt = now.Add(s.defaultTTL)
	}
	return true
}

// Delete removes a session token from the store.
func (s *Store) Delete(token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

// Count returns the number of active (stored) sessions.
func (s *Store) Count() int {
	s.mu.RLock()
	n := len(s.sessions)
	s.mu.RUnlock()
	return n
}

// purgeExpired removes expired sessions. Caller runs under janitor goroutine.
func (s *Store) purgeExpired() {
	now := time.Now().UTC()
	s.mu.Lock()
	removed := 0
	for token, sess := range s.sessions {
		if now.After(sess.ExpiresAt) {
			delete(s.sessions, token)
			removed++
		}
	}
	s.mu.Unlock()
	if removed > 0 {
		s.log.Debug("Purged %d expired web sessions", removed)
	}
}

// randomToken creates a cryptographically random hex token of n bytes.
func randomToken(n int) (string, error) {
	if n <= 0 {
		n = 32
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
