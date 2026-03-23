package file

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/policy"
	"github.com/supperdoggy/focus-cli/internal/store"
)

type PolicyStore struct {
	path string
	mu   sync.RWMutex
}

var _ store.PolicyStore = (*PolicyStore)(nil)

func NewPolicyStore(path string) *PolicyStore {
	return &PolicyStore{path: path}
}

func (s *PolicyStore) Load(_ context.Context) (policy.Config, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return policy.Config{}, nil
		}
		return policy.Config{}, fmt.Errorf("read policy store %q: %w", s.path, err)
	}

	var cfg policy.Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return policy.Config{}, fmt.Errorf("decode policy store %q: %w", s.path, err)
	}
	return cfg, nil
}

func (s *PolicyStore) Save(_ context.Context, cfg policy.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	cfg.UpdatedAt = time.Now()
	body, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	body = append(body, '\n')

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o600); err != nil {
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("replace config file: %w", err)
	}
	return nil
}
