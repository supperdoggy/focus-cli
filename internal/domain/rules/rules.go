package rules

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
)

type RuleType string

const (
	RuleTypeDomain  RuleType = "domain"
	RuleTypeIP      RuleType = "ip"
	RuleTypeCIDR    RuleType = "cidr"
	RuleTypePattern RuleType = "pattern"
	RuleTypeGlobal  RuleType = "global"
)

type Rule struct {
	Type  RuleType
	Value string
}

var (
	errEmptyRule = errors.New("rule is empty")
	domainRe     = regexp.MustCompile(`^(?i:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+)\.?$`)
)

func Normalize(raw string) (Rule, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return Rule{}, errEmptyRule
	}

	if value == "*.*" {
		return Rule{Type: RuleTypeGlobal, Value: "*.*"}, nil
	}

	if ip := net.ParseIP(value); ip != nil {
		return Rule{Type: RuleTypeIP, Value: ip.String()}, nil
	}

	if _, ipNet, err := net.ParseCIDR(value); err == nil {
		return Rule{Type: RuleTypeCIDR, Value: ipNet.String()}, nil
	}

	if domainRe.MatchString(value) {
		return Rule{
			Type:  RuleTypeDomain,
			Value: strings.TrimSuffix(strings.ToLower(value), "."),
		}, nil
	}

	if _, err := regexp.Compile(value); err == nil {
		return Rule{Type: RuleTypePattern, Value: value}, nil
	}

	return Rule{}, fmt.Errorf("unsupported rule %q: expected domain, ip, cidr, regex pattern, or *.*", raw)
}

func IsGlobal(r Rule) bool {
	return r.Type == RuleTypeGlobal && r.Value == "*.*"
}
