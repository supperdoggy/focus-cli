package scheduler

import (
	"context"
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/policy"
)

type Transition struct {
	WasActive   bool
	IsActive    bool
	EvaluatedAt time.Time
}

type Status struct {
	Installed bool
	Running   bool
	Backend   string
	LastRun   time.Time
}

type Service interface {
	Install(ctx context.Context) error
	Uninstall(ctx context.Context) error
	Reconcile(ctx context.Context, cfg policy.Config, now time.Time) (Transition, error)
	Status(ctx context.Context) (Status, error)
}
