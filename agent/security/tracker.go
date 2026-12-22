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
	maxGroups         = 256
	maxCriticalGroups = 64
	maxIPsPerGroup    = 256
	maxReportedIPs    = 3

	// sshFailuresBeforeLogin is how many failures make a following login suspicious.
	sshFailuresBeforeLogin = 5
	maxSSHUsers            = 4096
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
	// SynFlood records a match only after two consecutive high samples.
	entity.RuleSynFlood: {perIP: 1, total: 1},
}

// counter holds event counts for the current and previous bucket.
type counter struct{ cur, prev uint32 }

func (c counter) sum() uint32 { return c.cur + c.prev }

type groupKey struct {
	rule    entity.Rule
	source  string
	loginIP netip.Addr // each suspicious login address has its own count and hold time
}

type sshUserKey struct {
	source string
	ip     netip.Addr
	user   string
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
	groups         map[groupKey]*group
	criticalGroups int
	limited        bool
	bucketStart    time.Time
	scratch        [maxTargetLen]byte // decoded request target of the current line
	synHigh        bool
	sshUsers       map[sshUserKey]counter
}

// NewTracker returns an empty tracker.
func NewTracker() *Tracker {
	return &Tracker{groups: make(map[groupKey]*group)}
}

// Advance ages counters. Call it once before processing a batch of lines.
func (t *Tracker) Advance(now time.Time) {
	t.limited = false
	elapsed := now.Sub(t.bucketStart)
	if elapsed < bucketDuration {
		return
	}
	t.bucketStart = now
	stale := elapsed >= Window
	if stale {
		t.synHigh = false
	}
	for key, c := range t.sshUsers {
		if c = c.rotate(stale); c.sum() == 0 {
			delete(t.sshUsers, key)
		} else {
			t.sshUsers[key] = c
		}
	}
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
			if rules[key.rule].critical {
				t.criticalGroups--
			}
		}
	}
}

func (t *Tracker) sshFailure(source string, ip netip.Addr, user string) {
	t.Add(entity.RuleSSHBruteForce, source, ip)
	if user == "" {
		return
	}
	key := sshUserKey{source, ip, user}
	c, ok := t.sshUsers[key]
	if !ok && len(t.sshUsers) >= maxSSHUsers {
		t.limited = true
		return
	}
	if t.sshUsers == nil {
		t.sshUsers = make(map[sshUserKey]counter)
	}
	c.cur++
	t.sshUsers[key] = c
}

func (c counter) rotate(stale bool) counter {
	if stale {
		return counter{}
	}
	return counter{prev: c.cur}
}

// Add records one event. ip may be the zero Addr if it is unknown.
func (t *Tracker) Add(rule entity.Rule, source string, ip netip.Addr) {
	key := groupKey{rule: rule, source: source}
	if rule == entity.RuleSSHLoginAfterFailures {
		key.loginIP = ip
	}
	g := t.groups[key]
	if g == nil {
		// Reserve separate bounded capacity for critical findings.
		if rules[rule].critical {
			if t.criticalGroups >= maxCriticalGroups {
				t.limited = true
				return
			}
			t.criticalGroups++
		} else if len(t.groups)-t.criticalGroups >= maxGroups {
			t.limited = true
			return
		}
		g = &group{}
		t.groups[key] = g
	}
	g.total.cur++
	if !ip.IsValid() || key.loginIP.IsValid() {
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

// Report evaluates every rule and returns a new report that the tracker does not modify later.
func (t *Tracker) Report(now time.Time) *entity.Report {
	report := &entity.Report{Incomplete: t.limited}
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
			if key.loginIP.IsValid() {
				g.finding.IPs = []string{key.loginIP.String()}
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
		return cmp.Or(cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Source, b.Source), slices.Compare(a.IPs, b.IPs))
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
	var top [maxReportedIPs]netip.Addr
	n := 0
	for ip := range g.ips {
		pos := 0
		for pos < n && (g.ips[top[pos]].sum() > g.ips[ip].sum() ||
			g.ips[top[pos]].sum() == g.ips[ip].sum() && top[pos].Compare(ip) < 0) {
			pos++
		}
		if pos == len(top) {
			continue
		}
		if n < len(top) {
			n++
		}
		copy(top[pos+1:n], top[pos:n-1])
		top[pos] = ip
	}
	if n == 0 {
		return nil
	}
	out := make([]string, n)
	for i, ip := range top[:n] {
		out[i] = ip.String()
	}
	return out
}
