//go:build testing

package alerts

import (
	"testing"
	"time"

	"github.com/henrygd/beszel/internal/entities/security"
	"github.com/stretchr/testify/assert"
)

func TestSecurityNoticesCooldown(t *testing.T) {
	var notices securityNotices
	alert := CachedAlertData{Id: "a"}
	scan := []security.Finding{{Rule: security.RuleWebScan, Source: "web"}}
	now := time.Now()

	assert.Len(t, notices.claim(alert, scan, now), 1)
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
	assert.Empty(t, notices.sent, "nothing is kept for quiet alerts")
	assert.Len(t, notices.claim(alert, scan, now), 1)
}
