package model

import "time"

type SeverityLevel string

const (
	SeverityCritical SeverityLevel = "critical"
	SeverityHigh     SeverityLevel = "high"
	SeverityMedium   SeverityLevel = "medium"
	SeverityLow      SeverityLevel = "low"
)

type EventSource string

const (
	EventSourceZeek     EventSource = "Zeek"
	EventSourceSuricata EventSource = "Suricata"
)

type EventStatus string

const (
	StatusInvestigating EventStatus = "investigating"
	StatusMonitoring    EventStatus = "monitoring"
	StatusNormal        EventStatus = "normal"
	StatusBlocked       EventStatus = "blocked"
)

type EventStats struct {
	TotalEvents             int       `json:"totalEvents"`
	TotalEventsChange       float64   `json:"totalEventsChange"`   // % perubahan vs periode sebelumnya
	HighSeverityEvents      int       `json:"highSeverityEvents"`
	HighSeverityChange      float64   `json:"highSeverityChange"`  // % perubahan vs periode sebelumnya
	EventsAnalyzedPercent   float64   `json:"eventsAnalyzedPercent"`
	EventsAnalyzed          int       `json:"eventsAnalyzed"`
	AnomaliesDetected       int       `json:"anomaliesDetected"`
	AnomaliesChange         float64   `json:"anomaliesChange"`     // % perubahan vs periode sebelumnya
	LastUpdate              time.Time `json:"lastUpdate"`
}

type EventVolumeDataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Count     int       `json:"count"`
}

type EventSourceData struct {
	Source     string  `json:"source"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type EventTypeData struct {
	EventType  string  `json:"eventType"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type ZeekEventData struct {
	EventType string `json:"eventType"`
	Count     int    `json:"count"`
}

type SuricataEventData struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type SecurityEvent struct {
	Timestamp time.Time     `json:"timestamp"`
	Source    EventSource   `json:"source"`
	EventType string        `json:"eventType"`
	Severity  SeverityLevel `json:"severity"`
	SourceIP  string        `json:"sourceIp"`
	DestIP    string        `json:"destIp"`
	Protocol  string        `json:"protocol"`
	Details   string        `json:"details,omitempty"`
}

type SeverityBreakdown struct {
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
}

type TopEventGenerator struct {
	Rank              int               `json:"rank"`
	IPAddress         string            `json:"ipAddress"`
	Hostname          string            `json:"hostname"`
	TotalEvents       int               `json:"totalEvents"`
	SeverityBreakdown SeverityBreakdown `json:"severityBreakdown"`
	Status            EventStatus       `json:"status"`
}

type TopEventType struct {
	EventType   string        `json:"eventType"`
	Count       int           `json:"count"`
	Percentage  float64       `json:"percentage"`
	AvgSeverity SeverityLevel `json:"avgSeverity"`
}

type EventDeepDive struct {
	PeakHour                    string  `json:"peakHour"`
	PeakHourEvents              int     `json:"peakHourEvents"`
	TopSourceCountry            string  `json:"topSourceCountry"`
	TopSourceCountryPercentage  float64 `json:"topSourceCountryPercentage"`
	SecondSourceCountry         string  `json:"secondSourceCountry"`
	SecondSourceCountryPercentage float64 `json:"secondSourceCountryPercentage"`
	MostTargetedAsset           string  `json:"mostTargetedAsset"`
	MostTargetedAssetEvents     int     `json:"mostTargetedAssetEvents"`
	AvgResponseTime             float64 `json:"avgResponseTime"`
}

type EventAnalysisData struct {
	Stats          EventStats              `json:"stats"`
	EventVolume    []EventVolumeDataPoint  `json:"eventVolume"`
	EventSources   []EventSourceData       `json:"eventSources"`
	EventTypes     []EventTypeData         `json:"eventTypes"`
	ZeekEvents     []ZeekEventData         `json:"zeekEvents"`
	SuricataEvents []SuricataEventData     `json:"suricataEvents"`
	RecentEvents   []SecurityEvent         `json:"recentEvents"`
	TopGenerators  []TopEventGenerator     `json:"topGenerators"`
	TopEventTypes  []TopEventType          `json:"topEventTypes"`
	DeepDive       EventDeepDive           `json:"deepDive"`
}