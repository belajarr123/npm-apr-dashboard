package model

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

type FlowStats struct {
	ActiveFlows        int64   `json:"activeFlows"`
	FlowsPerSecond     float64 `json:"flowsPerSecond"`
	AvgFlowDuration    float64 `json:"avgFlowDuration"`
	TotalTrafficBytes  int64   `json:"totalTrafficBytes"`
	ActiveFlowsChange  int64   `json:"activeFlowsChange"`
	FlowsPerSecChange  float64 `json:"flowsPerSecChange"`
	AvgDurationChange  float64 `json:"avgDurationChange"`
	TotalTrafficChange int64   `json:"totalTrafficChange"`
}

type FlowTimelinePoint struct {
	Timestamp  string  `json:"timestamp"`
	FlowCount  int64   `json:"flowCount"`
	BytesCount int64   `json:"bytesCount"`
	FlowsPerSec float64 `json:"flowsPerSec"`
}

type ActiveFlow struct {
	SourceIP       string  `json:"sourceIp"`
	DestIP         string  `json:"destIp"`
	Protocol       string  `json:"protocol"`
	SourcePort     int     `json:"sourcePort"`
	DestPort       int     `json:"destPort"`
	Bytes          int64   `json:"bytes"`
	Packets        int64   `json:"packets"`
	Duration       float64 `json:"duration"`
	StartTime      string  `json:"startTime"`
	Volume         string  `json:"volume"`
}

type FlowDistribution struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
	Percent  float64 `json:"percent"`
}

type TopSource struct {
	Rank         int     `json:"rank"`
	SourceIP     string  `json:"sourceIp"`
	Hostname     string  `json:"hostname"`
	FlowCount    int64   `json:"flowCount"`
	TotalBytes   int64   `json:"totalBytes"`
	AvgDuration  float64 `json:"avgDuration"`
}

type TopDestPort struct {
	Port          int     `json:"port"`
	Service       string  `json:"service"`
	FlowCount     int64   `json:"flowCount"`
	TotalBytes    int64   `json:"totalBytes"`
	TrafficPercent float64 `json:"trafficPercent"`
}

type FlowPattern struct {
	PatternType string  `json:"patternType"`
	FlowCount   int64   `json:"flowCount"`
	Percentage  float64 `json:"percentage"`
}

type FlowDirection struct {
	Direction string  `json:"direction"`
	FlowCount int64   `json:"flowCount"`
	Percent   float64 `json:"percent"`
}

type FlowStatsSummary struct {
	Metric        string  `json:"metric"`
	CurrentValue  string  `json:"currentValue"`
	OneHourAvg    string  `json:"oneHourAvg"`
	TwentyFourAvg string  `json:"twentyFourAvg"`
}

type FlowAnalysisData struct {
	Stats                FlowStats             `json:"stats"`
	Timeline             []FlowTimelinePoint   `json:"timeline"`
	ActiveFlows          []ActiveFlow          `json:"activeFlows"`
	SizeDistribution     []FlowDistribution    `json:"sizeDistribution"`
	DurationDistribution []FlowDistribution    `json:"durationDistribution"`
	TopSources           []TopSource           `json:"topSources"`
	TopDestPorts         []TopDestPort         `json:"topDestPorts"`
	Patterns             []FlowPattern         `json:"patterns"`
	DirectionDistribution []FlowDirection      `json:"directionDistribution"`
	StatsSummary         []FlowStatsSummary    `json:"statsSummary"`
	LastUpdate           string                `json:"lastUpdate"`
}
