//go:build !linux

package agent

func canSubtractZfsArc() bool { return true }

func (*Agent) cgroupMemoryMetrics(uint64, bool) (memoryMetrics, bool) {
	return memoryMetrics{}, false
}

func containerMemoryMetrics(uint64, bool) (memoryMetrics, bool) {
	return memoryMetrics{}, false
}
