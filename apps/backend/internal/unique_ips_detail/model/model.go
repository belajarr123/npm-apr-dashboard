package model

// UniqueIPRequest — parameter query dari client
type UniqueIPRequest struct {
	TimeRange      string `query:"time_range"`       // "24h","7d","30d"
	Search         string `query:"search"`           // free-text: IP address, country, ASN, org
	Classification string `query:"classification"`   // "malicious","suspicious","tor","internal","safe","" = all
	Direction      string `query:"direction"`        // "src","dst","both","" = both
	Country        string `query:"country"`          // ISO code, e.g. "CN","RU","" = all
	InternalOnly   bool   `query:"internal_only"`    // hanya IP internal (RFC1918)
	ExternalOnly   bool   `query:"external_only"`    // hanya IP eksternal
	Page           int    `query:"page"`
	PageSize       int    `query:"page_size"`
}

// UniqueIPResponse — respons ke client
type UniqueIPResponse struct {
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
	TotalPages int        `json:"total_pages"`
	TookMs     int64      `json:"took_ms"`
	TimeRange  string     `json:"time_range"`
	// Summary breakdown
	TotalMalicious  int64 `json:"total_malicious"`
	TotalSuspicious int64 `json:"total_suspicious"`
	TotalTor        int64 `json:"total_tor"`
	TotalInternal   int64 `json:"total_internal"`
	TotalSafe       int64 `json:"total_safe"`
	IPs             []UniqueIP `json:"ips"`
}

// UniqueIP — satu baris IP unik yang aktif dalam time window
// Dibangun dari aggregation Zeek conn logs (ndr-s1-engine1-*)
// + enrichment dari threat intel index (ndr-threat-intel-*)
type UniqueIP struct {
	ID string `json:"id"` // = IP address (dipakai sebagai key)

	// IP address
	IPAddress string `json:"ip_address"`
	IsInternal bool  `json:"is_internal"` // true jika RFC1918 / private

	// Geo & ASN enrichment (dari Zeek atau MaxMind)
	Country     string `json:"country"`       // "China", "Russia", "Internal"
	CountryISO  string `json:"country_iso"`   // "CN","RU","" = internal
	CountryFlag string `json:"country_flag"`  // emoji flag "🇨🇳","🏢"
	ASN         string `json:"asn"`           // "AS4134"
	OrgName     string `json:"org_name"`      // "CHINANET"
	ASNOrg      string `json:"asn_org"`       // "AS4134 CHINANET" (combined)

	// Traffic stats (aggregated dari Zeek conn logs)
	Connections int64  `json:"connections"`    // jumlah flow
	BytesTotal  int64  `json:"bytes_total"`    // total bytes (src + dst)
	BytesSent   int64  `json:"bytes_sent"`     // bytes sebagai source
	BytesRecv   int64  `json:"bytes_recv"`     // bytes sebagai destination
	BytesLabel  string `json:"bytes_label"`    // "8.4 GB"

	// Classification (dari threat intel atau logic internal)
	Classification      string `json:"classification"`       // "malicious","suspicious","tor","internal","safe"
	ClassificationLabel string `json:"classification_label"` // "Malicious","Tor Exit","Suspicious","Internal","Safe"

	// Threat intel detail (jika ada)
	ThreatCategory string `json:"threat_category,omitempty"` // "botnet","scanner","c2","phishing"
	ThreatScore    int    `json:"threat_score,omitempty"`    // 0-100
	IsTor          bool   `json:"is_tor"`                    // IP Tor exit node
	IsVPN          bool   `json:"is_vpn"`

	// Timestamps
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`

	// Top ports / protocols
	TopPorts     string `json:"top_ports,omitempty"`      // "443,80,22"
	TopProtocols string `json:"top_protocols,omitempty"`  // "tcp,udp"

	// Reverse DNS
	Hostname string `json:"hostname,omitempty"`
}
