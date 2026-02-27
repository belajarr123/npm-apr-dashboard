package model

// ResponseTimeRequest — parameter query dari client
type ResponseTimeRequest struct {
	TimeRange  string `query:"time_range"`  // "24h","7d","30d"
	Search     string `query:"search"`      // free-text: endpoint, service
	Method     string `query:"method"`      // "GET","POST","PUT","DELETE","" = all
	StatusCode string `query:"status_code"` // "2xx","3xx","4xx","5xx","" = all
	Service    string `query:"service"`     // nama service, "" = all
	Latency    string `query:"latency"`     // "fast"(<100ms),"normal"(100-500ms),"slow"(>500ms),"" = all
	Page       int    `query:"page"`
	PageSize   int    `query:"page_size"`
}

// ResponseTimeResponse — respons ke client
type ResponseTimeResponse struct {
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
	TookMs     int64              `json:"took_ms"`
	TimeRange  string             `json:"time_range"`
	AvgLatency float64            `json:"avg_latency_ms"`  // avg latency keseluruhan hasil query
	P95Latency float64            `json:"p95_latency_ms"`  // 95th percentile
	P99Latency float64            `json:"p99_latency_ms"`  // 99th percentile
	Requests   []ResponseTimeItem `json:"requests"`
}

// ResponseTimeItem — satu baris HTTP request log
// Source: Zeek http.log (ndr-s1-engine1-*) atau APM/access log index
type ResponseTimeItem struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"` // hanya jam:menit:detik untuk display (sesuai widget)

	// HTTP fields
	Endpoint   string `json:"endpoint"`    // url.path / http.request.uri
	Method     string `json:"method"`      // http.request.method
	StatusCode int    `json:"status_code"` // http.response.status_code
	StatusClass string `json:"status_class"` // "2xx","3xx","4xx","5xx"

	// Performance
	LatencyMs    float64 `json:"latency_ms"`    // event.duration (ns→ms) atau http.response.duration_ms
	LatencyLabel string  `json:"latency_label"` // "fast","normal","slow","critical"

	// Service / destination
	Service    string `json:"service"`     // server.name / observer.product / destination.service
	ServerIP   string `json:"server_ip"`   // destination.ip
	ServerPort int    `json:"server_port"` // destination.port

	// Client
	ClientIP   string `json:"client_ip"`   // source.ip
	ClientPort int    `json:"client_port"` // source.port

	// Request detail
	RequestSize  int64  `json:"request_size,omitempty"`  // http.request.body.bytes
	ResponseSize int64  `json:"response_size,omitempty"` // http.response.body.bytes
	UserAgent    string `json:"user_agent,omitempty"`    // user_agent.original
	Referrer     string `json:"referrer,omitempty"`      // http.request.referrer
	Protocol     string `json:"protocol,omitempty"`      // network.protocol (http/1.1, h2)
	CommunityID  string `json:"community_id,omitempty"`  // network.community_id
	ZeekUID      string `json:"zeek_uid,omitempty"`      // zeek.uid
}
