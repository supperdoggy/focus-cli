package firewall

import (
	"context"
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/rules"
)

type Snapshot struct {
	DenyRules  []rules.Rule
	AllowRules []rules.Rule
	GlobalLock bool
}

type Status struct {
	Enabled    bool
	Backend    string
	ActiveRule int
	LastApply  time.Time
}

type Manager interface {
	Apply(ctx context.Context, snapshot Snapshot) error
	Clear(ctx context.Context) error
	Status(ctx context.Context) (Status, error)
}
