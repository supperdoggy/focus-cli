package store

import (
	"context"

	"github.com/supperdoggy/focus-cli/internal/domain/policy"
)

type PolicyStore interface {
	Load(ctx context.Context) (policy.Config, error)
	Save(ctx context.Context, cfg policy.Config) error
}
