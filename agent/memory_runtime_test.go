//go:build testing

package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func stubRuntimeCgroup(t *testing.T, m memoryMetrics, ok bool) {
	t.Helper()
	orig := runtimeCgroupMemoryMetrics
	t.Cleanup(func() { runtimeCgroupMemoryMetrics = orig })
	runtimeCgroupMemoryMetrics = func(uint64) (memoryMetrics, bool) { return m, ok }
}

func TestApplyRuntimeMemoryLimit(t *testing.T) {
	const hostTotal = uint64(128) << 30 // /proc/meminfo inside an LXC shows the host

	t.Run("cgroup accounting used when runtime total corroborates", func(t *testing.T) {
		stubRuntimeCgroup(t, memoryMetrics{Total: 268435456, Used: 120000000, BuffCache: 80000000}, true)
		a := &Agent{runtimeMemoryTotal: 268435456}
		m := memoryMetrics{Total: hostTotal, Used: 40 << 30, BuffCache: 70 << 30}
		a.applyRuntimeMemoryLimit(&m, hostTotal)
		assert.Equal(t, memoryMetrics{Total: 268435456, Used: 120000000, BuffCache: 80000000}, m)
	})

	t.Run("tighter cgroup limit wins over runtime total", func(t *testing.T) {
		stubRuntimeCgroup(t, memoryMetrics{Total: 268435456, Used: 90000000, BuffCache: 10000000}, true)
		a := &Agent{runtimeMemoryTotal: 536870912}
		m := memoryMetrics{Total: hostTotal, Used: 40 << 30, BuffCache: 70 << 30}
		a.applyRuntimeMemoryLimit(&m, hostTotal)
		assert.Equal(t, uint64(268435456), m.Total)
		assert.Equal(t, uint64(90000000), m.Used)
	})

	t.Run("scales host usage without cgroup accounting", func(t *testing.T) {
		stubRuntimeCgroup(t, memoryMetrics{}, false)
		a := &Agent{runtimeMemoryTotal: 268435456}
		m := memoryMetrics{Total: hostTotal, Used: hostTotal / 2, BuffCache: hostTotal / 4}
		a.applyRuntimeMemoryLimit(&m, hostTotal)
		assert.Equal(t, uint64(268435456), m.Total)
		assert.InEpsilon(t, float64(m.Total)/2, float64(m.Used), 0.01)
		assert.InEpsilon(t, float64(m.Total)/4, float64(m.BuffCache), 0.01)
	})

	t.Run("unlimited cgroup (total = host) falls back to scaling", func(t *testing.T) {
		stubRuntimeCgroup(t, memoryMetrics{Total: hostTotal, Used: 1, BuffCache: 1}, true)
		a := &Agent{runtimeMemoryTotal: 268435456}
		m := memoryMetrics{Total: hostTotal, Used: hostTotal / 2}
		a.applyRuntimeMemoryLimit(&m, hostTotal)
		assert.Equal(t, uint64(268435456), m.Total)
		assert.InEpsilon(t, float64(m.Total)/2, float64(m.Used), 0.01)
	})

	t.Run("no runtime total leaves host figures untouched", func(t *testing.T) {
		stubRuntimeCgroup(t, memoryMetrics{Total: 1, Used: 1}, true)
		a := &Agent{}
		m := memoryMetrics{Total: hostTotal, Used: 1000, BuffCache: 2000}
		a.applyRuntimeMemoryLimit(&m, hostTotal)
		assert.Equal(t, memoryMetrics{Total: hostTotal, Used: 1000, BuffCache: 2000}, m)
	})

	t.Run("runtime total within 1% of host total is ignored", func(t *testing.T) {
		stubRuntimeCgroup(t, memoryMetrics{}, false)
		a := &Agent{runtimeMemoryTotal: 137000000000}
		m := memoryMetrics{Total: hostTotal, Used: 1000, BuffCache: 2000}
		a.applyRuntimeMemoryLimit(&m, hostTotal)
		assert.Equal(t, hostTotal, m.Total)
	})
}
