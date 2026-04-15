package runtime

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// FileSessionStore persists sessions as JSONL files under a base directory.
// Each session is a single file: <dir>/<session_id>.jsonl
// Writes are atomic via a tmp-file → rename pattern.
type FileSessionStore struct {
	dir string
}

// NewFileSessionStore creates a store backed by the given directory.
// A leading ~ is expanded to the user home directory.
func NewFileSessionStore(dir string) (*FileSessionStore, error) {
	dir = expandTilde(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create session dir: %w", err)
	}
	return &FileSessionStore{dir: dir}, nil
}

func (s *FileSessionStore) path(id string) string {
	return filepath.Join(s.dir, id+".jsonl")
}

// Save persists the session atomically (tmp → rename).
func (s *FileSessionStore) Save(_ context.Context, session *Session) error {
	session.UpdatedAt = monotonicMillisTime()

	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal session: %w", err)
	}

	tmp := s.path(session.ID) + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write session: %w", err)
	}
	return os.Rename(tmp, s.path(session.ID))
}

// Load reads a session by ID.
func (s *FileSessionStore) Load(_ context.Context, id string) (*Session, error) {
	data, err := os.ReadFile(s.path(id))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("session %q not found", id)
		}
		return nil, err
	}
	// Read last non-empty line (JSONL format supports multiple versions)
	var session Session
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if err := json.Unmarshal([]byte(line), &session); err != nil {
			return nil, fmt.Errorf("parse session: %w", err)
		}
	}
	return &session, nil
}

// LoadLatest returns the most recently updated session.
func (s *FileSessionStore) LoadLatest(ctx context.Context) (*Session, error) {
	summaries, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	if len(summaries) == 0 {
		return nil, fmt.Errorf("no sessions found")
	}
	return s.Load(ctx, summaries[0].ID)
}

// List returns session summaries sorted by UpdatedAt descending.
func (s *FileSessionStore) List(_ context.Context) ([]SessionSummary, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var summaries []SessionSummary
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".jsonl")
		data, err := os.ReadFile(filepath.Join(s.dir, e.Name()))
		if err != nil {
			continue
		}
		var session Session
		scanner := bufio.NewScanner(strings.NewReader(string(data)))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				_ = json.Unmarshal([]byte(line), &session)
			}
		}
		if session.ID == "" {
			session.ID = id
		}
		summaries = append(summaries, SessionSummary{
			ID:        session.ID,
			Model:     session.Model,
			UpdatedAt: session.UpdatedAt,
			Messages:  len(session.Messages),
		})
	}

	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].UpdatedAt.After(summaries[j].UpdatedAt)
	})
	return summaries, nil
}

// Delete removes the session file.
func (s *FileSessionStore) Delete(_ context.Context, id string) error {
	err := os.Remove(s.path(id))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// monotonicMillisTime returns a monotonically-increasing timestamp.
// Used by Save to ensure consistent ordering.
func monotonicMillisTime() time.Time {
	ms := monotonicMillis()
	return time.UnixMilli(ms)
}
