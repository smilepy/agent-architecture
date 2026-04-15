package runtime

import "context"

// SessionStore persists and retrieves conversation sessions.
// Implementations: FileSessionStore (JSONL) and RedisSessionStore.
type SessionStore interface {
	// Save persists the session. Creates or overwrites.
	Save(ctx context.Context, session *Session) error

	// Load retrieves a session by ID.
	Load(ctx context.Context, sessionID string) (*Session, error)

	// LoadLatest retrieves the most recently updated session.
	LoadLatest(ctx context.Context) (*Session, error)

	// List returns summaries of all known sessions, newest first.
	List(ctx context.Context) ([]SessionSummary, error)

	// Delete removes a session permanently.
	Delete(ctx context.Context, sessionID string) error
}

// NopSessionStore is a no-op implementation for testing or stateless workers.
type NopSessionStore struct{}

func (NopSessionStore) Save(_ context.Context, _ *Session) error                  { return nil }
func (NopSessionStore) Load(_ context.Context, _ string) (*Session, error)        { return nil, nil }
func (NopSessionStore) LoadLatest(_ context.Context) (*Session, error)            { return nil, nil }
func (NopSessionStore) List(_ context.Context) ([]SessionSummary, error)          { return nil, nil }
func (NopSessionStore) Delete(_ context.Context, _ string) error                  { return nil }
