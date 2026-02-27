package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type MemoryStats struct {
	MemoryUsagePercent  float64 `json:"memoryUsagePercent"`
	MemoryUsedGB        float64 `json:"memoryUsedGb"`
	MemoryTotalGB       float64 `json:"memoryTotalGb"`
	AvailableGB         float64 `json:"availableGb"`
	AvailablePercent    float64 `json:"availablePercent"`
	SwapUsagePercent    float64 `json:"swapUsagePercent"`
	SwapUsedGB          float64 `json:"swapUsedGb"`
	SwapTotalGB         float64 `json:"swapTotalGb"`
	PageFaultsPerSec    int64   `json:"pageFaultsPerSec"`
	PageFaultsChange    int64   `json:"pageFaultsChange"`
}

type MemoryOverview struct {
	UsedGB    float64 `json:"usedGb"`
	CacheGB   float64 `json:"cacheGb"`
	BuffersGB float64 `json:"buffersGb"`
	FreeGB    float64 `json:"freeGb"`
	TotalGB   float64 `json:"totalGb"`
}

type MemoryTimelinePoint struct {
	Timestamp     string  `json:"timestamp"`
	UsedPercent   float64 `json:"usedPercent"`
	CachePercent  float64 `json:"cachePercent"`
	BufferPercent float64 `json:"bufferPercent"`
}

type MemoryBreakdown struct {
	Category   string  `json:"category"`
	SizeGB     float64 `json:"sizeGb"`
	Percentage float64 `json:"percentage"`
	Status     string  `json:"status"`
}

type TopMemoryProcess struct {
	PID           int     `json:"pid"`
	ProcessName   string  `json:"processName"`
	User          string  `json:"user"`
	MemoryRSS     int64   `json:"memoryRss"`
	VirtualMemory int64   `json:"virtualMemory"`
	Shared        int64   `json:"shared"`
	MemoryPercent float64 `json:"memoryPercent"`
}

type SwapDetails struct {
	TotalGB     float64 `json:"totalGb"`
	UsedGB      float64 `json:"usedGb"`
	FreeGB      float64 `json:"freeGb"`
	UsedPercent float64 `json:"usedPercent"`
	SwapInKB    int64   `json:"swapInKb"`
	SwapOutKB   int64   `json:"swapOutKb"`
	Swappiness  int     `json:"swappiness"`
}

type MemoryPerformance struct {
	PageFaultsPerSec  int64   `json:"pageFaultsPerSec"`
	MajorFaultsPerSec int64   `json:"majorFaultsPerSec"`
	CacheHitRate      float64 `json:"cacheHitRate"`
	MemoryPressure    string  `json:"memoryPressure"`
}

type MemoryUsageData struct {
	Stats       MemoryStats            `json:"stats"`
	Overview    MemoryOverview         `json:"overview"`
	Timeline    []MemoryTimelinePoint  `json:"timeline"`
	Breakdown   []MemoryBreakdown      `json:"breakdown"`
	TopProcesses []TopMemoryProcess    `json:"topProcesses"`
	SwapDetails SwapDetails            `json:"swapDetails"`
	Performance MemoryPerformance      `json:"performance"`
	LastUpdate  string                 `json:"lastUpdate"`
}
