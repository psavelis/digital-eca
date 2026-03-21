package mock

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// LivenessAdapter is a deterministic stub for domain.LivenessDetector.
// Activate with MOCK_AWS=true. No AWS credentials required.
type LivenessAdapter struct {
	confidence float32
	mu         sync.RWMutex
	sessions   map[string]bool
	seq        atomic.Uint64
}

func NewLivenessAdapter(confidence float32) *LivenessAdapter {
	return &LivenessAdapter{confidence: confidence, sessions: make(map[string]bool)}
}

func (a *LivenessAdapter) CreateSession(_ context.Context) (string, error) {
	id := fmt.Sprintf("mock-liveness-session-%d", a.seq.Add(1))
	a.mu.Lock()
	a.sessions[id] = true
	a.mu.Unlock()
	return id, nil
}

func (a *LivenessAdapter) GetSessionResult(_ context.Context, sessionID string) (domain.LivenessSessionResult, error) {
	a.mu.RLock()
	_, ok := a.sessions[sessionID]
	a.mu.RUnlock()
	if !ok {
		return domain.LivenessSessionResult{}, fmt.Errorf("mock: unknown session %q", sessionID)
	}
	return domain.LivenessSessionResult{SessionID: sessionID, Confidence: a.confidence, IsLive: true}, nil
}
