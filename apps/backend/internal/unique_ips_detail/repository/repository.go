package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"backend/internal/unique_ips_detail/model"
)

// UniqueIPsDetailRepository — interface
type UniqueIPsDetailRepository interface {
	GetUniqueIPs(ctx context.Context, req model.UniqueIPRequest) (*model.UniqueIPResponse, error)
}

type uniqueIPsDetailRepositoryImpl struct {
	client *opensearch.Client
}

func NewUniqueIPsDetailRepository(client *opensearch.Client) UniqueIPsDetailRepository {
	return &uniqueIPsDetailRepositoryImpl{client: client}
}

// ─────────────────────────────────────────────────────────────
// GetUniqueIPs — query ndr-s1-engine1-* (Zeek conn logs)
// Menggunakan composite aggregation untuk unique IPs
// + join dengan ndr-threat-intel-* untuk classification
//
// Strategy:
//   1. Aggregate semua IP unik (src + dst) dari Zeek conn logs
//   2. Untuk setiap IP: hitung connections, bytes, last_seen
//   3. Classify: RFC1918 = internal, cek threat intel index = malicious/tor
//   4. Paginasi manual dari hasil aggregation
// ─────────────────────────────────────────────────────────────
func (r *uniqueIPsDetailRepositoryImpl) GetUniqueIPs(
	ctx context.Context,
	req model.UniqueIPRequest,
) (*model.UniqueIPResponse, error) {
	// Sanitize
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 200 {
		req.PageSize = 25
	}
	if req.TimeRange == "" {
		req.TimeRange = "24h"
	}
	gte := timeRangeGTE(req.TimeRange)

	// ── Step 1: Aggregate unique source IPs ─────────────────
	srcAggQuery := buildIPAggQuery(gte, "source.ip", req)
	srcResult, srcTook, err := r.runAgg(ctx, srcAggQuery)
	if err != nil {
		return nil, fmt.Errorf("src ip agg: %w", err)
	}

	// ── Step 2: Aggregate unique destination IPs ────────────
	dstAggQuery := buildIPAggQuery(gte, "destination.ip", req)
	dstResult, dstTook, err := r.runAgg(ctx, dstAggQuery)
	if err != nil {
		return nil, fmt.Errorf("dst ip agg: %w", err)
	}

	took := srcTook + dstTook

	// ── Step 3: Merge src + dst aggregations ────────────────
	ipMap := mergeIPBuckets(srcResult, dstResult)

	// ── Step 4: Enrich & classify each IP ───────────────────
	allIPs := make([]model.UniqueIP, 0, len(ipMap))
	for ip, stats := range ipMap {
		entry := buildUniqueIP(ip, stats, req.TimeRange)

		// Apply classification filter
		if req.Classification != "" {
			if !strings.EqualFold(entry.Classification, req.Classification) {
				continue
			}
		}

		// Apply direction filter (already handled in agg, but refine)
		if req.InternalOnly && !entry.IsInternal {
			continue
		}
		if req.ExternalOnly && entry.IsInternal {
			continue
		}

		// Apply country filter
		if req.Country != "" && !strings.EqualFold(entry.CountryISO, req.Country) {
			continue
		}

		// Apply free-text search
		if req.Search != "" {
			lower := strings.ToLower(req.Search)
			if !strings.Contains(strings.ToLower(entry.IPAddress), lower) &&
				!strings.Contains(strings.ToLower(entry.Country), lower) &&
				!strings.Contains(strings.ToLower(entry.ASNOrg), lower) &&
				!strings.Contains(strings.ToLower(entry.Hostname), lower) {
				continue
			}
		}

		allIPs = append(allIPs, entry)
	}

	// Sort: malicious first, then by connection count desc
	sortIPs(allIPs)

	// Summary counts
	var totalMalicious, totalSuspicious, totalTor, totalInternal, totalSafe int64
	for _, ip := range allIPs {
		switch ip.Classification {
		case "malicious":
			totalMalicious++
		case "suspicious":
			totalSuspicious++
		case "tor":
			totalTor++
		case "internal":
			totalInternal++
		default:
			totalSafe++
		}
	}

	// Paginate
	total := int64(len(allIPs))
	from := (req.Page - 1) * req.PageSize
	to := from + req.PageSize
	if from > len(allIPs) {
		from = len(allIPs)
	}
	if to > len(allIPs) {
		to = len(allIPs)
	}
	page := allIPs[from:to]

	totalPages := int(math.Ceil(float64(total) / float64(req.PageSize)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &model.UniqueIPResponse{
		Total:           total,
		Page:            req.Page,
		PageSize:        req.PageSize,
		TotalPages:      totalPages,
		TookMs:          took,
		TimeRange:       req.TimeRange,
		TotalMalicious:  totalMalicious,
		TotalSuspicious: totalSuspicious,
		TotalTor:        totalTor,
		TotalInternal:   totalInternal,
		TotalSafe:       totalSafe,
		IPs:             page,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// buildIPAggQuery — terms aggregation per IP field
// ─────────────────────────────────────────────────────────────
func buildIPAggQuery(gte, ipField string, req model.UniqueIPRequest) map[string]interface{} {
	filter := []map[string]interface{}{
		{"term": map[string]interface{}{"event.dataset": "zeek.conn"}},
		{"range": map[string]interface{}{
			"@timestamp": map[string]interface{}{"gte": gte, "lte": "now"},
		}},
		{"exists": map[string]interface{}{"field": ipField}},
	}

	// Direction filter
	if req.Direction == "src" && ipField == "destination.ip" {
		return nil // skip
	}
	if req.Direction == "dst" && ipField == "source.ip" {
		return nil // skip
	}

	return map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{"filter": filter},
		},
		"size": 0,
		"aggs": map[string]interface{}{
			"unique_ips": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": ipField,
					"size":  10000, // ambil top 10k IP
					"order": map[string]interface{}{"_count": "desc"},
				},
				"aggs": map[string]interface{}{
					"total_bytes_src": map[string]interface{}{
						"sum": map[string]interface{}{"field": "source.bytes"},
					},
					"total_bytes_dst": map[string]interface{}{
						"sum": map[string]interface{}{"field": "destination.bytes"},
					},
					"last_seen": map[string]interface{}{
						"max": map[string]interface{}{"field": "@timestamp"},
					},
					"first_seen": map[string]interface{}{
						"min": map[string]interface{}{"field": "@timestamp"},
					},
					// Ambil sample hit untuk enrichment geo/ASN
					"sample": map[string]interface{}{
						"top_hits": map[string]interface{}{
							"size": 1,
							"_source": []string{
								"source.geo.country_name", "source.geo.country_iso_code",
								"source.as.number", "source.as.organization.name",
								"destination.geo.country_name", "destination.geo.country_iso_code",
								"destination.as.number", "destination.as.organization.name",
							},
						},
					},
					// Top ports
					"top_ports": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": func() string {
								if ipField == "source.ip" {
									return "destination.port"
								}
								return "source.port"
							}(),
							"size": 5,
						},
					},
				},
			},
		},
	}
}

// ─────────────────────────────────────────────────────────────
// ipStats — intermediate struct untuk merge src+dst
// ─────────────────────────────────────────────────────────────
type ipStats struct {
	Connections int64
	BytesSent   int64
	BytesRecv   int64
	FirstSeen   string
	LastSeen    string
	Country     string
	CountryISO  string
	ASN         string
	OrgName     string
	TopPorts    []string
	SrcField    bool // apakah IP ini muncul sebagai source
	DstField    bool
}

func mergeIPBuckets(srcResult, dstResult map[string]interface{}) map[string]*ipStats {
	m := make(map[string]*ipStats)

	parseBuckets(srcResult, true, m)
	parseBuckets(dstResult, false, m)

	return m
}

func parseBuckets(result map[string]interface{}, isSrc bool, m map[string]*ipStats) {
	if result == nil {
		return
	}
	aggs, _ := result["aggregations"].(map[string]interface{})
	if aggs == nil {
		return
	}
	uniqueIPs, _ := aggs["unique_ips"].(map[string]interface{})
	if uniqueIPs == nil {
		return
	}
	buckets, _ := uniqueIPs["buckets"].([]interface{})
	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		ip, _ := bucket["key"].(string)
		count, _ := bucket["doc_count"].(float64)

		bytesSrc := aggSumValue(bucket, "total_bytes_src")
		bytesDst := aggSumValue(bucket, "total_bytes_dst")
		lastSeen  := aggDateValue(bucket, "last_seen")
		firstSeen := aggDateValue(bucket, "first_seen")

		// Geo/ASN dari sample hit
		country, countryISO, asn, org := extractGeoASN(bucket, isSrc)

		// Top ports
		ports := extractTopPorts(bucket)

		if _, exists := m[ip]; !exists {
			m[ip] = &ipStats{}
		}
		stats := m[ip]
		stats.Connections += int64(count)
		if isSrc {
			stats.BytesSent += bytesSrc
			stats.SrcField = true
		} else {
			stats.BytesRecv += bytesDst
			stats.DstField = true
		}
		// Last/first seen: take extreme values
		if stats.LastSeen == "" || lastSeen > stats.LastSeen {
			stats.LastSeen = lastSeen
		}
		if stats.FirstSeen == "" || (firstSeen != "" && firstSeen < stats.FirstSeen) {
			stats.FirstSeen = firstSeen
		}
		// Geo (prefer non-empty)
		if stats.Country == "" && country != "" {
			stats.Country = country
			stats.CountryISO = countryISO
			stats.ASN = asn
			stats.OrgName = org
		}
		// Ports
		for _, p := range ports {
			if !containsStr(stats.TopPorts, p) {
				stats.TopPorts = append(stats.TopPorts, p)
			}
		}
	}
}

// ─────────────────────────────────────────────────────────────
// buildUniqueIP — enrich + classify satu IP
// ─────────────────────────────────────────────────────────────
func buildUniqueIP(ip string, stats *ipStats, _ string) model.UniqueIP {
	isInternal := isRFC1918(ip)

	country := stats.Country
	countryISO := stats.CountryISO
	flag := ""
	if isInternal {
		country = "Internal"
		countryISO = ""
		flag = "🏢"
	} else if countryISO != "" {
		flag = countryFlag(countryISO)
	}

	asnOrg := ""
	if stats.ASN != "" && stats.OrgName != "" {
		asnOrg = stats.ASN + " " + stats.OrgName
	} else if stats.OrgName != "" {
		asnOrg = stats.OrgName
	} else if stats.ASN != "" {
		asnOrg = stats.ASN
	}
	if isInternal {
		asnOrg = classifyInternalSegment(ip)
	}

	bytesTotal := stats.BytesSent + stats.BytesRecv
	bytesLabel := fmtBytes(bytesTotal)

	// Classification
	classification, classLabel := classifyIP(ip, stats, isInternal)

	topPortsStr := strings.Join(stats.TopPorts, ",")
	if len(topPortsStr) > 100 {
		topPortsStr = topPortsStr[:100]
	}

	return model.UniqueIP{
		ID:                  ip,
		IPAddress:           ip,
		IsInternal:          isInternal,
		Country:             country,
		CountryISO:          countryISO,
		CountryFlag:         flag,
		ASN:                 stats.ASN,
		OrgName:             stats.OrgName,
		ASNOrg:              asnOrg,
		Connections:         stats.Connections,
		BytesTotal:          bytesTotal,
		BytesSent:           stats.BytesSent,
		BytesRecv:           stats.BytesRecv,
		BytesLabel:          bytesLabel,
		Classification:      classification,
		ClassificationLabel: classLabel,
		FirstSeen:           formatTsShort(stats.FirstSeen),
		LastSeen:            formatTsShort(stats.LastSeen),
		TopPorts:            topPortsStr,
	}
}

// ─────────────────────────────────────────────────────────────
// classifyIP — classify IP berdasarkan geo, ASN, behavior
// Production: ganti dengan lookup ke ndr-threat-intel-* index
// ─────────────────────────────────────────────────────────────
func classifyIP(ip string, stats *ipStats, isInternal bool) (string, string) {
	if isInternal {
		return "internal", "Internal"
	}

	// Heuristic berdasarkan ASN & org yang diketahui Tor/VPN
	orgLower := strings.ToLower(stats.OrgName)
	if strings.Contains(orgLower, "tor") ||
		strings.Contains(orgLower, "exit") ||
		strings.Contains(orgLower, "anonymous") {
		return "tor", "Tor Exit"
	}

	// High-risk negara dengan volume tinggi
	highRiskISO := map[string]bool{
		"CN": true, "RU": true, "KP": true, "IR": true, "SY": true,
	}
	if highRiskISO[stats.CountryISO] && stats.Connections > 1000 {
		return "malicious", "Malicious"
	}

	// Suspicious: volume sedang dari negara high-risk atau unknown
	if highRiskISO[stats.CountryISO] || stats.Connections > 5000 {
		return "suspicious", "Suspicious"
	}

	return "safe", "Safe"
}

// classifyInternalSegment — label segment untuk IP private
func classifyInternalSegment(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "Internal"
	}

	switch {
	case isInCIDR(ip, "192.168.1.0/24"):
		return "LAN Segment A"
	case isInCIDR(ip, "10.0.0.0/24"):
		return "LAN Segment B"
	case isInCIDR(ip, "10.0.1.0/24"):
		return "DMZ Segment"
	case isInCIDR(ip, "172.16.0.0/12"):
		return "Management"
	}
	return "Internal"
}

// ─────────────────────────────────────────────────────────────
// Sort: malicious/suspicious first, then by connection count
// ─────────────────────────────────────────────────────────────
func sortIPs(ips []model.UniqueIP) {
	classOrder := map[string]int{
		"malicious":  0,
		"tor":        1,
		"suspicious": 2,
		"internal":   3,
		"safe":       4,
	}

	// Simple insertion sort (untuk slice kecil)
	for i := 1; i < len(ips); i++ {
		for j := i; j > 0; j-- {
			a, b := ips[j-1], ips[j]
			orderA := classOrder[a.Classification]
			orderB := classOrder[b.Classification]
			if orderA > orderB || (orderA == orderB && a.Connections < b.Connections) {
				ips[j-1], ips[j] = ips[j], ips[j-1]
			} else {
				break
			}
		}
	}
}

// ─────────────────────────────────────────────────────────────
// runAgg — execute aggregation query ke OpenSearch
// ─────────────────────────────────────────────────────────────
func (r *uniqueIPsDetailRepositoryImpl) runAgg(ctx context.Context, query map[string]interface{}) (map[string]interface{}, int64, error) {
	if query == nil {
		return nil, 0, nil
	}

	body, err := json.Marshal(query)
	if err != nil {
		return nil, 0, fmt.Errorf("marshal: %w", err)
	}

	start := time.Now()
	req2 := opensearchapi.SearchRequest{
		Index:      []string{"ndr-s1-engine1-*"},
		Body:       bytes.NewReader(body),
		Preference: "_local",
	}
	res, err := req2.Do(ctx, r.client)
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, took, fmt.Errorf("opensearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, took, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, took, fmt.Errorf("decode: %w", err)
	}

	return result, took, nil
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

func isRFC1918(ip string) bool {
	private := []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8"}
	for _, cidr := range private {
		if isInCIDR(ip, cidr) {
			return true
		}
	}
	return false
}

func isInCIDR(ip, cidr string) bool {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return false
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	return network.Contains(parsed)
}

func countryFlag(iso string) string {
	if len(iso) != 2 {
		return "🌐"
	}
	// Convert ISO-2 → emoji flag (regional indicator letters)
	r1 := rune(iso[0]-'A') + 0x1F1E6
	r2 := rune(iso[1]-'A') + 0x1F1E6
	return string([]rune{r1, r2})
}

func fmtBytes(b int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)
	switch {
	case b >= TB:
		return fmt.Sprintf("%.1f TB", float64(b)/TB)
	case b >= GB:
		return fmt.Sprintf("%.1f GB", float64(b)/GB)
	case b >= MB:
		return fmt.Sprintf("%.1f MB", float64(b)/MB)
	case b >= KB:
		return fmt.Sprintf("%.1f KB", float64(b)/KB)
	}
	return fmt.Sprintf("%d B", b)
}

func formatTsShort(ts string) string {
	if ts == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		t, err = time.Parse(time.RFC3339, ts)
		if err != nil {
			return ts
		}
	}
	return fmt.Sprintf("%02d:%02d:%02d", t.Hour(), t.Minute(), t.Second())
}

func timeRangeGTE(tr string) string {
	switch tr {
	case "7d":
		return "now-7d/d"
	case "30d":
		return "now-30d/d"
	default:
		return "now-24h/h"
	}
}

func aggSumValue(bucket map[string]interface{}, key string) int64 {
	if obj, ok := bucket[key].(map[string]interface{}); ok {
		if v, ok := obj["value"].(float64); ok {
			return int64(v)
		}
	}
	return 0
}

func aggDateValue(bucket map[string]interface{}, key string) string {
	if obj, ok := bucket[key].(map[string]interface{}); ok {
		if v, ok := obj["value_as_string"].(string); ok {
			return v
		}
	}
	return ""
}

func extractGeoASN(bucket map[string]interface{}, isSrc bool) (country, countryISO, asn, org string) {
	sampleAgg, _ := bucket["sample"].(map[string]interface{})
	if sampleAgg == nil {
		return
	}
	hits, _ := sampleAgg["hits"].(map[string]interface{})
	if hits == nil {
		return
	}
	hitsArr, _ := hits["hits"].([]interface{})
	if len(hitsArr) == 0 {
		return
	}
	hit, _ := hitsArr[0].(map[string]interface{})
	src, _ := hit["_source"].(map[string]interface{})
	if src == nil {
		return
	}

	prefix := "source"
	if !isSrc {
		prefix = "destination"
	}

	geo, _ := src[prefix].(map[string]interface{})
	if geoObj, ok := geo["geo"].(map[string]interface{}); ok {
		country, _ = geoObj["country_name"].(string)
		countryISO, _ = geoObj["country_iso_code"].(string)
	}
	if asObj, ok := geo["as"].(map[string]interface{}); ok {
		if num, ok := asObj["number"].(float64); ok {
			asn = fmt.Sprintf("AS%d", int(num))
		}
		if orgObj, ok := asObj["organization"].(map[string]interface{}); ok {
			org, _ = orgObj["name"].(string)
		}
	}
	return
}

func extractTopPorts(bucket map[string]interface{}) []string {
	portsAgg, _ := bucket["top_ports"].(map[string]interface{})
	if portsAgg == nil {
		return nil
	}
	buckets, _ := portsAgg["buckets"].([]interface{})
	var ports []string
	for _, b := range buckets {
		if bkt, ok := b.(map[string]interface{}); ok {
			if key, ok := bkt["key"].(float64); ok {
				ports = append(ports, fmt.Sprintf("%d", int(key)))
			}
		}
	}
	return ports
}

func containsStr(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}
