package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type CPUStats struct {
	OverallUsage    float64 `json:"overallUsage"`
	UsageChange     float64 `json:"usageChange"`
	SystemLoad1m    float64 `json:"systemLoad1m"`
	CoresAvailable  int     `json:"coresAvailable"`
	UserCPU         float64 `json:"userCpu"`
	SystemCPU       float64 `json:"systemCpu"`
}

type CPUTimelinePoint struct {
	Timestamp string  `json:"timestamp"`
	Usage     float64 `json:"usage"`
	User      float64 `json:"user"`
	System    float64 `json:"system"`
}

type CPUCore struct {
	CoreID int     `json:"coreId"`
	Usage  float64 `json:"usage"`
	Status string  `json:"status"` // "low", "medium", "high"
}

type TopProcess struct {
	PID         int     `json:"pid"`
	ProcessName string  `json:"processName"`
	User        string  `json:"user"`
	CPUPercent  float64 `json:"cpuPercent"`
	Memory      int64   `json:"memory"`
	Threads     int     `json:"threads"`
	Uptime      string  `json:"uptime"`
}

type CPUBreakdown struct {
	UserSpace  float64 `json:"userSpace"`
	System     float64 `json:"system"`
	IOWait     float64 `json:"ioWait"`
	IRQ        float64 `json:"irq"`
	Steal      float64 `json:"steal"`
	Idle       float64 `json:"idle"`
}

type SystemActivity struct {
	ContextSwitches  int64  `json:"contextSwitches"`
	Interrupts       int64  `json:"interrupts"`
	RunningProcesses int    `json:"runningProcesses"`
	BlockedProcesses int    `json:"blockedProcesses"`
}

type CPUUsageData struct {
	Stats          CPUStats           `json:"stats"`
	Timeline       []CPUTimelinePoint `json:"timeline"`
	Cores          []CPUCore          `json:"cores"`
	TopProcesses   []TopProcess       `json:"topProcesses"`
	Breakdown      CPUBreakdown       `json:"breakdown"`
	SystemActivity SystemActivity     `json:"systemActivity"`
	LastUpdate     string             `json:"lastUpdate"`
}
