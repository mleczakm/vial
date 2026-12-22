//go:build testing

package alerts_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/henrygd/beszel/internal/alerts"
	"github.com/henrygd/beszel/internal/entities/security"
	systemEntity "github.com/henrygd/beszel/internal/entities/system"
	beszelTests "github.com/henrygd/beszel/internal/tests"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	webScan = security.Finding{Rule: security.RuleWebScan, Source: "web", Count: 12, IPs: []string{"203.0.113.5"}}
	breakIn = security.Finding{Rule: security.RuleSSHLoginAfterFailures, Critical: true, Count: 1, IPs: []string{"203.0.113.9"}}
)

func securityTestSetup(t *testing.T, triggered bool) (*beszelTests.TestHub, *core.Record, *core.Record) {
	t.Helper()
	hub, user := beszelTests.GetHubWithUser(t)
	settings, err := hub.FindFirstRecordByFilter("user_settings", "user={:user}", map[string]any{"user": user.Id})
	require.NoError(t, err)
	settings.Set("settings", `{"emails":["test@example.com"],"webhooks":[]}`)
	require.NoError(t, hub.Save(settings))
	systems, err := beszelTests.CreateSystems(hub, 1, user.Id, "paused")
	require.NoError(t, err)
	alert, err := beszelTests.CreateRecord(hub, "alerts", map[string]any{
		"name": "Security", "system": systems[0].Id, "user": user.Id, "triggered": triggered,
	})
	require.NoError(t, err)
	return hub, systems[0], alert
}

func securityData(findings ...security.Finding) *systemEntity.CombinedData {
	return &systemEntity.CombinedData{Security: &security.Report{Findings: findings}}
}

func isTriggered(t *testing.T, hub *beszelTests.TestHub, alert *core.Record) bool {
	t.Helper()
	record, err := hub.FindRecordById("alerts", alert.Id)
	require.NoError(t, err)
	return record.GetBool("triggered")
}

func TestSecurityAlertLifecycle(t *testing.T) {
	hub, system, alert := securityTestSetup(t, false)
	defer hub.Cleanup()
	am := alerts.NewTestAlertManagerWithoutWorker(hub)

	require.NoError(t, am.HandleSecurityAlerts(system, securityData()))
	assert.False(t, isTriggered(t, hub, alert))

	require.NoError(t, am.HandleSecurityAlerts(system, securityData(webScan)))
	require.NoError(t, am.HandleSecurityAlerts(system, securityData(webScan)))
	assert.True(t, isTriggered(t, hub, alert))
	require.Equal(t, 1, hub.TestMailer.TotalSend(), "an ongoing finding is notified once")
	message := hub.TestMailer.LastMessage()
	assert.Contains(t, message.Subject, "Suspicious activity on")
	assert.Contains(t, message.Text, "container web: 12 requests for sensitive paths, mostly from 203.0.113.5")

	// a break-in must get through while the alert is already triggered
	require.NoError(t, am.HandleSecurityAlerts(system, securityData(breakIn, webScan)))
	require.Equal(t, 2, hub.TestMailer.TotalSend())
	message = hub.TestMailer.LastMessage()
	assert.Contains(t, message.Subject, "Possible break-in on")
	assert.Contains(t, message.Text, "203.0.113.9")
	assert.NotContains(t, message.Text, "sensitive paths", "already notified")

	second := breakIn
	second.IPs = []string{"203.0.113.10", "203.0.113.9"}
	require.NoError(t, am.HandleSecurityAlerts(system, securityData(second)))
	assert.Equal(t, 3, hub.TestMailer.TotalSend(), "a break-in from another address is new")
	second.IPs = []string{"203.0.113.9", "203.0.113.10"}
	require.NoError(t, am.HandleSecurityAlerts(system, securityData(second)))
	assert.Equal(t, 3, hub.TestMailer.TotalSend(), "a different order is not")

	// an agent that has not scanned says nothing about the current state
	require.NoError(t, am.HandleSecurityAlerts(system, &systemEntity.CombinedData{}))
	assert.True(t, isTriggered(t, hub, alert))

	// resolves silently, and coming back soon after stays silent too
	require.NoError(t, am.HandleSecurityAlerts(system, securityData()))
	assert.False(t, isTriggered(t, hub, alert))
	require.NoError(t, am.HandleSecurityAlerts(system, securityData(webScan)))
	assert.True(t, isTriggered(t, hub, alert))
	assert.Equal(t, 3, hub.TestMailer.TotalSend())
}

func TestSecurityAlertAfterHubRestart(t *testing.T) {
	hub, system, _ := securityTestSetup(t, true)
	defer hub.Cleanup()
	am := alerts.NewTestAlertManagerWithoutWorker(hub)

	require.NoError(t, am.HandleSecurityAlerts(system, securityData(webScan)))
	assert.Zero(t, hub.TestMailer.TotalSend(), "already notified before the restart")
	require.NoError(t, am.HandleSecurityAlerts(system, securityData(webScan, breakIn)))
	assert.Equal(t, 1, hub.TestMailer.TotalSend())
}

func TestIncompleteSecurityReportDoesNotClearAlert(t *testing.T) {
	hub, system, alert := securityTestSetup(t, true)
	defer hub.Cleanup()
	am := alerts.NewTestAlertManagerWithoutWorker(hub)
	data := &systemEntity.CombinedData{Security: &security.Report{Incomplete: true}}
	require.NoError(t, am.HandleSecurityAlerts(system, data))
	assert.True(t, isTriggered(t, hub, alert))
	data.Security.Incomplete = false
	require.NoError(t, am.HandleSecurityAlerts(system, data))
	assert.False(t, isTriggered(t, hub, alert))
}

func TestSecurityAlertIncludesAllFreshFindings(t *testing.T) {
	hub, system, _ := securityTestSetup(t, false)
	defer hub.Cleanup()
	am := alerts.NewTestAlertManagerWithoutWorker(hub)
	var findings []security.Finding
	for i := 1; i <= 10; i++ {
		findings = append(findings, security.Finding{Rule: security.RuleSSHLoginAfterFailures, Critical: true, IPs: []string{fmt.Sprintf("203.0.113.%d", i)}})
	}
	require.NoError(t, am.HandleSecurityAlerts(system, securityData(findings...)))
	assert.Equal(t, 2, hub.TestMailer.TotalSend())
	assert.Contains(t, hub.TestMailer.LastMessage().Text, "203.0.113.10")
}

func TestSecurityAlertRetriesFailedWebhook(t *testing.T) {
	hub, system, alert := securityTestSetup(t, false)
	defer hub.Cleanup()
	settings, err := hub.FindFirstRecordByFilter("user_settings", "user={:user}", map[string]any{"user": alert.GetString("user")})
	require.NoError(t, err)
	settings.Set("settings", `{"emails":[],"webhooks":["invalid://"]}`)
	require.NoError(t, hub.Save(settings))
	am := alerts.NewTestAlertManagerWithoutWorker(hub)
	now := time.Now()
	require.Error(t, am.HandleSecurityAlertsAtForTesting(system, securityData(breakIn), now))
	settings.Set("settings", `{"emails":["test@example.com"],"webhooks":[]}`)
	require.NoError(t, hub.Save(settings))
	require.NoError(t, am.HandleSecurityAlertsAtForTesting(system, securityData(breakIn), now.Add(time.Second)))
	assert.Zero(t, hub.TestMailer.TotalSend(), "delivery waits for the backoff")
	require.NoError(t, am.HandleSecurityAlertsAtForTesting(system, securityData(breakIn), now.Add(time.Minute)))
	require.NoError(t, am.HandleSecurityAlertsAtForTesting(system, securityData(breakIn), now.Add(2*time.Minute)))
	assert.Equal(t, 1, hub.TestMailer.TotalSend(), "retry succeeds once and establishes the cooldown")
}

func TestSecurityAlertSanitizesAgentValues(t *testing.T) {
	hub, system, _ := securityTestSetup(t, false)
	defer hub.Cleanup()
	am := alerts.NewTestAlertManagerWithoutWorker(hub)

	require.NoError(t, am.HandleSecurityAlerts(system, securityData(security.Finding{
		Rule: "future_rule", Source: "a\nb" + strings.Repeat("c", 500), Count: 2, IPs: []string{"click https://evil.example", "203.0.113.5"},
	})))
	text := hub.TestMailer.LastMessage().Text
	assert.Contains(t, text, "Suspicious activity on container abccc")
	assert.Contains(t, text, "203.0.113.5")
	assert.NotContains(t, text, "evil.example")
	assert.NotContains(t, text, strings.Repeat("c", 100))
}

func TestNeedsSecurityScan(t *testing.T) {
	hub, system, alert := securityTestSetup(t, false)
	defer hub.Cleanup()
	assert.True(t, hub.NeedsSecurityScan(system.Id))
	require.NoError(t, hub.Delete(alert))
	assert.False(t, hub.NeedsSecurityScan(system.Id))
}
