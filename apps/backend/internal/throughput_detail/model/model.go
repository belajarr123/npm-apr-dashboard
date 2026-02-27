package model

// ThroughputDetailRequest — parameter query dari client
type ThroughputDetailRequest struct {
	TimeRange  string `query:"time_range"`  // "24h","7d","30d"
	Search     string `query:"search"`      // free-text: src IP, dst IP, interface
	Interface  string `query:"interface"`   // "eth0","eth1","eth2","bond0","" = all
	Protocol   string `query:"protocol"`    // "tcp","udp","icmp","" = all
	Direction  string `query:"direction"`   // "inbound","outbound","both","" = both
	ThresholdMbps int `query:"threshold_mbps"` // filter min traffic (Mbps), 0 = no filter
	Page       int    `query:"page"`
	PageSize   int    `query:"page_size"`
}

// ThroughputDetailResponse — respons ke client
type ThroughputDetailResponse struct {
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
	TookMs     int64              `json:"took_ms"`
	TimeRange  string             `json:"time_range"`
	// Summary metrics
	CurrentGbps float64           `json:"current_gbps"`
	PeakGbps    float64           `json:"peak_gbps"`
	TotalBytesIn  int64           `json:"total_bytes_in"`
	TotalBytesOut int64           `json:"total_bytes_out"`
	Flows      []ThroughputFlow   `json:"flows"`
}

// ThroughputFlow — satu baris flow dari Zeek conn log (network.type = flow)
// Semua field berasal dari ndr-s1-engine1-* (Zeek) index
type ThroughputFlow struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"` // @timestamp

	// Interface / sensor
	Interface     string `json:"interface"`       // observer.ingress.interface.name — "eth0 (SPAN-Core)"
	InterfaceRaw  string `json:"interface_raw"`   // raw name: "eth0", "eth1", "bond0"
	SensorName    string `json:"sensor_name,omitempty"` // observer.name

	// Network 5-tuple
	SrcIP    string `json:"src_ip"`
	SrcPort  int    `json:"src_port"`
	DestIP   string `json:"dest_ip"`
	DestPort int    `json:"dest_port"`
	Protocol string `json:"protocol"`       // "TCP/443", "UDP/53"
	Transport string `json:"transport"`     // "tcp","udp","icmp"

	// Throughput — dari Zeek conn log
	BytesIn      int64   `json:"bytes_in"`       // destination.bytes
	BytesOut     int64   `json:"bytes_out"`       // source.bytes
	MbpsIn       float64 `json:"mbps_in"`        // dihitung dari bytes / duration
	MbpsOut      float64 `json:"mbps_out"`
	PacketsIn    int64   `json:"packets_in"`
	PacketsOut   int64   `json:"packets_out"`
	Duration     float64 `json:"duration_ms"`    // ms

	// Flow state
	FlowState    string `json:"flow_state"`     // "established","closed","reset"
	MissedBytes  int64  `json:"missed_bytes,omitempty"`

	// Enrichment
	SrcCountry    string `json:"src_country,omitempty"`
	SrcCountryISO string `json:"src_country_iso,omitempty"`
	SrcASN        string `json:"src_asn,omitempty"`
	DestCountry   string `json:"dest_country,omitempty"`
	CommunityID   string `json:"community_id,omitempty"`

	// Anomaly flag — apakah traffic ini melewati threshold tinggi
	IsHighTraffic bool   `json:"is_high_traffic"` // MbpsIn atau MbpsOut > threshold
	TrafficLevel  string `json:"traffic_level"`   // "critical","warning","normal"
}
