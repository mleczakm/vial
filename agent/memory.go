package agent

import (
	"runtime"

	"github.com/henrygd/beszel/agent/utils"
	"github.com/henrygd/beszel/agent/zfs"
	"github.com/henrygd/beszel/internal/entities/system"
	"github.com/shirou/gopsutil/v4/mem"
)

// memoryMetrics holds byte counters. For cgroups, Used excludes file cache,
// while retaining shared memory/tmpfs. BuffCache is the subtracted file cache.
type memoryMetrics struct {
	Total, Used, BuffCache uint64
}

var memoryVirtualMemory = mem.VirtualMemory
var memorySwapMemory = mem.SwapMemory
var memoryGOOS = runtime.GOOS

// hostSwap returns total and free swap bytes. gopsutil's VirtualMemory only
// fills swap fields on Linux, so on every other OS they come from SwapMemory.
func hostSwap(v *mem.VirtualMemoryStat) (total, free uint64) {
	if v.SwapTotal == 0 && memoryGOOS != "linux" {
		if s, err := memorySwapMemory(); err == nil {
			return s.Total, s.Free
		}
	}
	return v.SwapTotal, v.SwapFree
}

func (a *Agent) updateMemoryStats(stats *system.Stats) {
	v, err := memoryVirtualMemory()
	var hostTotal uint64
	if err == nil {
		hostTotal = v.Total
		// Swap retains its existing /proc/meminfo source in both memory paths (SwapMemory on non-Linux).
		swapTotal, swapFree := hostSwap(v)
		stats.SwapBytes = [2]uint64{swapTotal, saturatingSub(swapTotal, swapFree)}
		// TODO: stop populating deprecated GB fields once hubs < 0.21.1 are no longer supported
		stats.Swap = utils.BytesToGigabytes(stats.SwapBytes[0])
		stats.SwapUsed = utils.BytesToGigabytes(stats.SwapBytes[1])
	}

	var arcSize uint64
	metrics, fromCgroup := containerMemoryMetrics(hostTotal, a.forceUseCgroup)
	if !fromCgroup {
		if err != nil {
			return
		}
		used, cacheBuff, _ := calculateHostMemoryUsage(v, a.memCalc == "htop")
		metrics = memoryMetrics{Total: v.Total, Used: used, BuffCache: cacheBuff}
		// Host ARC must not be subtracted from container-scoped accounting.
		if a.zfs && canSubtractZfsArc() {
			if size, _ := zfs.ARCSize(); size > 0 && size < metrics.Used {
				arcSize = size
				metrics.Used -= arcSize
			}
		}
		// When the container runtime says this environment is smaller than
		// /proc/meminfo, the agent is a container on a bigger host (e.g. Docker
		// inside an unprivileged LXC). Report the container, not the host.
		a.applyRuntimeMemoryLimit(&metrics, hostTotal)
	}

	stats.MemBytes = [4]uint64{metrics.Total, metrics.Used, metrics.BuffCache, arcSize}
	// TODO: stop populating deprecated GB fields once hubs < 0.21.1 are no longer supported
	stats.Mem = utils.BytesToGigabytes(metrics.Total)
	stats.MemUsed = utils.BytesToGigabytes(metrics.Used)
	stats.MemBuffCache = utils.BytesToGigabytes(metrics.BuffCache)
	stats.MemZfsArc = utils.BytesToGigabytes(arcSize)
	if metrics.Total > 0 {
		stats.MemPct = utils.TwoDecimals(float64(metrics.Used) / float64(metrics.Total) * 100)
	}
	if a.systemDetails.MemoryTotal != metrics.Total {
		a.updateSystemDetails(func(details *system.Details) {
			details.MemoryTotal = metrics.Total
		})
	}
}

// runtimeMemoryLimitMargin ignores a runtime-reported total within 1% of the
// /proc/meminfo total, so a normal host is never rescaled.
const runtimeMemoryLimitMarginNum, runtimeMemoryLimitMarginDen = 99, 100

// runtimeCgroupMemoryMetrics reads cgroup memory accounting for the
// runtime-limit path; a variable so tests can stub it.
var runtimeCgroupMemoryMetrics = func(hostTotal uint64) (memoryMetrics, bool) {
	return containerMemoryMetrics(hostTotal, true)
}

// applyRuntimeMemoryLimit rewrites host memory figures when the Docker/Podman
// daemon reports a smaller total than /proc/meminfo. That mismatch means the
// agent runs inside a guest (LXC / Proxmox) whose procfs describes the
// physical host. With a delegated cgroup memory controller the cgroup gives
// exact usage; otherwise the host figures are scaled to the runtime total.
// Ported from henrygd/beszel#2285.
func (a *Agent) applyRuntimeMemoryLimit(m *memoryMetrics, hostTotal uint64) {
	runtimeTotal := a.runtimeMemoryTotal
	if hostTotal == 0 || runtimeTotal == 0 ||
		runtimeTotal*runtimeMemoryLimitMarginDen >= hostTotal*runtimeMemoryLimitMarginNum {
		return
	}
	if cg, ok := runtimeCgroupMemoryMetrics(hostTotal); ok && cg.Total > 0 && cg.Total <= runtimeTotal {
		used := min(cg.Used, cg.Total)
		m.Total, m.Used, m.BuffCache = cg.Total, used, min(cg.BuffCache, cg.Total-used)
		return
	}
	// No per-cgroup accounting (Docker in an unprivileged LXC without
	// delegation). Only the total is trustworthy, so scale usage to keep the
	// ratio plausible. Exact usage needs cgroup delegation or the binary agent.
	ratio := float64(runtimeTotal) / float64(hostTotal)
	m.Total = runtimeTotal
	m.Used = min(uint64(float64(m.Used)*ratio), runtimeTotal)
	m.BuffCache = min(uint64(float64(m.BuffCache)*ratio), runtimeTotal-m.Used)
}
