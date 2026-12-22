//go:build testing

package hub_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/henrygd/beszel/internal/entities/security"
	beszelTests "github.com/henrygd/beszel/internal/tests"
	"github.com/stretchr/testify/require"
)

func TestSecurityStatusEndpoint(t *testing.T) {
	hub, handler := firstUserTestMux(t)
	t.Cleanup(hub.Cleanup)
	owner, err := beszelTests.CreateUserWithRole(hub, "security@example.com", "password123", "user")
	require.NoError(t, err)
	token, err := owner.NewAuthToken()
	require.NoError(t, err)
	record, err := beszelTests.CreateRecord(hub, "systems", map[string]any{"name": "secured", "host": "127.0.0.1", "users": []string{owner.Id}})
	require.NoError(t, err)
	system, err := hub.GetSystemManager().GetSystem(record.Id)
	require.NoError(t, err)
	system.StopUpdater()
	_, err = beszelTests.CreateRecord(hub, "alerts", map[string]any{"name": "Security", "system": record.Id, "user": owner.Id})
	require.NoError(t, err)
	system.SetSecurityStatusForTesting(&security.Report{
		ScannedAt:          100,
		Incomplete:         true,
		HostLogStatus:      "available",
		DockerStatus:       "unavailable",
		UnavailableSources: []string{"web"},
		RecentGaps:         []security.SourceGap{{Source: "web", Time: 99, Reason: "cursor_missing"}},
		Findings:           []security.Finding{{IPs: []string{"203.0.113.8"}}},
	}, time.Unix(101, 0))
	req := httptest.NewRequest(http.MethodGet, "/api/beszel/security/status?system="+record.Id, nil)
	req.Header.Set("Authorization", token)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	require.JSONEq(t, `{"enabled":true,"status":{"scannedAt":100,"receivedAt":101,"incomplete":true,"hostLogStatus":"available","dockerStatus":"unavailable","unavailableSources":["web"],"recentGaps":[{"source":"web","time":99,"reason":"cursor_missing"}]}}`, response.Body.String())
	require.NotContains(t, response.Body.String(), "203.0.113.8")
}
