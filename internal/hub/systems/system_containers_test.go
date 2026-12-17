//go:build testing

package systems

import (
	"testing"
	"time"

	"github.com/henrygd/beszel/internal/entities/container"
	"github.com/henrygd/beszel/internal/entities/system"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateRecordsContainerCount(t *testing.T) {
	sys, app := newTestSystemWithHub(t)
	for _, tc := range []struct {
		name       string
		containers []*container.Stats
		issues     int
	}{
		{name: "no containers"},
		{
			name: "count unhealthy and crashed containers",
			containers: []*container.Stats{
				{Id: "healthy", Status: "Up 1 hour", Health: container.DockerHealthHealthy},
				{Id: "unhealthy", Status: "Up 1 hour", Health: container.DockerHealthUnhealthy},
				{Id: "crashed", Status: "Exited (1) 1 hour ago"},
				{Id: "stopped", Status: "Exited (0) 1 hour ago"},
			},
			issues: 2,
		},
		{name: "containers removed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := time.Now().Unix()
			data := &system.CombinedData{
				Info:       system.Info{Cpu: 12.5, LastSeen: 1},
				Containers: tc.containers,
			}
			_, err := sys.createRecords(data)
			require.NoError(t, err)
			record, err := app.FindRecordById("systems", sys.Id)
			require.NoError(t, err)
			var info map[string]any
			require.NoError(t, record.UnmarshalJSONField("info", &info))
			if len(tc.containers) > 0 {
				assert.EqualValues(t, len(tc.containers), info["cn"])
			} else {
				assert.NotContains(t, info, "cn")
			}
			if tc.issues > 0 {
				assert.EqualValues(t, tc.issues, info["ci"])
			} else {
				assert.NotContains(t, info, "ci")
			}
			var systemInfo system.Info
			require.NoError(t, record.UnmarshalJSONField("info", &systemInfo))
			assert.GreaterOrEqual(t, systemInfo.LastSeen, before)
			assert.LessOrEqual(t, systemInfo.LastSeen, time.Now().Unix())
		})
	}
}
