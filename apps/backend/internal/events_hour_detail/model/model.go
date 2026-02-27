package model

// EventsHourRequest — parameter query dari client
type EventsHourRequest struct {
	TimeRange string `query:"time_range"` // "24h","7d","30d"
	Search    string `query:"search"`     // free-text: pipeline, source
	Pipeline  string `query:"pipeline"`   // "zeek-conn","zeek-dns","suricata-eve","" = all
	Status    string `query:"status"`     // "normal","slow","elevated","peak","" = all
	HourSlot  string `query:"hour_slot"`  // specific hour "16:00-17:00", "" = all
	Page      int    `query:"page"`
	PageSize  int    `query:"page_size"`
}

// EventsHourResponse — respons ke client
type EventsHourResponse struct {
	Total      int64            `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	TotalPages int              `json:"total_pages"`
	TookMs     int64            `json:"took_ms"`
	TimeRange  string           `json:"time_range"`
	// Summary metrics
	TotalEventsThisHour int64   `json:"total_events_this_hour"`
	TotalHighSev        int64   `json:"total_high_sev"`
	TotalDropped        int64   `json:"total_dropped"`
	PeakRatePerSec      float64 `json:"peak_rate_per_sec"`
	Records             []EventsHourRecord `json:"records"`
}

// EventsHourRecord — satu baris pipeline × hour
// Dibangun dari date_histogram aggregation per pipeline per jam
// Index: ndr-s1-engine1-* (Zeek) dan ndr-s1-engine2-* (Suricata)
type EventsHourRecord struct {
	ID string `json:"id"` // "{pipeline}::{hour_slot}"

	// Slot waktu
	HourSlot    string `json:"hour_slot"`     // "16:00–17:00"
	HourSlotISO string `json:"hour_slot_iso"` // ISO8601 start of hour

	// Pipeline
	Pipeline      string `json:"pipeline"`       // "zeek-conn","zeek-dns","suricata-eve"
	PipelineLabel string `json:"pipeline_label"` // display name

	// Volume
	EventCount int64   `json:"event_count"`   // jumlah event dalam jam ini
	RatePerSec float64 `json:"rate_per_sec"`  // event_count / 3600

	// Severity breakdown
	HighSevCount int64 `json:"high_sev_count"` // event severity >= 2 (Suricata) atau critical (Zeek)
	MedSevCount  int64 `json:"med_sev_count"`
	LowSevCount  int64 `json:"low_sev_count"`

	// Pipeline health
	DroppedCount int64   `json:"dropped_count"`   // event.dropped = true
	ErrorCount   int64   `json:"error_count"`      // event.outcome = failure
	DropRate     float64 `json:"drop_rate"`        // dropped / total * 100

	// Status classification
	Status      string `json:"status"`       // "normal","slow","elevated","peak"
	StatusLabel string `json:"status_label"` // "Normal","Slow","Elevated","Peak"

	// Top alert categories (hanya Suricata)
	TopCategory string `json:"top_category,omitempty"` // kategori alert terbanyak
}
