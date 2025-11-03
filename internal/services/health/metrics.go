package health

import (
	"runtime"
	"sync"
	"time"
)

// SystemMetrics contains comprehensive system health metrics
type SystemMetrics struct {
	mu        sync.RWMutex
	Timestamp time.Time `json:"timestamp"`

	// CPU metrics
	CPU CPUMetrics `json:"cpu"`

	// Memory metrics
	Memory MemoryMetrics `json:"memory"`

	// Runtime metrics
	Runtime RuntimeMetrics `json:"runtime"`

	// Network metrics
	Network NetworkMetrics `json:"network"`

	// Application metrics
	Application ApplicationMetrics `json:"application"`

	// Historical data
	History []MetricsSnapshot `json:"history,omitempty"`
}

// CPUMetrics contains CPU usage information
type CPUMetrics struct {
	Usage     float64 `json:"usage"`       // CPU usage percentage
	LoadAvg1  float64 `json:"load_avg_1"`  // 1-minute load average
	LoadAvg5  float64 `json:"load_avg_5"`  // 5-minute load average
	LoadAvg15 float64 `json:"load_avg_15"` // 15-minute load average
	Cores     int     `json:"cores"`       // Number of CPU cores
}

// MemoryMetrics contains memory usage information
type MemoryMetrics struct {
	// System memory
	TotalBytes   int64   `json:"total_bytes"`
	UsedBytes    int64   `json:"used_bytes"`
	FreeBytes    int64   `json:"free_bytes"`
	UsagePercent float64 `json:"usage_percent"`

	// Go runtime memory
	HeapBytes  int64     `json:"heap_bytes"`
	StackBytes int64     `json:"stack_bytes"`
	AllocBytes int64     `json:"alloc_bytes"`
	GCCount    uint32    `json:"gc_count"`
	LastGCTime time.Time `json:"last_gc_time"`
}

// RuntimeMetrics contains Go runtime information
type RuntimeMetrics struct {
	Goroutines int           `json:"goroutines"`
	Version    string        `json:"version"`
	GOOS       string        `json:"goos"`
	GOARCH     string        `json:"goarch"`
	Uptime     time.Duration `json:"uptime"`
	StartTime  time.Time     `json:"start_time"`
}

// NetworkMetrics contains network-related metrics
type NetworkMetrics struct {
	BytesReceived   int64 `json:"bytes_received"`
	BytesSent       int64 `json:"bytes_sent"`
	PacketsReceived int64 `json:"packets_received"`
	PacketsSent     int64 `json:"packets_sent"`
	ErrorsReceived  int64 `json:"errors_received"`
	ErrorsSent      int64 `json:"errors_sent"`
	DroppedReceived int64 `json:"dropped_received"`
	DroppedSent     int64 `json:"dropped_sent"`
}

// ApplicationMetrics contains application-specific metrics
type ApplicationMetrics struct {
	RequestsPerSecond   float64                `json:"requests_per_second"`
	AverageResponseTime time.Duration          `json:"average_response_time"`
	ErrorRate           float64                `json:"error_rate"`
	ActiveConnections   int                    `json:"active_connections"`
	TotalRequests       int64                  `json:"total_requests"`
	TotalErrors         int64                  `json:"total_errors"`
	CustomMetrics       map[string]interface{} `json:"custom_metrics,omitempty"`
}

// MetricsSnapshot represents a point-in-time metrics snapshot
type MetricsSnapshot struct {
	Timestamp   time.Time          `json:"timestamp"`
	CPU         CPUMetrics         `json:"cpu"`
	Memory      MemoryMetrics      `json:"memory"`
	Runtime     RuntimeMetrics     `json:"runtime"`
	Network     NetworkMetrics     `json:"network"`
	Application ApplicationMetrics `json:"application"`
}

// MetricsCollector handles collection of various metrics
type MetricsCollector struct {
	startTime time.Time
	mu        sync.RWMutex
}

// NewSystemMetrics creates a new SystemMetrics instance
func NewSystemMetrics() *SystemMetrics {
	return &SystemMetrics{
		Timestamp: time.Now(),
		Runtime: RuntimeMetrics{
			StartTime: time.Now(),
			Version:   runtime.Version(),
			GOOS:      runtime.GOOS,
			GOARCH:    runtime.GOARCH,
		},
		History: make([]MetricsSnapshot, 0),
	}
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		startTime: time.Now(),
	}
}

// Clone creates a deep copy of SystemMetrics
func (sm *SystemMetrics) Clone() *SystemMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	clone := &SystemMetrics{
		Timestamp:   sm.Timestamp,
		CPU:         sm.CPU,
		Memory:      sm.Memory,
		Runtime:     sm.Runtime,
		Network:     sm.Network,
		Application: sm.Application,
		History:     make([]MetricsSnapshot, len(sm.History)),
	}

	copy(clone.History, sm.History)

	if sm.Application.CustomMetrics != nil {
		clone.Application.CustomMetrics = make(map[string]interface{})
		for k, v := range sm.Application.CustomMetrics {
			clone.Application.CustomMetrics[k] = v
		}
	}

	return clone
}

// UpdateMemoryStats updates memory metrics from runtime.MemStats
func (sm *SystemMetrics) UpdateMemoryStats(memStats runtime.MemStats) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.Memory.HeapBytes = int64(memStats.HeapInuse)
	sm.Memory.StackBytes = int64(memStats.StackInuse)
	sm.Memory.AllocBytes = int64(memStats.Alloc)
	sm.Memory.GCCount = memStats.NumGC

	if memStats.NumGC > 0 {
		sm.Memory.LastGCTime = time.Unix(0, int64(memStats.LastGC))
	}

	// Calculate system memory (this would need platform-specific implementation)
	sm.updateSystemMemory()
}

// UpdateCPUStats updates CPU metrics (platform-specific implementation needed)
func (sm *SystemMetrics) UpdateCPUStats() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// This is a placeholder - real implementation would use platform-specific
	// system calls or libraries to get actual CPU usage
	sm.CPU.Cores = runtime.NumCPU()

	// For now, we'll simulate CPU usage based on goroutines as a rough indicator
	numGoroutines := runtime.NumGoroutine()
	sm.CPU.Usage = float64(numGoroutines) / float64(sm.CPU.Cores) * 10.0
	if sm.CPU.Usage > 100.0 {
		sm.CPU.Usage = 100.0
	}
}

// UpdateRuntimeStats updates runtime metrics
func (sm *SystemMetrics) UpdateRuntimeStats() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.Runtime.Goroutines = runtime.NumGoroutine()
	sm.Runtime.Uptime = time.Since(sm.Runtime.StartTime)
}

// UpdateNetworkStats updates network metrics
func (sm *SystemMetrics) UpdateNetworkStats(stats NetworkMetrics) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.Network = stats
}

// UpdateApplicationStats updates application metrics
func (sm *SystemMetrics) UpdateApplicationStats(stats ApplicationMetrics) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.Application = stats
}

// AddCustomMetric adds a custom application metric
func (sm *SystemMetrics) AddCustomMetric(name string, value interface{}) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.Application.CustomMetrics == nil {
		sm.Application.CustomMetrics = make(map[string]interface{})
	}

	sm.Application.CustomMetrics[name] = value
}

// TakeSnapshot creates a snapshot of current metrics and adds it to history
func (sm *SystemMetrics) TakeSnapshot() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	snapshot := MetricsSnapshot{
		Timestamp:   time.Now(),
		CPU:         sm.CPU,
		Memory:      sm.Memory,
		Runtime:     sm.Runtime,
		Network:     sm.Network,
		Application: sm.Application,
	}

	sm.History = append(sm.History, snapshot)

	// Limit history size
	maxHistory := 100 // Keep last 100 snapshots
	if len(sm.History) > maxHistory {
		sm.History = sm.History[len(sm.History)-maxHistory:]
	}
}

// GetHistoryInRange returns metrics history within the specified time range
func (sm *SystemMetrics) GetHistoryInRange(start, end time.Time) []MetricsSnapshot {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	var result []MetricsSnapshot
	for _, snapshot := range sm.History {
		if snapshot.Timestamp.After(start) && snapshot.Timestamp.Before(end) {
			result = append(result, snapshot)
		}
	}

	return result
}

// GetAverageMetrics calculates average metrics over a time period
func (sm *SystemMetrics) GetAverageMetrics(duration time.Duration) MetricsSnapshot {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	since := time.Now().Add(-duration)
	var snapshots []MetricsSnapshot

	for _, snapshot := range sm.History {
		if snapshot.Timestamp.After(since) {
			snapshots = append(snapshots, snapshot)
		}
	}

	if len(snapshots) == 0 {
		return MetricsSnapshot{Timestamp: time.Now()}
	}

	// Calculate averages
	avg := MetricsSnapshot{Timestamp: time.Now()}
	count := float64(len(snapshots))

	for _, snapshot := range snapshots {
		avg.CPU.Usage += snapshot.CPU.Usage
		avg.Memory.UsagePercent += snapshot.Memory.UsagePercent
		avg.Application.RequestsPerSecond += snapshot.Application.RequestsPerSecond
		avg.Application.ErrorRate += snapshot.Application.ErrorRate
	}

	avg.CPU.Usage /= count
	avg.Memory.UsagePercent /= count
	avg.Application.RequestsPerSecond /= count
	avg.Application.ErrorRate /= count

	return avg
}

// updateSystemMemory updates system memory information (placeholder)
func (sm *SystemMetrics) updateSystemMemory() {
	// This would need platform-specific implementation
	// For now, we'll use Go runtime memory as a proxy
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Rough estimates based on Go memory
	sm.Memory.TotalBytes = int64(memStats.Sys)
	sm.Memory.UsedBytes = int64(memStats.Alloc)
	sm.Memory.FreeBytes = sm.Memory.TotalBytes - sm.Memory.UsedBytes

	if sm.Memory.TotalBytes > 0 {
		sm.Memory.UsagePercent = float64(sm.Memory.UsedBytes) / float64(sm.Memory.TotalBytes) * 100.0
	}
}

// Collect gathers all current system metrics
func (mc *MetricsCollector) Collect() *SystemMetrics {
	metrics := NewSystemMetrics()

	// Update all metric categories
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	metrics.UpdateMemoryStats(memStats)
	metrics.UpdateCPUStats()
	metrics.UpdateRuntimeStats()
	metrics.Timestamp = time.Now()

	return metrics
}

// GetMetricsSummary returns a summary of key metrics
func (sm *SystemMetrics) GetMetricsSummary() map[string]interface{} {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	return map[string]interface{}{
		"timestamp":        sm.Timestamp,
		"cpu_usage":        sm.CPU.Usage,
		"memory_usage_pct": sm.Memory.UsagePercent,
		"memory_used_mb":   sm.Memory.UsedBytes / (1024 * 1024),
		"goroutines":       sm.Runtime.Goroutines,
		"uptime_seconds":   sm.Runtime.Uptime.Seconds(),
		"gc_count":         sm.Memory.GCCount,
		"requests_per_sec": sm.Application.RequestsPerSecond,
		"error_rate":       sm.Application.ErrorRate,
	}
}
