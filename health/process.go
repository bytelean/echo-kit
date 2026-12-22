// Package health provides cross-platform snapshots of the current process.
package health

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

type Status struct {
	Name        string    `json:"name"`
	PID         int       `json:"pid"`
	Status      string    `json:"status"`
	Version     string    `json:"version"`
	CPUPercent  float64   `json:"cpu_percent"`
	MemoryBytes uint64    `json:"memory_bytes"`
	StartedAt   time.Time `json:"started_at"`
}

type Monitor struct {
	mu        sync.Mutex
	name      string
	version   string
	proc      *process.Process
	cached    Status
	sampledAt time.Time
}

// New creates an on-demand process monitor. An empty version defaults to "dev".
func New(name, version string) *Monitor {
	if version == "" {
		version = "dev"
	}
	return &Monitor{name: name, version: version}
}

// Snapshot serializes sampling and caches results for two seconds. CPU usage is
// zero on the first sample and measured between samples thereafter.
func (m *Monitor) Snapshot(ctx context.Context) (Status, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.sampledAt.IsZero() && time.Since(m.sampledAt) < 2*time.Second {
		return m.cached, nil
	}
	if m.proc == nil {
		proc, err := process.NewProcessWithContext(ctx, int32(os.Getpid()))
		if err != nil {
			return Status{}, fmt.Errorf("open current process: %w", err)
		}
		m.proc = proc
	}
	started, err := m.proc.CreateTimeWithContext(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("read process start time: %w", err)
	}
	memory, err := m.proc.MemoryInfoWithContext(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("read process memory usage: %w", err)
	}
	cpu, err := m.proc.PercentWithContext(ctx, 0)
	if err != nil {
		return Status{}, fmt.Errorf("read process CPU usage: %w", err)
	}
	m.cached = Status{Name: m.name, PID: int(m.proc.Pid), Status: "running", Version: m.version, CPUPercent: cpu, MemoryBytes: memory.RSS, StartedAt: time.UnixMilli(started).UTC()}
	m.sampledAt = time.Now()
	return m.cached, nil
}
