package runtime

import (
	"context"
	"sync"
	"time"
)

// LaneEventType identifies the kind of lane event.
type LaneEventType string

const (
	LaneStarted  LaneEventType = "lane.started"
	LaneFinished LaneEventType = "lane.finished"
	LaneFailed   LaneEventType = "lane.failed"
	LaneClosed   LaneEventType = "lane.closed"
)

// LaneEvent is an event emitted by a lane during execution.
type LaneEvent struct {
	LaneID    string        `json:"lane_id"`
	Type      LaneEventType `json:"type"`
	Timestamp time.Time     `json:"timestamp"`
	Data      interface{}   `json:"data,omitempty"`
}

// laneState tracks a single running lane.
type laneState struct {
	id     string
	cancel context.CancelFunc
	done   chan struct{}
}

// LaneManager manages parallel sub-agent lanes.
type LaneManager struct {
	mu     sync.RWMutex
	lanes  map[string]*laneState
	events chan LaneEvent
}

// NewLaneManager creates a lane manager with an event buffer.
func NewLaneManager(eventBufSize int) *LaneManager {
	if eventBufSize <= 0 {
		eventBufSize = 256
	}
	return &LaneManager{
		lanes:  make(map[string]*laneState),
		events: make(chan LaneEvent, eventBufSize),
	}
}

// Events returns the read-only event channel.
func (m *LaneManager) Events() <-chan LaneEvent {
	return m.events
}

// SpawnLane starts a new lane running the given function.
func (m *LaneManager) SpawnLane(parentCtx context.Context, id string, fn func(ctx context.Context)) {
	ctx, cancel := context.WithCancel(parentCtx)
	state := &laneState{id: id, cancel: cancel, done: make(chan struct{})}

	m.mu.Lock()
	m.lanes[id] = state
	m.mu.Unlock()

	m.emit(LaneEvent{LaneID: id, Type: LaneStarted, Timestamp: time.Now()})

	go func() {
		defer func() {
			close(state.done)
			m.mu.Lock()
			delete(m.lanes, id)
			m.mu.Unlock()
		}()
		defer func() {
			if r := recover(); r != nil {
				m.emit(LaneEvent{LaneID: id, Type: LaneFailed, Timestamp: time.Now(), Data: r})
			}
		}()

		fn(ctx)
		m.emit(LaneEvent{LaneID: id, Type: LaneFinished, Timestamp: time.Now()})
	}()
}

// KillLane cancels a running lane by ID.
func (m *LaneManager) KillLane(id string) {
	m.mu.RLock()
	state, ok := m.lanes[id]
	m.mu.RUnlock()
	if ok {
		state.cancel()
		m.emit(LaneEvent{LaneID: id, Type: LaneClosed, Timestamp: time.Now()})
	}
}

// ListLanes returns the IDs of all active lanes.
func (m *LaneManager) ListLanes() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.lanes))
	for id := range m.lanes {
		ids = append(ids, id)
	}
	return ids
}

func (m *LaneManager) emit(ev LaneEvent) {
	select {
	case m.events <- ev:
	default:
		// Drop event if buffer is full
	}
}
