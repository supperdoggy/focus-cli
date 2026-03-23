package pfctl

import (
	"context"
	"sync"
	"time"

	"github.com/supperdoggy/focus-cli/internal/firewall"
)

type Manager struct {
	anchor string
	dryRun bool

	mu     sync.RWMutex
	status firewall.Status
}

func NewManager(anchor string, dryRun bool) *Manager {
	backend := "pfctl"
	if dryRun {
		backend = "pfctl-dry-run"
	}

	return &Manager{
		anchor: anchor,
		dryRun: dryRun,
		status: firewall.Status{
			Backend: backend,
		},
	}
}

func (m *Manager) Apply(_ context.Context, snapshot firewall.Snapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	active := len(snapshot.DenyRules) + len(snapshot.AllowRules)
	if snapshot.GlobalLock {
		active++
	}

	// TODO: Replace this state update with real pfctl anchor/table rendering and apply.
	m.status.Enabled = true
	m.status.ActiveRule = active
	m.status.LastApply = time.Now()
	return nil
}

func (m *Manager) Clear(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// TODO: Replace with real pfctl cleanup for Focus CLI-managed anchor/table state.
	m.status.Enabled = false
	m.status.ActiveRule = 0
	m.status.LastApply = time.Now()
	return nil
}

func (m *Manager) Status(_ context.Context) (firewall.Status, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.status, nil
}
