package pfctl

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/supperdoggy/focus-cli/internal/domain/rules"
	"github.com/supperdoggy/focus-cli/internal/firewall"
)

type Manager struct {
	anchor string
	dryRun bool

	mu sync.RWMutex
}

func NewManager(anchor string, dryRun bool) *Manager {
	return &Manager{
		anchor: anchor,
		dryRun: dryRun,
	}
}

func (m *Manager) Apply(ctx context.Context, snapshot firewall.Snapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.dryRun {
		return nil
	}
	if err := requireRoot(); err != nil {
		return err
	}

	compiled, err := compileSnapshot(snapshot)
	if err != nil {
		return err
	}
	rulesText := renderRules(compiled)

	if _, _, err := runCommand(ctx, "", "pfctl", "-E"); err != nil {
		return fmt.Errorf("enable pf: %w", err)
	}

	if _, stderr, err := runCommand(ctx, rulesText, "pfctl", "-a", m.anchor, "-f", "-"); err != nil {
		return fmt.Errorf("load rules into anchor %q: %w (%s)", m.anchor, err, stderr)
	}

	return nil
}

func (m *Manager) Clear(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.dryRun {
		return nil
	}
	if err := requireRoot(); err != nil {
		return err
	}

	if _, stderr, err := runCommand(ctx, "", "pfctl", "-a", m.anchor, "-f", "-"); err != nil {
		return fmt.Errorf("clear anchor %q: %w (%s)", m.anchor, err, stderr)
	}
	return nil
}

func (m *Manager) Status(ctx context.Context) (firewall.Status, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	backend := "pfctl"
	if m.dryRun {
		backend = "pfctl-dry-run"
		return firewall.Status{Backend: backend}, nil
	}

	status := firewall.Status{
		Backend: backend,
	}

	out, stderr, err := runCommand(ctx, "", "pfctl", "-s", "info")
	if err != nil {
		if looksLikePermissionError(stderr) {
			return status, nil
		}
		return status, fmt.Errorf("pf status: %w", err)
	}
	enabled := strings.Contains(out, "Status: Enabled")
	status.Enabled = enabled

	anchorRules, stderr, err := runCommand(ctx, "", "pfctl", "-a", m.anchor, "-s", "rules")
	if err != nil {
		if strings.Contains(err.Error(), "No such file or directory") {
			return status, nil
		}
		if looksLikePermissionError(stderr) {
			return status, nil
		}
		return status, fmt.Errorf("read anchor rules: %w", err)
	}

	status.ActiveRule = countNonEmptyLines(anchorRules)
	if status.ActiveRule > 0 {
		status.LastApply = time.Now()
	}
	return status, nil
}

func requireRoot() error {
	if os.Geteuid() == 0 {
		return nil
	}
	return errors.New("this operation requires root privileges; run with sudo or set FOCUS_DRY_RUN=1")
}

func runCommand(ctx context.Context, stdin string, name string, args ...string) (string, string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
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

type compiledSnapshot struct {
	globalLock bool
	deny4      []string
	deny6      []string
	allow4     []string
	allow6     []string
}

func compileSnapshot(snapshot firewall.Snapshot) (compiledSnapshot, error) {
	deny4, deny6, err := compileRules(snapshot.DenyRules)
	if err != nil {
		return compiledSnapshot{}, fmt.Errorf("compile deny rules: %w", err)
	}
	allow4, allow6, err := compileRules(snapshot.AllowRules)
	if err != nil {
		return compiledSnapshot{}, fmt.Errorf("compile allow rules: %w", err)
	}

	return compiledSnapshot{
		globalLock: snapshot.GlobalLock,
		deny4:      deny4,
		deny6:      deny6,
		allow4:     allow4,
		allow6:     allow6,
	}, nil
}

func compileRules(input []rules.Rule) ([]string, []string, error) {
	ipv4 := map[string]struct{}{}
	ipv6 := map[string]struct{}{}

	for _, rule := range input {
		switch rule.Type {
		case rules.RuleTypeGlobal:
			continue
		case rules.RuleTypeIP:
			if ip := net.ParseIP(rule.Value); ip != nil {
				if ip.To4() != nil {
					ipv4[ip.String()] = struct{}{}
				} else {
					ipv6[ip.String()] = struct{}{}
				}
			}
		case rules.RuleTypeCIDR:
			ip, ipnet, err := net.ParseCIDR(rule.Value)
			if err != nil {
				return nil, nil, fmt.Errorf("invalid cidr %q: %w", rule.Value, err)
			}
			if ip.To4() != nil {
				ipv4[ipnet.String()] = struct{}{}
			} else {
				ipv6[ipnet.String()] = struct{}{}
			}
		case rules.RuleTypeDomain:
			ips, err := net.DefaultResolver.LookupIP(context.Background(), "ip", rule.Value)
			if err != nil {
				return nil, nil, fmt.Errorf("resolve domain %q: %w", rule.Value, err)
			}
			for _, ip := range ips {
				if ip.To4() != nil {
					ipv4[ip.String()] = struct{}{}
				} else {
					ipv6[ip.String()] = struct{}{}
				}
			}
		case rules.RuleTypePattern:
			return nil, nil, fmt.Errorf("pattern rule %q is not enforceable at pf table level yet", rule.Value)
		default:
			return nil, nil, fmt.Errorf("unsupported rule type %q", rule.Type)
		}
	}

	return sortedKeys(ipv4), sortedKeys(ipv6), nil
}

func sortedKeys(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for item := range set {
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}

func renderRules(c compiledSnapshot) string {
	var b strings.Builder
	now := time.Now().Format(time.RFC3339)
	b.WriteString("# Generated by focus-cli at ")
	b.WriteString(now)
	b.WriteString("\n")

	if len(c.allow4) > 0 {
		fmt.Fprintf(&b, "table <focus_allow4> persist { %s }\n", strings.Join(c.allow4, ", "))
		b.WriteString("pass out quick inet to <focus_allow4>\n")
	}
	if len(c.allow6) > 0 {
		fmt.Fprintf(&b, "table <focus_allow6> persist { %s }\n", strings.Join(c.allow6, ", "))
		b.WriteString("pass out quick inet6 to <focus_allow6>\n")
	}

	if c.globalLock {
		b.WriteString("block drop quick out inet all\n")
		b.WriteString("block drop quick out inet6 all\n")
		return b.String()
	}

	if len(c.deny4) > 0 {
		fmt.Fprintf(&b, "table <focus_deny4> persist { %s }\n", strings.Join(c.deny4, ", "))
		b.WriteString("block drop quick out inet to <focus_deny4>\n")
	}
	if len(c.deny6) > 0 {
		fmt.Fprintf(&b, "table <focus_deny6> persist { %s }\n", strings.Join(c.deny6, ", "))
		b.WriteString("block drop quick out inet6 to <focus_deny6>\n")
	}

	return b.String()
}

func countNonEmptyLines(v string) int {
	lines := strings.Split(v, "\n")
	count := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

func looksLikePermissionError(stderr string) bool {
	s := strings.ToLower(stderr)
	return strings.Contains(s, "permission denied") || strings.Contains(s, "operation not permitted")
}
