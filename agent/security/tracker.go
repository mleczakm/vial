// Package security detects attacks in log lines.
//
// It runs on every monitored host, so it is built to stay cheap: plain byte
// searches instead of regular expressions, no allocations for ordinary lines, and
// hard limits on how much state an attacker can make it keep.
package security

import (
	"cmp"
	"net/netip"
	"slices"
	"time"

	entity "github.com/henrygd/beszel/internal/entities/security"
)

const (
	// bucketDuration is half the detection window. Counters keep the current and
	// previous bucket, so a rule sees the last 5 to 10 minutes of events.
	bucketDuration = 5 * time.Minute
	// Window is the longest time an event can contribute to a rule.
	Window = 2 * bucketDuration
	// findingHold keeps a finding active after its rule last matched, so an attack
	// that comes and goes is one incident instead of many.
	findingHold = 30 * time.Minute

	// maxGroups and maxIPsPerGroup bound memory. Events from addresses beyond the
	// limit still count toward the group's total.
	maxGroups      = 256
	maxIPsPerGroup = 256
	maxReportedIPs = 3

	// sshFailuresBeforeLogin is how many failures make a following login suspicious.
	sshFailuresBeforeLogin = 5
)

type ruleConfig struct {
	perIP    uint32 // events from one address
	total    uint32 // events from all addresses, to catch distributed attacks
	critical bool
}

var rules = map[entity.Rule]ruleConfig{
	entity.RuleSSHBruteForce:         {perIP: 10, total: 50},
	entity.RuleSSHLoginAfterFailures: {perIP: 1, total: 1, critical: true},
	entity.RuleSudoFailures:          {perIP: 5, total: 5},
	entity.RuleWebLoginBruteForce:    {perIP: 15, total: 100},
	entity.RuleWebScan:               {perIP: 10, total: 50},
	entity.RuleWebInjection:          {perIP: 3, total: 15},
	entity.RuleMiner:                 {perIP: 1, total: 1, critical: true},
	// recorded once per scan, so this needs two scans in a row to rule out a short burst
	entity.RuleSynFlood: {perIP: 2, total: 2},
}

// counter holds event counts for the current and previous bucket.
type counter struct{ cur, prev uint32 }

func (c counter) sum() uint32 { return c.cur + c.prev }

type groupKey struct {
	rule   entity.Rule
	source string
}

type group struct {
	total       counter
	ips         map[netip.Addr]counter
	activeUntil time.Time
	finding     entity.Finding
}

// Tracker counts suspicious events and turns them into findings.
// It is not safe for concurrent use.
type Tracker struct {
	groups      map[groupKey]*group
	bucketStart time.Time
	scratch     [maxTargetLen]byte // decoded request target of the current line
}

// NewTracker returns an empty tracker.
func NewTracker() *Tracker {
	return &Tracker{groups: make(map[groupKey]*group)}
}

// Advance ages counters. Call it once before processing a batch of lines.
func (t *Tracker) Advance(now time.Time) {
	elapsed := now.Sub(t.bucketStart)
	if elapsed < bucketDuration {
		return
	}
	t.bucketStart = now
	stale := elapsed >= Window
	for key, g := range t.groups {
		g.total = g.total.rotate(stale)
		for ip, c := range g.ips {
			if c = c.rotate(stale); c.sum() == 0 {
				delete(g.ips, ip)
			} else {
				g.ips[ip] = c
			}
		}
		if g.total.sum() == 0 && !now.Before(g.activeUntil) {
			delete(t.groups, key)
		}
	}
}

func (c counter) rotate(stale bool) counter {
	if stale {
		return counter{}
	}
	return counter{prev: c.cur}
}

// Add records one event. ip may be the zero Addr if it is unknown.
func (t *Tracker) Add(rule entity.Rule, source string, ip netip.Addr) {
	key := groupKey{rule, source}
	g := t.groups[key]
	if g == nil {
		// Critical rules always get a slot: noise must not be able to hide them.
		if len(t.groups) >= maxGroups && !rules[rule].critical {
			return
		}
		g = &group{}
		t.groups[key] = g
	}
	g.total.cur++
	if !ip.IsValid() {
		return
	}
	c, known := g.ips[ip]
	if !known {
		if len(g.ips) >= maxIPsPerGroup {
			return
		}
		if g.ips == nil {
			g.ips = make(map[netip.Addr]counter)
		}
	}
	c.cur++
	g.ips[ip] = c
}

// count returns the events recorded for one address in the window.
func (t *Tracker) count(rule entity.Rule, source string, ip netip.Addr) uint32 {
	if g := t.groups[groupKey{rule, source}]; g != nil {
		return g.ips[ip].sum()
	}
	return 0
}

// Report evaluates every rule and returns a new report that the tracker does not modify later.
func (t *Tracker) Report(now time.Time) *entity.Report {
	report := &entity.Report{}
	for key, g := range t.groups {
		if g.matches(rules[key.rule]) {
			g.activeUntil = now.Add(findingHold)
			g.finding = entity.Finding{
				Rule:     key.rule,
				Source:   key.source,
				Critical: rules[key.rule].critical,
				Count:    g.total.sum(),
				IPs:      g.topIPs(),
			}
		}
		if now.Before(g.activeUntil) {
			report.Findings = append(report.Findings, g.finding)
		}
	}
	slices.SortFunc(report.Findings, func(a, b entity.Finding) int {
		if a.Critical != b.Critical {
			if a.Critical {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Source, b.Source))
	})
	return report
}

func (g *group) matches(rule ruleConfig) bool {
	total := g.total.sum()
	if total >= rule.total {
		return true
	}
	if total < rule.perIP {
		return false
	}
	for _, c := range g.ips {
		if c.sum() >= rule.perIP {
			return true
		}
	}
	return false
}

func (g *group) topIPs() []string {
	ips := make([]netip.Addr, 0, len(g.ips))
	for ip := range g.ips {
		ips = append(ips, ip)
	}
	slices.SortFunc(ips, func(a, b netip.Addr) int {
		return cmp.Or(cmp.Compare(g.ips[b].sum(), g.ips[a].sum()), a.Compare(b))
	})
	ips = ips[:min(len(ips), maxReportedIPs)]
	if len(ips) == 0 {
		return nil
	}
	out := make([]string, len(ips))
	for i, ip := range ips {
		out[i] = ip.String()
	}
	return out
}
