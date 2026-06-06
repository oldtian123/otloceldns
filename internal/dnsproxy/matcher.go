package dnsproxy

import (
	"sort"
	"strings"

	"otlocaldns/internal/config"
)

type MatchResult struct {
	Matched bool
	Domain  string
	IP      string
	Kind    string
}

type Matcher struct {
	exact     map[string]config.Rule
	wildcards []wildcardRule
}

type wildcardRule struct {
	rule   config.Rule
	suffix string
	order  int
}

func NewMatcher(rules []config.Rule) *Matcher {
	m := &Matcher{
		exact:     map[string]config.Rule{},
		wildcards: []wildcardRule{},
	}

	for i, rule := range rules {
		rule.Domain = config.NormalizeDomain(rule.Domain)
		if strings.HasPrefix(rule.Domain, "*.") {
			m.wildcards = append(m.wildcards, wildcardRule{
				rule:   rule,
				suffix: strings.TrimPrefix(rule.Domain, "*."),
				order:  i,
			})
			continue
		}
		m.exact[rule.Domain] = rule
	}

	sort.SliceStable(m.wildcards, func(i, j int) bool {
		if len(m.wildcards[i].suffix) == len(m.wildcards[j].suffix) {
			return m.wildcards[i].order < m.wildcards[j].order
		}
		return len(m.wildcards[i].suffix) > len(m.wildcards[j].suffix)
	})

	return m
}

func (m *Matcher) Match(domain string) MatchResult {
	name := config.NormalizeDomain(domain)
	if rule, ok := m.exact[name]; ok {
		return MatchResult{
			Matched: true,
			Domain:  rule.Domain,
			IP:      rule.IP,
			Kind:    "exact",
		}
	}

	for _, wildcard := range m.wildcards {
		if name != wildcard.suffix && strings.HasSuffix(name, "."+wildcard.suffix) {
			return MatchResult{
				Matched: true,
				Domain:  wildcard.rule.Domain,
				IP:      wildcard.rule.IP,
				Kind:    "wildcard",
			}
		}
	}

	return MatchResult{}
}
