//go:build testing

package systems

import (
	"strings"
	"testing"
	"time"

	"github.com/henrygd/beszel/internal/entities/security"
	"github.com/stretchr/testify/require"
)

func TestSecuritySourceStatusSnapshots(t *testing.T) {
	sys := &System{}
	now := time.Unix(1000, 0)
	report := &security.Report{
		ScannedAt:          900,
		Incomplete:         true,
		HostLogStatus:      "incomplete",
		UnavailableSources: []string{"web"},
		RecentGaps:         []security.SourceGap{{Source: "web", Time: 800, Reason: "cursor_missing"}},
	}
	sys.updateSecurityStatus(true, report, now)
	report.UnavailableSources[0] = "changed"
	report.RecentGaps[0].Source = "changed"
	status := sys.SecuritySourceStatus()
	require.Equal(t, []string{"web"}, status.UnavailableSources)
	require.Equal(t, "web", status.RecentGaps[0].Source)
	require.EqualValues(t, 1000, status.ReceivedAt)
	sys.updateSecurityStatus(true, report, now.Add(time.Minute))
	require.EqualValues(t, 1000, sys.SecuritySourceStatus().ReceivedAt, "repeated cached scans must not look fresh")
	report.ScannedAt++
	sys.updateSecurityStatus(true, report, now.Add(time.Minute))
	require.EqualValues(t, 1060, sys.SecuritySourceStatus().ReceivedAt)
	sys.updateSecurityStatus(false, nil, now)
	require.Nil(t, sys.SecuritySourceStatus())
}

func TestSecuritySourceStatusBounds(t *testing.T) {
	sys := &System{}
	large := strings.Repeat("x", 1024)
	report := &security.Report{HostLogStatus: large, DockerStatus: large}
	for range security.MaxReportedSources + 1 {
		report.UnavailableSources = append(report.UnavailableSources, large)
		report.RecentGaps = append(report.RecentGaps, security.SourceGap{Source: large, Reason: large})
	}
	sys.updateSecurityStatus(true, report, time.Now())
	status := sys.SecuritySourceStatus()
	require.Len(t, status.UnavailableSources, security.MaxReportedSources)
	require.Len(t, status.RecentGaps, security.MaxReportedSources)
	require.Less(t, len(status.RecentGaps[0].Source), len(large))
	require.Less(t, len(status.UnavailableSources[0]), len(large))
	require.Empty(t, status.HostLogStatus)
	require.Empty(t, status.DockerStatus)
	require.Empty(t, status.RecentGaps[0].Reason)
}
