package runtime

import (
	"context"
	"fmt"
)

// SessionControl provides high-level session management operations.
// It wraps a SessionStore with convenient resume/list helpers.
type SessionControl struct {
	store SessionStore
}

// NewSessionControl wraps a store with control helpers.
func NewSessionControl(store SessionStore) *SessionControl {
	return &SessionControl{store: store}
}

// Resume loads a session by ID or "latest".
func (sc *SessionControl) Resume(ctx context.Context, idOrLatest string) (*Session, error) {
	if idOrLatest == "latest" {
		s, err := sc.store.LoadLatest(ctx)
		if err != nil {
			return nil, fmt.Errorf("resume latest: %w", err)
		}
		return s, nil
	}
	s, err := sc.store.Load(ctx, idOrLatest)
	if err != nil {
		return nil, fmt.Errorf("resume %q: %w", idOrLatest, err)
	}
	return s, nil
}

// List returns session summaries from the store.
func (sc *SessionControl) List(ctx context.Context) ([]SessionSummary, error) {
	return sc.store.List(ctx)
}

// Delete removes a session.
func (sc *SessionControl) Delete(ctx context.Context, id string) error {
	return sc.store.Delete(ctx, id)
}
