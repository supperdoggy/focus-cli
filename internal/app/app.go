package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/rules"
	"github.com/supperdoggy/focus-cli/internal/domain/schedule"
	"github.com/supperdoggy/focus-cli/internal/firewall"
	"github.com/supperdoggy/focus-cli/internal/scheduler"
	"github.com/supperdoggy/focus-cli/internal/store"
)

type Dependencies struct {
	Store     store.PolicyStore
	Firewall  firewall.Manager
	Scheduler scheduler.Service
	Out       io.Writer
	Err       io.Writer
}

type App struct {
	store     store.PolicyStore
	firewall  firewall.Manager
	scheduler scheduler.Service
	out       io.Writer
	err       io.Writer
}

func New(deps Dependencies) *App {
	out := deps.Out
	if out == nil {
		out = os.Stdout
	}
	errOut := deps.Err
	if errOut == nil {
		errOut = os.Stderr
	}
	return &App{
		store:     deps.Store,
		firewall:  deps.Firewall,
		scheduler: deps.Scheduler,
		out:       out,
		err:       errOut,
	}
}

func (a *App) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		a.printHelp()
		return nil
	}

	switch args[0] {
	case "help", "-h", "--help":
		a.printHelp()
		return nil
	case "status":
		return a.runStatus(ctx)
	case "rule":
		return a.runRule(ctx, args[1:])
	case "allow":
		return a.runAllow(ctx, args[1:])
	case "schedule":
		return a.runSchedule(ctx, args[1:])
	case "enforce":
		return a.runEnforce(ctx, args[1:])
	case "daemon":
		return a.runDaemon(ctx, args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func (a *App) runStatus(ctx context.Context) error {
	cfg, err := a.store.Load(ctx)
	if err != nil {
		return err
	}

	fwStatus, err := a.firewall.Status(ctx)
	if err != nil {
		return err
	}

	schedStatus, err := a.scheduler.Status(ctx)
	if err != nil {
		return err
	}

	fmt.Fprintf(a.out, "rules deny=%d allow=%d windows=%d global_lock=%t updated_at=%s\n",
		len(cfg.DenyRules), len(cfg.AllowList), len(cfg.Windows), cfg.GlobalLockEnabled(), cfg.UpdatedAt.Format(time.RFC3339))
	fmt.Fprintf(a.out, "firewall backend=%s enabled=%t active_rules=%d last_apply=%s\n",
		fwStatus.Backend, fwStatus.Enabled, fwStatus.ActiveRule, fwStatus.LastApply.Format(time.RFC3339))
	fmt.Fprintf(a.out, "scheduler backend=%s installed=%t running=%t last_run=%s\n",
		schedStatus.Backend, schedStatus.Installed, schedStatus.Running, schedStatus.LastRun.Format(time.RFC3339))
	return nil
}

func (a *App) runRule(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: focus-cli rule <add|list|clear> ...")
	}

	switch args[0] {
	case "add":
		if len(args) < 2 {
			return fmt.Errorf("usage: focus-cli rule add <rule>")
		}
		r, err := rules.Normalize(args[1])
		if err != nil {
			return err
		}
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		cfg.DenyRules = append(cfg.DenyRules, r)
		if err := a.store.Save(ctx, cfg); err != nil {
			return err
		}
		fmt.Fprintf(a.out, "added deny rule: type=%s value=%s\n", r.Type, r.Value)
		return nil
	case "list":
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		if len(cfg.DenyRules) == 0 {
			fmt.Fprintln(a.out, "no deny rules configured")
			return nil
		}
		for i, r := range cfg.DenyRules {
			fmt.Fprintf(a.out, "%d. type=%s value=%s\n", i+1, r.Type, r.Value)
		}
		return nil
	case "clear":
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		cfg.DenyRules = nil
		if err := a.store.Save(ctx, cfg); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "all deny rules cleared")
		return nil
	default:
		return fmt.Errorf("unknown rule command %q", args[0])
	}
}

func (a *App) runAllow(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: focus-cli allow <add|list|clear> ...")
	}

	switch args[0] {
	case "add":
		if len(args) < 2 {
			return fmt.Errorf("usage: focus-cli allow add <rule>")
		}
		r, err := rules.Normalize(args[1])
		if err != nil {
			return err
		}
		if rules.IsGlobal(r) {
			return fmt.Errorf("global rule *.* is not valid in allow list")
		}

		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		cfg.AllowList = append(cfg.AllowList, r)
		if err := a.store.Save(ctx, cfg); err != nil {
			return err
		}
		fmt.Fprintf(a.out, "added allow rule: type=%s value=%s\n", r.Type, r.Value)
		return nil
	case "list":
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		if len(cfg.AllowList) == 0 {
			fmt.Fprintln(a.out, "no allow rules configured")
			return nil
		}
		for i, r := range cfg.AllowList {
			fmt.Fprintf(a.out, "%d. type=%s value=%s\n", i+1, r.Type, r.Value)
		}
		return nil
	case "clear":
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		cfg.AllowList = nil
		if err := a.store.Save(ctx, cfg); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "all allow rules cleared")
		return nil
	default:
		return fmt.Errorf("unknown allow command %q", args[0])
	}
}

func (a *App) runSchedule(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: focus-cli schedule <add|list|clear> ...")
	}

	switch args[0] {
	case "add":
		if len(args) < 4 {
			return fmt.Errorf("usage: focus-cli schedule add <days_csv> <start_HH:MM> <end_HH:MM> [timezone]")
		}
		days, err := schedule.ParseDaysCSV(args[1])
		if err != nil {
			return err
		}
		timezone := "Local"
		if len(args) >= 5 {
			timezone = args[4]
		}
		w, err := schedule.NewWindow(days, args[2], args[3], timezone)
		if err != nil {
			return err
		}
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		cfg.Windows = append(cfg.Windows, w)
		if err := a.store.Save(ctx, cfg); err != nil {
			return err
		}
		fmt.Fprintf(a.out, "added schedule window: days=%v start=%s end=%s tz=%s\n", w.Days, args[2], args[3], w.Timezone)
		return nil
	case "list":
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		if len(cfg.Windows) == 0 {
			fmt.Fprintln(a.out, "no schedule windows configured")
			return nil
		}
		for i, w := range cfg.Windows {
			fmt.Fprintf(a.out, "%d. days=%v start=%02d:%02d end=%02d:%02d tz=%s\n",
				i+1, w.Days, w.StartMinute/60, w.StartMinute%60, w.EndMinute/60, w.EndMinute%60, w.Timezone)
		}
		return nil
	case "clear":
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		cfg.Windows = nil
		if err := a.store.Save(ctx, cfg); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "all schedule windows cleared")
		return nil
	default:
		return fmt.Errorf("unknown schedule command %q", args[0])
	}
}

func (a *App) runEnforce(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: focus-cli enforce <on|off>")
	}

	switch args[0] {
	case "on":
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		snapshot := firewall.Snapshot{
			DenyRules:  cfg.DenyRules,
			AllowRules: cfg.AllowList,
			GlobalLock: cfg.GlobalLockEnabled(),
		}
		if err := a.firewall.Apply(ctx, snapshot); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "enforcement enabled")
		return nil
	case "off":
		if err := a.firewall.Clear(ctx); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "enforcement disabled")
		return nil
	default:
		return fmt.Errorf("unknown enforce command %q", args[0])
	}
}

func (a *App) runDaemon(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: focus-cli daemon <install|uninstall|status|reconcile>")
	}

	switch args[0] {
	case "install":
		if err := a.scheduler.Install(ctx); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "daemon installed")
		return nil
	case "uninstall":
		if err := a.scheduler.Uninstall(ctx); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "daemon uninstalled")
		return nil
	case "status":
		st, err := a.scheduler.Status(ctx)
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "installed=%t running=%t backend=%s last_run=%s\n",
			st.Installed, st.Running, st.Backend, st.LastRun.Format(time.RFC3339))
		return nil
	case "reconcile":
		cfg, err := a.store.Load(ctx)
		if err != nil {
			return err
		}
		tr, err := a.scheduler.Reconcile(ctx, cfg, time.Now())
		if err != nil {
			return err
		}
		fwStatus, err := a.firewall.Status(ctx)
		if err != nil {
			return err
		}

		if tr.IsActive {
			if err := a.firewall.Apply(ctx, firewall.Snapshot{
				DenyRules:  cfg.DenyRules,
				AllowRules: cfg.AllowList,
				GlobalLock: cfg.GlobalLockEnabled(),
			}); err != nil {
				return err
			}
		} else if fwStatus.Enabled {
			if err := a.firewall.Clear(ctx); err != nil {
				return err
			}
		}

		fmt.Fprintf(a.out, "reconciled: was_active=%t is_active=%t at=%s\n",
			tr.WasActive, tr.IsActive, tr.EvaluatedAt.Format(time.RFC3339))
		return nil
	default:
		return fmt.Errorf("unknown daemon command %q", args[0])
	}
}

func (a *App) printHelp() {
	help := strings.TrimSpace(`
focus-cli commands:
  status
  rule add <rule>
  rule list
  rule clear
  allow add <rule>
  allow list
  allow clear
  schedule add <days_csv> <start_HH:MM> <end_HH:MM> [timezone]
  schedule list
  schedule clear
  enforce on|off
  daemon install|uninstall|status|reconcile

examples:
  focus-cli rule add youtube.com
  focus-cli rule add '*.*'
  focus-cli allow add 1.1.1.1
  focus-cli schedule add mon,tue,wed,thu,fri 09:00 18:00 Europe/Prague
  focus-cli daemon install
  focus-cli daemon reconcile
`)
	fmt.Fprintln(a.out, help)
}
