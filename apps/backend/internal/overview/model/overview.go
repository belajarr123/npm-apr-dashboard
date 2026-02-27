package model

import "time"

// Overview: root response untuk dashboard Security Overview
type Overview struct {
	LastUpdate            string           `json:"last_update"`
	Stats                 Stats            `json:"stats"`
	Timeline              []TimelinePoint  `json:"timeline"`
	ThreatCategories      []CategoryBucket `json:"threat_categories"`
	RecentCriticalThreats []RecentThreat   `json:"recent_critical_threats"`
	TopCountries          []CountryBucket  `json:"top_countries"`
	ProtocolDistribution  []ProtocolBucket `json:"protocol_distribution"`
	TopTalkers            []TopTalker      `json:"top_talkers"`
}

// Stats: statistik utama dashboard.
//
// Pembagian sumber data (sesuai ulasan.txt):
//   - Suricata ONLY : TotalThreats, CriticalIncidents, HighIncidents, MediumIncidents
//   - Zeek ONLY     : UniqueIps, NetworkThroughput, TotalConnections, AvgResponseTimeMs
//   - Combined      : TotalEvents, EventsPerHour
type Stats struct {
	// ── Suricata ONLY — alert-centric ──
	TotalThreats      int64 `json:"total_threats"`      // murni alert Suricata (event.kind:alert + rule.name)
	CriticalIncidents int64 `json:"critical_incidents"` // event.severity = 1
	HighIncidents     int64 `json:"high_incidents"`     // event.severity = 2
	MediumIncidents   int64 `json:"medium_incidents"`   // event.severity = 3

	// ── Zeek ONLY — transaction-centric ──
	UniqueIps         int64   `json:"unique_ips"`           // cardinality source.ip dari conn.log Zeek
	NetworkThroughput float64 `json:"network_throughput"`   // Gbps dari network.bytes Zeek
	TotalConnections  int64   `json:"total_connections"`    // semua log Zeek
	AvgResponseTimeMs float64 `json:"avg_response_time_ms"` // avg event.duration Zeek http/dns/ssl log (ns→ms)

	// ── Combined (Zeek + Suricata) ──
	TotalEvents   int64   `json:"total_events"`    // Suricata events + Zeek connections
	EventsPerHour float64 `json:"events_per_hour"` // TotalEvents / durasi jam
}

// TimelinePoint: satu titik waktu di timeline.
//
// count/alert_count → Suricata (data utama Threat Timeline)
// zeek_count/network_bytes → Zeek (overlay context, bukan data utama)
type TimelinePoint struct {
	Timestamp    time.Time `json:"timestamp"`
	Count        int64     `json:"count"`         // total event Suricata per jam
	AlertCount   int64     `json:"alert_count"`   // hanya event.kind:alert Suricata per jam
	ZeekCount    int64     `json:"zeek_count"`    // total log Zeek per jam (context overlay)
	NetworkBytes int64     `json:"network_bytes"` // bytes Zeek per jam (context overlay)
}

// CategoryBucket: kategori ancaman — HANYA dari Suricata rule.category.
//
// Sesuai ulasan.txt: "Berdasarkan signature group Suricata (Trojan, DoS, Command & Control)"
// TIDAK dicampur dengan MITRE tactics dari Zeek.
type CategoryBucket struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

// CountryBucket: top threat countries — HANYA dari Suricata alert source.geo.
//
// Sesuai ulasan.txt: "Pemetaan IP sumber yang memicu alert Suricata ke lokasi geografis"
// TIDAK dioverlay dengan Zeek traffic. Tidak ada IsConfirmed, ZeekCount, TotalBytes.
type CountryBucket struct {
	Key   string `json:"key"`   // ISO country code
	Count int64  `json:"count"` // jumlah alert Suricata dari negara ini
}

// ProtocolBucket: distribusi protokol — dari Zeek ONLY.
//
// Sesuai ulasan.txt: "Zeek sangat unggul dalam membedah protokol (HTTP, DNS, TLS, NTP, dll.)"
type ProtocolBucket struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

// TopTalker: IP dengan volume koneksi tertinggi — basis data dari Zeek conn.log.
//
// Sesuai ulasan.txt: "Zeek mencatat volume data jauh lebih akurat dan ringan daripada Suricata"
// alert_count = anotasi keamanan dari Suricata (enrichment saja, bukan basis ranking).
type TopTalker struct {
	Rank         int    `json:"rank"`
	Ip           string `json:"ip"`
	Country      string `json:"country"`
	CountryISO   string `json:"country_iso"`
	Protocol     string `json:"protocol"`
	Hostname     string `json:"hostname"`
	Connections  int64  `json:"connections"`   // dari Zeek
	DataSent     string `json:"data_sent"`     // dari Zeek source.bytes
	DataReceived string `json:"data_received"` // dari Zeek destination.bytes

	// Anotasi keamanan dari Suricata (enrichment, bukan basis ranking)
	AlertCount int64 `json:"alert_count"`

	// Behavioral indicators dari Zeek
	DestPortCount     int64   `json:"dest_port_count"`
	AvgFlowDurationMs float64 `json:"avg_flow_duration_ms"`

	RiskScore int    `json:"risk_score"`
	RiskLevel string `json:"risk_level"`
}

// RecentThreat: alert terbaru dari Suricata.
//
// Sesuai ulasan.txt: "Detail spesifik dari log eve.json milik Suricata"
// FlowBytes*/FlowPackets/ZeekLogType = bonus enrichment dari Zeek via community_id (bukan data utama).
type RecentThreat struct {
	Timestamp string `json:"timestamp"`
	SourceIp  string `json:"source_ip"`
	DestIp    string `json:"dest_ip"`
	Alert     string `json:"alert"`    // rule.name
	Category  string `json:"category"` // rule.category
	Severity  string `json:"severity"` // event.severity
	Source    string `json:"source"`   // observer.product
	Status    string `json:"status"`

	// MITRE ATT&CK dari Suricata
	TacticID      string `json:"tactic_id,omitempty"`
	TacticName    string `json:"tactic_name,omitempty"`
	TechniqueID   string `json:"technique_id,omitempty"`
	TechniqueName string `json:"technique_name,omitempty"`

	// Bonus enrichment dari Zeek via community_id join
	FlowBytesSent     int64   `json:"flow_bytes_sent,omitempty"`
	FlowBytesReceived int64   `json:"flow_bytes_received,omitempty"`
	FlowPackets       int64   `json:"flow_packets,omitempty"`
	FlowDurationMs    float64 `json:"flow_duration_ms,omitempty"`
	ZeekLogType       string  `json:"zeek_log_type,omitempty"`
	SourceASN         string  `json:"source_asn,omitempty"`
}