package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"

	"backend/internal/event_correlation_detail/model"
)

// EventCorrelationDetailRepository — interface
type EventCorrelationDetailRepository interface {
	GetByID(ctx context.Context, correlationID string) (*model.CorrelationDetailResponse, error)
}

type eventCorrelationDetailRepositoryImpl struct {
	client *opensearch.Client
}

func NewEventCorrelationDetailRepository(client *opensearch.Client) EventCorrelationDetailRepository {
	return &eventCorrelationDetailRepositoryImpl{client: client}
}

func (r *eventCorrelationDetailRepositoryImpl) GetByID(
	ctx context.Context,
	correlationID string,
) (*model.CorrelationDetailResponse, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": []map[string]interface{}{
					{"term": map[string]interface{}{"rule.name": correlationID}},
					{"term": map[string]interface{}{"event.kind": "alert"}},
				},
			},
		},
		"size": 500,
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]interface{}{"order": "asc"}},
		},
		// _source hanya field yang ADA di mapping ndr-s1-engine2-*
		"_source": []string{
			"@timestamp",
			"rule.name", "rule.id", "rule.category",
			"event.severity", "event.kind",
			"threat.tactic.name", "threat.technique.name",
			"threat.technique.id", "threat.tactic.id",
			"source.ip", "source.port", "source.bytes",
			"source.geo.country_name", "source.geo.country_iso_code",
			"source.as.number", "source.as.organization.name",
			"destination.ip", "destination.port", "destination.bytes",
			"destination.geo.country_name",
			"network.protocol", "network.transport",
			"network.bytes", "network.direction",
			"observer.product",
		},
	}

	body, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("marshal query: %w", err)
	}

	start := time.Now()
	req := opensearchapi.SearchRequest{
		Index: []string{"ndr-s1-engine2-*"},
		Body:  bytes.NewReader(body),
	}
	res, err := req.Do(ctx, r.client)
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, fmt.Errorf("opensearch error: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("opensearch error [%s]: %s", res.Status(), res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	hitsObj, _ := result["hits"].(map[string]interface{})
	hits, _ := hitsObj["hits"].([]interface{})

	if len(hits) == 0 {
		return nil, fmt.Errorf("correlation %s not found", correlationID)
	}

	corr := aggregateCorrelation(correlationID, hits)

	return &model.CorrelationDetailResponse{
		Correlation: corr,
		TookMs:      took,
	}, nil
}

// ─────────────────────────────────────────────────────────────
// aggregateCorrelation — gabungkan banyak raw alert hits
// ─────────────────────────────────────────────────────────────
func aggregateCorrelation(correlationID string, hits []interface{}) model.CorrelationEvent {
	if len(hits) == 0 {
		return model.CorrelationEvent{}
	}

	firstHit, _ := hits[0].(map[string]interface{})
	firstSrc, _ := firstHit["_source"].(map[string]interface{})
	docID, _ := firstHit["_id"].(string)

	lastHit, _ := hits[len(hits)-1].(map[string]interface{})
	lastSrc, _ := lastHit["_source"].(map[string]interface{})

	ruleName     := strF(firstSrc, "rule.name")
	ruleCategory := strF(firstSrc, "rule.category")
	firstTs      := strF(firstSrc, "@timestamp")
	lastTs       := strF(lastSrc, "@timestamp")

	// Severity dari event.severity (long): 1=critical, 2=high, 3=medium, >=4=low
	sevNum     := intF(firstSrc, "event.severity")
	severity   := "medium"
	confidence := 75
	switch {
	case sevNum <= 1:
		severity, confidence = "critical", 95
	case sevNum == 2:
		severity, confidence = "high", 85
	case sevNum == 3:
		severity, confidence = "medium", 75
	default:
		severity, confidence = "low", 65
	}
	confLabel := "Low"
	if confidence >= 75 {
		confLabel = "High"
	} else if confidence >= 50 {
		confLabel = "Medium"
	}

	// Sets untuk deduplication
	seenTactics    := map[string]bool{}
	seenTechniques := map[string]bool{}
	seenSrcIPs     := map[string]bool{}
	seenDestIPs    := map[string]bool{} // destination IP sebagai affected hosts
	seenPorts      := map[string]bool{}

	var events     []model.CorrelatedEvent
	var timeline   []model.TimelineEvent
	var attackChain []model.AttackStep
	var mitre      []model.MitreTechnique

	var totalBytesIn, totalBytesOut int64
	var protocol, srcCountry, srcOrg, srcCountryISO string
	stepColors := []string{"s1", "s2", "s3", "s4", "s5", "s6", "s7"}

	maxEvents := 100
	if len(hits) < maxEvents {
		maxEvents = len(hits)
	}

	for _, rawHit := range hits {
		hit, _ := rawHit.(map[string]interface{})
		src, _ := hit["_source"].(map[string]interface{})

		ts         := strF(src, "@timestamp")
		srcIP      := strF(src, "source.ip")
		destIP     := strF(src, "destination.ip")
		tactic     := strF(src, "threat.tactic.name")
		tacticID   := strF(src, "threat.tactic.id")
		technique  := strF(src, "threat.technique.name")
		techID     := strF(src, "threat.technique.id")
		proto      := strF(src, "network.protocol")
		transport  := strF(src, "network.transport")
		country    := strF(src, "source.geo.country_name")
		countryISO := strF(src, "source.geo.country_iso_code")
		org        := strF(src, "source.as.organization.name")
		product    := strF(src, "observer.product") // "suricata" atau "zeek"

		// Port bertipe long di mapping — harus pakai intF, bukan strF
		srcPort  := intF(src, "source.port")
		destPort := intF(src, "destination.port")

		// Bytes: gunakan source.bytes dan destination.bytes sesuai mapping
		bytesOut := int64F(src, "source.bytes")      // bytes dari attacker ke target
		bytesIn  := int64F(src, "destination.bytes") // bytes dari target ke attacker
		// Fallback ke network.bytes jika keduanya 0
		if bytesIn == 0 && bytesOut == 0 {
			netBytes := int64F(src, "network.bytes")
			bytesOut = netBytes
		}

		// Prioritaskan network.protocol, fallback ke network.transport
		if protocol == "" && proto != ""       { protocol = proto }
		if protocol == "" && transport != ""   { protocol = transport }
		if srcCountry == "" && country != ""   { srcCountry = country }
		if srcCountryISO == "" && countryISO != "" { srcCountryISO = countryISO }
		if srcOrg == "" && org != ""           { srcOrg = org }

		totalBytesIn  += bytesIn
		totalBytesOut += bytesOut

		// Ports unik (long → string)
		if srcPort > 0  { seenPorts[fmt.Sprintf("%d", srcPort)] = true }
		if destPort > 0 { seenPorts[fmt.Sprintf("%d", destPort)] = true }

		// Source IP = attacker
		if srcIP != "" { seenSrcIPs[srcIP] = true }

		// Destination IP = affected host (tidak ada host.name di mapping)
		if destIP != "" { seenDestIPs[destIP] = true }

		// Attack chain — satu step per tactic unik
		if tactic != "" && !seenTactics[tactic] {
			seenTactics[tactic] = true
			idx := len(attackChain)
			colorClass := "s1"
			if idx < len(stepColors) {
				colorClass = stepColors[idx]
			}
			attackChain = append(attackChain, model.AttackStep{
				Step:        idx + 1,
				Tactic:      tactic,
				Name:        technique,
				Description: ruleCategory,
				Timestamp:   formatTsShort(ts),
				ColorClass:  colorClass,
			})
		}

		// MITRE — satu entry per technique unik
		if technique != "" && !seenTechniques[technique] {
			seenTechniques[technique] = true
			url := ""
			if techID != "" {
				url = fmt.Sprintf("https://attack.mitre.org/techniques/%s", techID)
			}
			mitre = append(mitre, model.MitreTechnique{
				TechniqueID:   techID,
				TechniqueName: technique,
				TacticID:      tacticID,
				TacticName:    tactic,
				URL:           url,
			})
		}

		// Timeline — kirim full ISO agar frontend bisa parse & format
		timeline = append(timeline, model.TimelineEvent{
			Timestamp: ts,
			Text:      fmt.Sprintf("%s → %s  [%s]", srcIP, destIP, ruleName),
			DotColor:  severityDotColor(severity),
			Severity:  severity,
		})

		// Correlated events (dibatasi maxEvents)
		if len(events) < maxEvents {
			// Normalise product name → "Suricata" / "Zeek"
			source := normaliseProduct(product)
			events = append(events, model.CorrelatedEvent{
				Timestamp:   formatTsShort(ts),
				SrcIP:       srcIP,
				DestIP:      destIP,
				Signature:   ruleName,
				Source:      source,
				Severity:    severity,
				Action:      "",
				ActionLabel: "—",
			})
		}
	}

	// Build affected hosts dari destination IPs
	// (tidak ada host.name di mapping, gunakan destination.ip)
	var hosts []model.AffectedHost
	for destIP := range seenDestIPs {
		// Jangan masukkan jika IP ini juga merupakan attacker
		if seenSrcIPs[destIP] {
			continue
		}
		hosts = append(hosts, model.AffectedHost{
			Host:        destIP,
			IP:          destIP,
			Role:        "Target",
			EventCount:  0,
			Status:      "investigating",
			StatusLabel: "Investigating",
		})
	}
	// Attacker IPs
	for ip := range seenSrcIPs {
		hosts = append(hosts, model.AffectedHost{
			Host:        ip,
			IP:          ip,
			Role:        "Attacker",
			EventCount:  0,
			Status:      "monitoring",
			StatusLabel: "Monitoring",
			Country:     srcCountry,
			CountryFlag: countryFlag(srcCountryISO),
		})
	}

	// Ports list
	var ports []string
	for p := range seenPorts {
		ports = append(ports, p)
	}

	// Score breakdown
	scoreBreakdown := []model.ScoreComponent{
		{
			Label:      "Event Frequency",
			Score:      len(hits),
			MaxScore:   500,
			Percentage: math.Min(float64(len(hits))/500*100, 100),
			Color:      scoreColor(math.Min(float64(len(hits))/500*100, 100)),
		},
		{
			Label:      "Severity Score",
			Score:      (5 - sevNum) * 20,
			MaxScore:   100,
			Percentage: float64((5 - sevNum) * 20),
			Color:      scoreColor(float64((5 - sevNum) * 20)),
		},
		{
			Label:      "Unique Attackers",
			Score:      len(seenSrcIPs),
			MaxScore:   50,
			Percentage: math.Min(float64(len(seenSrcIPs))/50*100, 100),
			Color:      scoreColor(math.Min(float64(len(seenSrcIPs))/50*100, 100)),
		},
	}

	recommendations := buildRecommendations(severity, seenSrcIPs)

	netCtx := model.NetworkContext{
		SrcCountry:     srcCountry,
		SrcCountryFlag: countryFlag(srcCountryISO),
		SrcASN:         fmt.Sprintf("AS%d", intF(firstSrc, "source.as.number")),
		SrcOrg:         srcOrg,
		Protocol:       protocol,
		PortsInvolved:  ports,
		TotalBytesIn:   totalBytesIn,
		TotalBytesOut:  totalBytesOut,
		BytesInLabel:   fmtBytes(totalBytesIn),
		BytesOutLabel:  fmtBytes(totalBytesOut),
		FlowCount:      int64(len(hits)),
	}
	// Bersihkan ASN jika number = 0
	if netCtx.SrcASN == "AS0" {
		netCtx.SrcASN = srcOrg
	}

	totalUniqueIPs := len(seenSrcIPs) + len(seenDestIPs)

	return model.CorrelationEvent{
		ID:                 docID,
		CorrelationID:      correlationID,
		Title:              ruleName,
		Description:        ruleCategory,
		Severity:           severity,
		Status:             "active",
		StatusLabel:        "Active",
		ConfidenceScore:    confidence,
		ConfidenceLabel:    confLabel,
		CreatedAt:          firstTs,
		FirstSeen:          firstTs,
		LastSeen:           lastTs,
		Duration:           calcDuration(firstTs, lastTs),
		TotalEvents:        int64(len(hits)),
		AffectedHosts:      len(seenDestIPs),
		UniqueIPs:          totalUniqueIPs,
		BlockedCount:       0,
		AttackChain:        attackChain,
		Timeline:           timeline,
		Hosts:              hosts,
		Events:             events,
		MitreTechniques:    mitre,
		ScoreBreakdown:     scoreBreakdown,
		NetworkContext:     netCtx,
		RecommendedActions: recommendations,
	}
}

// normaliseProduct — petakan observer.product ke nama yang tampil di UI
func normaliseProduct(product string) string {
	switch strings.ToLower(product) {
	case "suricata":
		return "Suricata"
	case "zeek":
		return "Zeek"
	}
	if product != "" {
		return product
	}
	return "Suricata" // default
}

// buildRecommendations — generate recommended actions berdasarkan severity
func buildRecommendations(severity string, attackerIPs map[string]bool) []model.RecommendedAction {
	actions := []model.RecommendedAction{}
	priority := 1

	if severity == "critical" || severity == "high" {
		for ip := range attackerIPs {
			actions = append(actions, model.RecommendedAction{
				Priority:    priority,
				Action:      fmt.Sprintf("Block IP %s at firewall", ip),
				Category:    "block",
				Description: fmt.Sprintf("Immediately block source IP %s to prevent further attack progression.", ip),
				Automated:   true,
			})
			priority++
			if priority > 3 {
				break
			}
		}
	}

	actions = append(actions, model.RecommendedAction{
		Priority:    priority,
		Action:      "Isolate affected hosts for forensic analysis",
		Category:    "isolate",
		Description: "Quarantine affected endpoints to prevent lateral movement.",
		Automated:   false,
	})
	priority++

	actions = append(actions, model.RecommendedAction{
		Priority:    priority,
		Action:      "Review and update IDS/IPS signatures",
		Category:    "patch",
		Description: "Ensure detection rules are up to date to catch variants of this attack pattern.",
		Automated:   false,
	})
	priority++

	actions = append(actions, model.RecommendedAction{
		Priority:    priority,
		Action:      "Monitor network traffic for recurrence",
		Category:    "monitor",
		Description: "Set up alerts for any traffic matching this correlation pattern for the next 72 hours.",
		Automated:   true,
	})

	return actions
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

func statusLabel(s string) string {
	switch s {
	case "active":        return "Active"
	case "investigating": return "Investigating"
	case "mitigated":     return "Mitigated"
	case "resolved":      return "Resolved"
	}
	return strings.Title(s)
}

func hostStatusLabel(s string) string {
	switch s {
	case "blocked":       return "Blocked"
	case "investigating": return "Investigating"
	case "monitoring":    return "Monitoring"
	case "mitigated":     return "Mitigated"
	}
	return strings.Title(s)
}

func actionLabel(s string) string {
	switch s {
	case "blocked", "block":             return "Blocked"
	case "mitigated":                    return "Mitigated"
	case "investigating", "investigate": return "Investigating"
	case "monitoring", "monitor":        return "Monitoring"
	case "active":                       return "Active"
	case "allowed", "allow":             return "Allowed"
	case "drop", "dropped":              return "Dropped"
	}
	if s == "" {
		return "—"
	}
	return strings.Title(s)
}

func severityDotColor(severity string) string {
	switch severity {
	case "critical": return "red"
	case "high":     return "orange"
	case "medium":   return "yellow"
	case "low":      return "green"
	}
	return "purple"
}

func scoreColor(pct float64) string {
	if pct >= 75 { return "#00ff88" }
	if pct >= 50 { return "#ffaa00" }
	return "#ef4444"
}

func calcDuration(first, last string) string {
	parse := func(s string) (time.Time, error) {
		t, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			t, err = time.Parse(time.RFC3339, s)
		}
		return t, err
	}
	t1, err1 := parse(first)
	t2, err2 := parse(last)
	if err1 != nil || err2 != nil {
		return ""
	}
	dur := t2.Sub(t1)
	h := int(dur.Hours())
	m := int(dur.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}

func countryFlag(iso string) string {
	if len(iso) != 2 {
		return "🌐"
	}
	iso = strings.ToUpper(iso)
	r1 := rune(iso[0]-'A') + 0x1F1E6
	r2 := rune(iso[1]-'A') + 0x1F1E6
	return string([]rune{r1, r2})
}

func fmtBytes(b int64) string {
	const (
		MB = 1024 * 1024
		GB = MB * 1024
	)
	switch {
	case b >= GB:   return fmt.Sprintf("%.1f GB", float64(b)/GB)
	case b >= MB:   return fmt.Sprintf("%.1f MB", float64(b)/MB)
	case b >= 1024: return fmt.Sprintf("%.1f KB", float64(b)/1024)
	}
	if b == 0 { return "—" }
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

// strF — baca nested string field. ip type di OpenSearch dikembalikan sebagai string.
func strF(m map[string]interface{}, key string) string {
	parts := strings.SplitN(key, ".", 2)
	if len(parts) == 1 {
		switch v := m[key].(type) {
		case string:  return v
		case float64: return fmt.Sprintf("%g", v)
		}
		return ""
	}
	if nested, ok := m[parts[0]].(map[string]interface{}); ok {
		return strF(nested, parts[1])
	}
	return ""
}

// intF — baca nested numeric field (long di mapping → float64 di JSON decode)
func intF(m map[string]interface{}, key string) int {
	parts := strings.SplitN(key, ".", 2)
	if len(parts) == 1 {
		switch v := m[key].(type) {
		case float64: return int(v)
		case int:     return v
		case int64:   return int(v)
		}
		return 0
	}
	if nested, ok := m[parts[0]].(map[string]interface{}); ok {
		return intF(nested, parts[1])
	}
	return 0
}

// int64F — baca nested numeric field sebagai int64
func int64F(m map[string]interface{}, key string) int64 {
	parts := strings.SplitN(key, ".", 2)
	if len(parts) == 1 {
		switch v := m[key].(type) {
		case float64: return int64(v)
		case int64:   return v
		case int:     return int64(v)
		}
		return 0
	}
	if nested, ok := m[parts[0]].(map[string]interface{}); ok {
		return int64F(nested, parts[1])
	}
	return 0
}

func boolF(m map[string]interface{}, key string) bool {
	v, _ := m[key].(bool)
	return v
}