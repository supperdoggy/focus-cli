package memory

import (
	"context"
	"sync"
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/policy"
	"github.com/supperdoggy/focus-cli/internal/store"
)

type PolicyStore struct {
	mu  sync.RWMutex
	cfg policy.Config
}

var _ store.PolicyStore = (*PolicyStore)(nil)

func NewPolicyStore() *PolicyStore {
	return &PolicyStore{}
}

func (s *PolicyStore) Load(_ context.Context) (policy.Config, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg, nil
}

func (s *PolicyStore) Save(_ context.Context, cfg policy.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg.UpdatedAt = time.Now()
	s.cfg = cfg
	return nil
}
