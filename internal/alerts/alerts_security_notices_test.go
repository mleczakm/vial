//go:build testing

package alerts

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/henrygd/beszel/internal/entities/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecurityNoticesCooldown(t *testing.T) {
	var notices securityNotices
	alert := CachedAlertData{Id: "a"}
	scan := []security.Finding{{Rule: security.RuleWebScan, Source: "web"}}
	now := time.Now()

	fresh := notices.claim(alert, scan, now)
	require.Len(t, fresh, 1)
	assert.Empty(t, notices.claim(alert, scan, now), "another poll cannot claim an in-flight batch")
	notices.finish(alert.Id, fresh, now, nil)
	// a constant attack is notified once, however long it lasts
	for range 24 {
		now = now.Add(time.Hour)
		assert.Empty(t, notices.claim(alert, scan, now))
	}
	// and again only after it has been gone for the cooldown
	now = now.Add(securityNoticeCooldown - time.Minute)
	assert.Empty(t, notices.claim(alert, scan, now))
	now = now.Add(securityNoticeCooldown)
	assert.Empty(t, notices.claim(alert, nil, now))
	assert.Empty(t, notices.byAlert, "nothing is kept for quiet alerts")
	assert.Len(t, notices.claim(alert, scan, now), 1)
}

func TestSecurityNoticesCanRetryAfterFailure(t *testing.T) {
	var notices securityNotices
	alert := CachedAlertData{Id: "a"}
	finding := security.Finding{Rule: security.RuleSSHLoginAfterFailures, Critical: true, IPs: []string{"203.0.113.4"}}
	now := time.Now()
	fresh := notices.claim(alert, []security.Finding{finding}, now)
	assert.Len(t, fresh, 1)
	notices.finish(alert.Id, fresh, now, errors.New("failed"))
	assert.Empty(t, notices.claim(alert, []security.Finding{finding}, now.Add(time.Second)))
	fresh = notices.claim(alert, []security.Finding{finding}, now.Add(time.Minute))
	require.Len(t, fresh, 1)
	notices.finish(alert.Id, fresh, now.Add(time.Minute), errors.New("failed"))
	assert.Empty(t, notices.claim(alert, []security.Finding{finding}, now.Add(2*time.Minute)))
	fresh = notices.claim(alert, []security.Finding{finding}, now.Add(3*time.Minute))
	require.Len(t, fresh, 1)
	notices.finish(alert.Id, fresh, now.Add(3*time.Minute), nil)
	assert.Empty(t, notices.claim(alert, []security.Finding{finding}, now.Add(4*time.Minute)))
}

func TestSecurityNoticesFourthCriticalAddress(t *testing.T) {
	var notices securityNotices
	alert := CachedAlertData{Id: "a"}
	var findings []security.Finding
	for i := 1; i <= 4; i++ {
		findings = append(findings, security.Finding{Rule: security.RuleSSHLoginAfterFailures, Critical: true, IPs: []string{fmt.Sprintf("203.0.113.%d", i)}})
		fresh := notices.claim(alert, findings, time.Now())
		require.Len(t, fresh, 1)
		assert.Equal(t, findings[i-1].IPs, fresh[0].IPs)
		notices.finish(alert.Id, fresh, time.Now(), nil)
	}
}

func TestSecurityNoticesRetryAfterEmptyScan(t *testing.T) {
	var notices securityNotices
	alert := CachedAlertData{Id: "a"}
	now := time.Now()
	scan := []security.Finding{{Rule: security.RuleWebScan, Source: "web"}}
	fresh := notices.claim(alert, scan, now)
	require.Len(t, fresh, 1)
	notices.finish(alert.Id, fresh, now, errors.New("failed"))
	alert.Triggered = true
	assert.Empty(t, notices.claim(alert, nil, now.Add(time.Second)))
	fresh = notices.claim(alert, scan, now.Add(time.Minute))
	require.Len(t, fresh, 1)
	notices.finish(alert.Id, fresh, now.Add(time.Minute), errors.New("failed"))
	notices.claim(alert, nil, now.Add(7*time.Hour))
	assert.Empty(t, notices.byAlert)
}

func TestSecurityNoticesLegacyAddressesRetryIndependently(t *testing.T) {
	var notices securityNotices
	alert := CachedAlertData{Id: "a"}
	now := time.Now()
	f := security.Finding{Rule: security.RuleSSHLoginAfterFailures, Critical: true, IPs: []string{"203.0.113.1"}}
	fresh := notices.claim(alert, []security.Finding{f}, now)
	require.Len(t, fresh, 1)
	notices.finish(alert.Id, fresh, now, nil)
	f.IPs = append(f.IPs, "203.0.113.2")
	fresh = notices.claim(alert, []security.Finding{f}, now)
	require.Len(t, fresh, 1)
	assert.Equal(t, []string{"203.0.113.2"}, fresh[0].IPs)
	notices.finish(alert.Id, fresh, now, errors.New("failed"))
	fresh = notices.claim(alert, []security.Finding{f}, now.Add(time.Minute))
	require.Len(t, fresh, 1)
	assert.Equal(t, []string{"203.0.113.2"}, fresh[0].IPs)
	notices.forget(alert.Id)
	notices.finish(alert.Id, fresh, now, nil)
	assert.Empty(t, notices.byAlert)
}
