package launchd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/policy"
	"github.com/supperdoggy/focus-cli/internal/scheduler"
)

type Options struct {
	Label       string
	Domain      string
	PlistPath   string
	ProgramPath string
	DryRun      bool
}

type Service struct {
	label       string
	domain      string
	plistPath   string
	programPath string
	dryRun      bool

	mu       sync.RWMutex
	active   bool
	status   scheduler.Status
	lastEval scheduler.Transition
}

const dryRunMarkerSuffix = ".dryrun.installed"

func NewService(opts Options) *Service {
	backend := "launchd"
	if opts.DryRun {
		backend = "launchd-dry-run"
	}
	domain := opts.Domain
	if domain == "" {
		domain = "system"
	}

	return &Service{
		label:       opts.Label,
		domain:      domain,
		plistPath:   opts.PlistPath,
		programPath: opts.ProgramPath,
		dryRun:      opts.DryRun,
		status: scheduler.Status{
			Backend: backend,
		},
	}
}

func (s *Service) Install(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.dryRun {
		if err := os.MkdirAll(filepath.Dir(s.plistPath), 0o755); err != nil {
			return fmt.Errorf("create launchd dir: %w", err)
		}
		if err := os.WriteFile(s.dryRunMarkerPath(), []byte(time.Now().Format(time.RFC3339)+"\n"), 0o644); err != nil {
			return fmt.Errorf("write dry-run marker: %w", err)
		}
		s.status.Installed = true
		s.status.Running = true
		s.status.LastRun = time.Now()
		return nil
	}
	if os.Geteuid() != 0 {
		return errors.New("launchd install requires root privileges; run with sudo or set FOCUS_DRY_RUN=1")
	}
	if s.label == "" {
		return errors.New("launchd label cannot be empty")
	}
	if s.plistPath == "" {
		return errors.New("launchd plist path cannot be empty")
	}
	if s.programPath == "" {
		return errors.New("launchd program path cannot be empty")
	}

	absProgram, err := filepath.Abs(s.programPath)
	if err != nil {
		return fmt.Errorf("resolve program path: %w", err)
	}
	if _, err := os.Stat(absProgram); err != nil {
		return fmt.Errorf("program binary %q: %w", absProgram, err)
	}

	if err := os.MkdirAll(filepath.Dir(s.plistPath), 0o755); err != nil {
		return fmt.Errorf("create launchd dir: %w", err)
	}

	body := plistXML(s.label, absProgram)
	if err := os.WriteFile(s.plistPath, []byte(body), 0o644); err != nil {
		return fmt.Errorf("write plist: %w", err)
	}

	_, _, _ = runLaunchctl(ctx, "bootout", fmt.Sprintf("%s/%s", s.domain, s.label))
	if _, stderr, err := runLaunchctl(ctx, "bootstrap", s.domain, s.plistPath); err != nil {
		return fmt.Errorf("launchctl bootstrap: %w (%s)", err, stderr)
	}

	s.status.Installed = true
	s.status.Running = true
	s.status.LastRun = time.Now()
	return nil
}

func (s *Service) Uninstall(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.dryRun {
		_ = os.Remove(s.dryRunMarkerPath())
		s.active = false
		s.status.Installed = false
		s.status.Running = false
		s.status.LastRun = time.Now()
		return nil
	}
	if os.Geteuid() != 0 {
		return errors.New("launchd uninstall requires root privileges; run with sudo or set FOCUS_DRY_RUN=1")
	}

	_, _, _ = runLaunchctl(ctx, "bootout", fmt.Sprintf("%s/%s", s.domain, s.label))
	if err := os.Remove(s.plistPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove plist: %w", err)
	}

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

func (s *Service) Status(ctx context.Context) (scheduler.Status, error) {
	s.mu.RLock()
	cached := s.status
	s.mu.RUnlock()

	if s.dryRun {
		if _, err := os.Stat(s.dryRunMarkerPath()); err == nil {
			cached.Installed = true
			cached.Running = true
			cached.LastRun = time.Now()
			return cached, nil
		}
		return scheduler.Status{
			Backend: cached.Backend,
		}, nil
	}

	st := scheduler.Status{
		Backend: cached.Backend,
	}
	if _, err := os.Stat(s.plistPath); err == nil {
		st.Installed = true
	}

	_, _, err := runLaunchctl(ctx, "print", fmt.Sprintf("%s/%s", s.domain, s.label))
	if err == nil {
		st.Running = true
		st.LastRun = time.Now()
	}
	return st, nil
}

func runLaunchctl(ctx context.Context, args ...string) (string, string, error) {
	cmd := exec.CommandContext(ctx, "launchctl", args...)
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return string(out), string(ee.Stderr), err
		}
		return string(out), "", err
	}
	return string(out), "", nil
}

func plistXML(label, programPath string) string {
	escapedLabel := xmlEscape(label)
	escapedProgram := xmlEscape(programPath)
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>` + escapedLabel + `</string>
  <key>ProgramArguments</key>
  <array>
    <string>` + escapedProgram + `</string>
    <string>daemon</string>
    <string>reconcile</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>StartInterval</key>
  <integer>60</integer>
  <key>StandardOutPath</key>
  <string>/var/log/focus-cli.log</string>
  <key>StandardErrorPath</key>
  <string>/var/log/focus-cli.err.log</string>
</dict>
</plist>
`
}

func xmlEscape(v string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&apos;",
	)
	return replacer.Replace(v)
}

func (s *Service) dryRunMarkerPath() string {
	return s.plistPath + dryRunMarkerSuffix
}
