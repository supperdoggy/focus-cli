package policy

import (
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/rules"
	"github.com/supperdoggy/focus-cli/internal/domain/schedule"
)

type Config struct {
	DenyRules []rules.Rule
	AllowList []rules.Rule
	Windows   []schedule.Window
	UpdatedAt time.Time
}

func (c Config) GlobalLockEnabled() bool {
	for _, rule := range c.DenyRules {
		if rules.IsGlobal(rule) {
			return true
		}
	}
	return false
}
