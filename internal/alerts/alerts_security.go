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
	securityRetryMin     = time.Minute
	securityRetryMax     = 15 * time.Minute
)

// securityNotices remembers which findings each alert has already notified about.
// It is kept in memory only; see HandleSecurityAlerts for what happens on restart.
type securityNotices struct {
	sync.Mutex
	byAlert map[string]map[securityFindingKey]*securityNotice
}

type securityFindingKey struct {
	rule       security.Rule
	source, ip string
}

type securityNotice struct {
	lastSeen  time.Time
	inFlight  bool
	delivered bool
	nextRetry time.Time
	delay     time.Duration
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
	return am.handleSecurityAlerts(systemRecord, data, time.Now())
}

func (am *AlertManager) handleSecurityAlerts(systemRecord *core.Record, data *system.CombinedData, now time.Time) error {
	// A nil report means the agent has not scanned, so the state is unknown.
	if data == nil || data.Security == nil {
		return nil
	}
	findings := data.Security.Findings
	var result error
	for _, alertData := range am.alertsCache.GetAlertsByName(systemRecord.Id, alertNameSecurity) {
		if triggered := len(findings) > 0; triggered != alertData.Triggered && (triggered || !data.Security.Incomplete) {
			if err := am.setAlertTriggered(alertData, triggered); err != nil {
				result = errors.Join(result, err)
				continue
			}
		}
		fresh := am.securityNotices.claim(alertData, findings, now)
		// Every claimed finding must actually be included in a notification.
		for len(fresh) > 0 {
			batch := fresh[:min(len(fresh), securityMaxListed)]
			err := am.sendSecurityAlert(systemRecord.GetString("name"), alertData, batch)
			am.securityNotices.finish(alertData.Id, batch, now, err)
			if err != nil {
				result = errors.Join(result, err)
			}
			fresh = fresh[len(batch):]
		}
	}
	return result
}

// A login from a new address is a separate incident. Ordinary findings are
// deduplicated by rule and source, even if the top addresses change.
func noticeKey(f security.Finding) securityFindingKey {
	key := securityFindingKey{rule: f.Rule, source: f.Source}
	if f.Critical && len(f.IPs) > 0 {
		key.ip = f.IPs[0]
	}
	return key
}

// claim reserves a finding while delivery is in flight. Failed deliveries remain
// eligible for retry even if an incomplete report temporarily omits the finding.
func (n *securityNotices) claim(alert CachedAlertData, findings []security.Finding, now time.Time) []security.Finding {
	n.Lock()
	defer n.Unlock()

	notices, known := n.byAlert[alert.Id]
	for key, notice := range notices {
		if !notice.inFlight && now.Sub(notice.lastSeen) >= securityNoticeCooldown {
			delete(notices, key)
		}
	}
	if len(findings) == 0 {
		if len(notices) == 0 {
			delete(n.byAlert, alert.Id)
		}
		return nil
	}
	if !known {
		if n.byAlert == nil {
			n.byAlert = make(map[string]map[securityFindingKey]*securityNotice)
		}
		notices = make(map[securityFindingKey]*securityNotice)
		n.byAlert[alert.Id] = notices
	}

	var fresh []security.Finding
	reserve := func(f security.Finding) {
		key := noticeKey(f)
		notice := notices[key]
		if notice == nil {
			// On hub restart, repeat only critical findings of an existing incident.
			notice = &securityNotice{delivered: !known && alert.Triggered && !f.Critical}
			notices[key] = notice
		}
		notice.lastSeen = now
		if notice.delivered || notice.inFlight || now.Before(notice.nextRetry) {
			return
		}
		notice.inFlight = true
		fresh = append(fresh, f)
	}
	for _, finding := range findings {
		if finding.Critical && len(finding.IPs) > 1 {
			// Older agents can group several logins. A failure for one new IP
			// must not reset the cooldown for the others.
			for _, ip := range finding.IPs {
				finding.IPs = []string{ip}
				reserve(finding)
			}
		} else {
			reserve(finding)
		}
	}
	return fresh
}

func (n *securityNotices) finish(alertID string, batch []security.Finding, now time.Time, err error) {
	n.Lock()
	defer n.Unlock()
	for _, finding := range batch {
		notice := n.byAlert[alertID][noticeKey(finding)]
		if notice == nil { // the alert was deleted during delivery
			continue
		}
		notice.inFlight = false
		if err == nil {
			notice.delivered = true
			notice.delay = 0
			notice.nextRetry = time.Time{}
		} else {
			notice.delay = min(max(2*notice.delay, securityRetryMin), securityRetryMax)
			notice.nextRetry = now.Add(notice.delay)
		}
	}
}

func (n *securityNotices) forget(alertID string) {
	n.Lock()
	defer n.Unlock()
	delete(n.byAlert, alertID)
}

func (am *AlertManager) sendSecurityAlert(systemName string, alertData CachedAlertData, findings []security.Finding) error {
	critical := false
	var message strings.Builder
	for i, finding := range findings {
		critical = critical || finding.Critical
		if i > 0 {
			message.WriteByte('\n')
		}
		message.WriteString(describeSecurityFinding(finding))
	}

	title := fmt.Sprintf("Suspicious activity on %s \U0001F6E1\uFE0F", systemName) // Shield emoji
	if critical {
		title = fmt.Sprintf("Possible break-in on %s \U0001F6A8", systemName) // Police light emoji
	}
	return am.sendAlert(AlertMessageData{
		UserID:   alertData.UserID,
		SystemID: alertData.SystemID,
		Title:    title,
		Message:  message.String(),
		Link:     am.hub.MakeLink("system", alertData.SystemID),
		LinkText: "View " + systemName,
	}, true)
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
