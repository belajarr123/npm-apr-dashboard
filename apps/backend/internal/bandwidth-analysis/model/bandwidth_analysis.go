package model

import "time"

// ─── TimeRange filter (mirrors threat-timeline convention) ───────────────────

type TimeRange string

const (
	TimeRange1H  TimeRange = "1h"
	TimeRange6H  TimeRange = "6h"
	TimeRange24H TimeRange = "24h"
	TimeRange7D  TimeRange = "7d"
	TimeRange30D TimeRange = "30d"
)

func ParseTimeRange(s string) TimeRange {
	switch s {
	case "1h":
		return TimeRange1H
	case "6h":
		return TimeRange6H
	case "24h":
		return TimeRange24H
	case "30d":
		return TimeRange30D
	default:
		return TimeRange7D
	}
}

// ─── Top-level response ──────────────────────────────────────────────────────

type BandwidthAnalysisData struct {
	Stats           BandwidthStats    `json:"stats"`
	Timeline        []TimelinePoint   `json:"timeline"`
	Interfaces      []InterfaceStat   `json:"interfaces"`
	ProtocolDist    []ProtocolShare   `json:"protocolDist"`
	ApplicationDist []AppShare        `json:"applicationDist"`
	TopTalkers      []TopTalker       `json:"topTalkers"`
	HourlyPattern   []HourlyBucket    `json:"hourlyPattern"`
	WeeklyCompare   []DailyTotal      `json:"weeklyCompare"`
	LastUpdate      time.Time         `json:"lastUpdate"`
}

// ─── Stats ───────────────────────────────────────────────────────────────────

type BandwidthStats struct {
	CurrentBandwidthMbps  float64 `json:"currentBandwidthMbps"`
	CapacityMbps          float64 `json:"capacityMbps"`
	UtilizationPercent    float64 `json:"utilizationPercent"`
	PeakBandwidthMbps     float64 `json:"peakBandwidthMbps"`
	PeakTime              string  `json:"peakTime"`
	AvgUtilizationPercent float64 `json:"avgUtilizationPercent"`
	AvgChangePercent      float64 `json:"avgChangePercent"`
	TotalTrafficBytes     int64   `json:"totalTrafficBytes"`
	TotalChangePercent    float64 `json:"totalChangePercent"`
	UploadMbps            float64 `json:"uploadMbps"`
	DownloadMbps          float64 `json:"downloadMbps"`
}

// ─── Timeline point ──────────────────────────────────────────────────────────

type TimelinePoint struct {
	Timestamp time.Time `json:"timestamp"`
	InBytes   int64     `json:"inBytes"`
	OutBytes  int64     `json:"outBytes"`
}

// ─── Network interface ───────────────────────────────────────────────────────

type InterfaceStat struct {
	Name            string  `json:"name"`
	Label           string  `json:"label"`
	Status          string  `json:"status"` // "up" | "down"
	CurrentMbps     float64 `json:"currentMbps"`
	InTrafficBytes  int64   `json:"inTrafficBytes"`
	OutTrafficBytes int64   `json:"outTrafficBytes"`
	UtilizationPct  float64 `json:"utilizationPct"`
	ErrorRate       float64 `json:"errorRate"`
}

// ─── Protocol distribution ───────────────────────────────────────────────────

type ProtocolShare struct {
	Protocol string `json:"protocol"`
	Bytes    int64  `json:"bytes"`
}

// ─── Application distribution ────────────────────────────────────────────────

type AppShare struct {
	Application string `json:"application"`
	Bytes       int64  `json:"bytes"`
}

// ─── Top talker (per-host bandwidth consumer) ───────────────────────────────

type TopTalker struct {
	IP            string `json:"ip"`
	Hostname      string `json:"hostname"`
	TotalBytes    int64  `json:"totalBytes"`
	UploadBytes   int64  `json:"uploadBytes"`
	DownloadBytes int64  `json:"downloadBytes"`
	Sessions      int    `json:"sessions"`
}

// ─── Hourly traffic pattern (24 slots, one per hour) ─────────────────────────

type HourlyBucket struct {
	Hour  int   `json:"hour"`  // 0-23
	Bytes int64 `json:"bytes"`
}

// ─── Daily total (for weekly comparison bar chart) ──────────────────────────

type DailyTotal struct {
	DayLabel string `json:"dayLabel"` // e.g. "Mon"
	Bytes    int64  `json:"bytes"`
}
