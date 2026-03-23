package launchd

import (
	"context"
	"sync"
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/policy"
	"github.com/supperdoggy/focus-cli/internal/scheduler"
)

type Service struct {
	label  string
	dryRun bool

	mu       sync.RWMutex
	active   bool
	status   scheduler.Status
	lastEval scheduler.Transition
}

func NewService(label string, dryRun bool) *Service {
	backend := "launchd"
	if dryRun {
		backend = "launchd-dry-run"
	}

	return &Service{
		label:  label,
		dryRun: dryRun,
		status: scheduler.Status{
			Backend: backend,
		},
	}
}

func (s *Service) Install(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// TODO: Replace with real launchd plist install and load.
	s.status.Installed = true
	s.status.Running = true
	s.status.LastRun = time.Now()
	return nil
}

func (s *Service) Uninstall(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// TODO: Replace with real launchd plist unload and remove.
	s.active = false
	s.status.Installed = false
	s.status.Running = false
	s.status.LastRun = time.Now()
	return nil
}

func (s *Service) Reconcile(_ context.Context, cfg policy.Config, now time.Time) (scheduler.Transition, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	wasActive := s.active
	isActive := false

	for _, window := range cfg.Windows {
		ok, err := window.Contains(now)
		if err != nil {
			return scheduler.Transition{}, err
		}
		if ok {
			isActive = true
			break
		}
	}

	s.active = isActive
	s.lastEval = scheduler.Transition{
		WasActive:   wasActive,
		IsActive:    isActive,
		EvaluatedAt: now,
	}
	s.status.LastRun = now

	return s.lastEval, nil
}

func (s *Service) Status(_ context.Context) (scheduler.Status, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status, nil
}
