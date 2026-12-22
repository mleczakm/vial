package alerts

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/henrygd/beszel/internal/entities/security"
	"github.com/henrygd/beszel/internal/entities/system"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// alertNameSecurity is the alerts.name value for the security alert.
const alertNameSecurity = "Security"

const (
	// securityNoticeCooldown is how long a finding must be gone before it is
	// notified again. Internet-facing hosts are probed constantly.
	securityNoticeCooldown = 6 * time.Hour
	// securityMaxListed caps the findings described in one notification.
	securityMaxListed = 8
	// securityMaxSourceLen caps a container name in a notification.
	securityMaxSourceLen = 64
)

// securityNotices remembers which findings each alert has already notified about.
// It is kept in memory only; see HandleSecurityAlerts for what happens on restart.
type securityNotices struct {
	sync.Mutex
	sent map[string]map[string]time.Time // alert ID -> finding key -> last time it was reported
}

// NeedsSecurityScan reports whether any user has a security alert for the system.
// Agents only scan logs when asked, so systems without the alert pay nothing.
func (am *AlertManager) NeedsSecurityScan(systemID string) bool {
	return len(am.alertsCache.GetAlertsByName(systemID, alertNameSecurity)) > 0
}

// HandleSecurityAlerts notifies about new security findings.
//
// Unlike other binary alerts, a triggered alert can notify again: a scan that has
// been running for hours must not hide a break-in. Each finding is notified once,
// and again only after it has been gone for the cooldown. Clearing is silent, because an attack that stops is not evidence
// that nothing happened.
func (am *AlertManager) HandleSecurityAlerts(systemRecord *core.Record, data *system.CombinedData) error {
	// A nil report means the agent has not scanned, so the state is unknown.
	if data == nil || data.Security == nil {
		return nil
	}
	findings := data.Security.Findings
	now := time.Now()
	var result error
	for _, alertData := range am.alertsCache.GetAlertsByName(systemRecord.Id, alertNameSecurity) {
		fresh := am.securityNotices.claim(alertData, findings, now)
		if triggered := len(findings) > 0; triggered != alertData.Triggered {
			if err := am.setAlertTriggered(alertData, triggered); err != nil {
				am.securityNotices.release(alertData.Id, fresh)
				result = errors.Join(result, err)
				continue
			}
		}
		if len(fresh) == 0 {
			continue
		}
		if err := am.sendSecurityAlert(systemRecord.GetString("name"), alertData, fresh); err != nil {
			result = errors.Join(result, err)
		}
	}
	return result
}

// claim returns the findings that should be notified now and marks them as sent.
func (n *securityNotices) claim(alertData CachedAlertData, findings []security.Finding, now time.Time) []security.Finding {
	n.Lock()
	defer n.Unlock()

	sent, known := n.sent[alertData.Id]
	if len(findings) == 0 && !known {
		return nil
	}
	if !known {
		if n.sent == nil {
			n.sent = make(map[string]map[string]time.Time)
		}
		sent = make(map[string]time.Time)
		n.sent[alertData.Id] = sent
	}
	for key, at := range sent {
		if now.Sub(at) >= securityNoticeCooldown {
			delete(sent, key)
		}
	}
	if len(findings) == 0 && len(sent) == 0 {
		delete(n.sent, alertData.Id)
		return nil
	}

	var fresh []security.Finding
	for _, finding := range findings {
		isNew := false
		for _, key := range securityFindingKeys(finding) {
			if _, ok := sent[key]; !ok {
				isNew = true
			}
			sent[key] = now
		}
		if !isNew {
			continue
		}
		// If the alert is triggered but nothing is remembered, the hub restarted
		// during an incident that was already notified. Repeat only what matters most.
		if !known && alertData.Triggered && !finding.Critical {
			continue
		}
		fresh = append(fresh, finding)
	}
	return fresh
}

func (n *securityNotices) release(alertID string, findings []security.Finding) {
	n.Lock()
	defer n.Unlock()
	for _, finding := range findings {
		for _, key := range securityFindingKeys(finding) {
			delete(n.sent[alertID], key)
		}
	}
}

// securityFindingKeys identifies a finding for deduplication. Addresses only count
// for critical findings: attackers rotate them, but a login from another address
// is a separate break-in.
func securityFindingKeys(finding security.Finding) []string {
	key := string(finding.Rule) + "|" + finding.Source
	if !finding.Critical || len(finding.IPs) == 0 {
		return []string{key}
	}
	keys := make([]string, len(finding.IPs))
	for i, ip := range finding.IPs {
		keys[i] = key + "|" + ip
	}
	return keys
}

func (am *AlertManager) sendSecurityAlert(systemName string, alertData CachedAlertData, findings []security.Finding) error {
	critical := false
	var message strings.Builder
	for i, finding := range findings {
		critical = critical || finding.Critical
		if i == securityMaxListed {
			fmt.Fprintf(&message, "\n…and %d more", len(findings)-i)
			break
		}
		if i > 0 {
			message.WriteByte('\n')
		}
		message.WriteString(describeSecurityFinding(finding))
	}

	title := fmt.Sprintf("Suspicious activity on %s \U0001F6E1\uFE0F", systemName) // Shield emoji
	if critical {
		title = fmt.Sprintf("Possible break-in on %s \U0001F6A8", systemName) // Police light emoji
	}
	return am.SendAlert(AlertMessageData{
		UserID:   alertData.UserID,
		SystemID: alertData.SystemID,
		Title:    title,
		Message:  message.String(),
		Link:     am.hub.MakeLink("system", alertData.SystemID),
		LinkText: "View " + systemName,
	})
}

// describeSecurityFinding writes one notification line. Values come from the agent,
// so anything that is not a plain name, number or address is dropped.
func describeSecurityFinding(finding security.Finding) string {
	where := "the host"
	if finding.Source != security.HostSource {
		where = "container " + sanitizeSecuritySource(finding.Source)
	}
	var ips []string
	for _, ip := range finding.IPs {
		if addr, err := netip.ParseAddr(ip); err == nil && len(ips) < 3 {
			ips = append(ips, addr.WithZone("").String())
		}
	}
	from := ""
	if len(ips) > 0 {
		from = ", mostly from " + strings.Join(ips, ", ")
	}

	switch finding.Rule {
	case security.RuleSSHBruteForce:
		return fmt.Sprintf("SSH brute force on %s: %d failed logins%s", where, finding.Count, from)
	case security.RuleSSHLoginAfterFailures:
		return fmt.Sprintf("SSH password login on %s succeeded after repeated failures from %s. If this wasn't you, treat the system as compromised.", where, strings.Join(ips, ", "))
	case security.RuleSudoFailures:
		return fmt.Sprintf("Repeated sudo or su failures on %s: %d wrong passwords", where, finding.Count)
	case security.RuleWebLoginBruteForce:
		return fmt.Sprintf("Web login brute force on %s: %d rejected logins%s", where, finding.Count, from)
	case security.RuleWebScan:
		return fmt.Sprintf("Vulnerability scan on %s: %d requests for sensitive paths%s", where, finding.Count, from)
	case security.RuleWebInjection:
		return fmt.Sprintf("Injection attempts on %s: %d requests%s", where, finding.Count, from)
	case security.RuleMiner:
		return fmt.Sprintf("Cryptocurrency miner output in the logs of %s. If you don't run a miner there, treat it as compromised.", where)
	case security.RuleSynFlood:
		return fmt.Sprintf("Unusually many half-open TCP connections on %s, possibly a SYN flood", where)
	}
	return fmt.Sprintf("Suspicious activity on %s: %d events%s", where, finding.Count, from)
}

func sanitizeSecuritySource(source string) string {
	source = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return -1
		}
		return r
	}, source)
	if runes := []rune(source); len(runes) > securityMaxSourceLen {
		return string(runes[:securityMaxSourceLen]) + "…"
	}
	return source
}
