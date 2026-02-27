package repository

import (
	"context"

	"backend/internal/threat-intelligence/model"
)

// ThreatIntelligenceRepository mendefinisikan semua operasi data untuk halaman Threat Intelligence Hub.
// Semua data berasal dari ndr-s1-engine2-* (Suricata) dengan field sesuai mapping:
//   - event.severity (pengganti alert.severity): 1=Critical, 2=High, 3=Medium
//   - rule.name      (pengganti alert.signature)
//   - rule.category  (pengganti alert.category)
//   - event.kind=alert untuk memfilter hanya alert events
//
// Widget yang memerlukan data eksternal (feed providers, CVE database, IOC enrichment)
// TIDAK dimasukkan karena data tersebut tidak tersedia di index yang ada.

type ThreatIntelligenceRepository interface {
	// GetIntelStats mengambil 4 stat cards:
	// - IOCCount (cardinality source.ip), IOCToday, IOCChangePercent
	// - ActiveThreatTypes (cardinality rule.category)
	// - HighConfidence (count event.severity in [1,2]), HighConfidenceToday, HighChangePercent
	// - MatchingIPs (cardinality destination.ip)
	GetIntelStats(ctx context.Context, tr model.TimeRange) (*model.IntelStats, error)

	// GetIocTypeDistribution mengambil distribusi rule.category untuk chart donut/bar.
	GetIocTypeDistribution(ctx context.Context, tr model.TimeRange) ([]model.IocTypeItem, error)

	// GetRecentSourceIPs mengambil top attacking source IPs dengan konteks geo,
	// rule.category, event.severity, dan last seen timestamp.
	GetRecentSourceIPs(ctx context.Context, tr model.TimeRange, topN int) ([]model.SourceIPEntry, error)

	// GetCampaigns mengambil alert groups unik (dedup by rule.name) beserta metadata:
	// rule.category, event.severity, threat.tactic/technique, tags, cardinality src/dst IP.
	GetCampaigns(ctx context.Context, tr model.TimeRange) ([]model.ThreatCampaign, error)

	// GetCampaignTrends mengambil time-series per rule.category (top N).
	// Single query dengan sub-aggregation — tidak ada N+1.
	GetCampaignTrends(ctx context.Context, tr model.TimeRange, topN int) ([]model.CampaignTrend, error)
}