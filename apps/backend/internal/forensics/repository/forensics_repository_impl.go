package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"

	"backend/internal/forensics/model"
)

type ForensicsRepositoryImpl struct {
	osClient *opensearch.Client
}

func NewForensicsRepository(osClient *opensearch.Client) ForensicsRepository {
	return &ForensicsRepositoryImpl{osClient: osClient}
}

func trToGte(tr model.TimeRange) string {
	switch tr {
	case model.TimeRange1H:
		return "now-1h"
	case model.TimeRange6H:
		return "now-6h"
	case model.TimeRange24H:
		return "now-24h"
	case model.TimeRange7D:
		return "now-7d"
	case model.TimeRange30D:
		return "now-30d"
	default:
		return "now-1h"
	}
}

func trPrevBounds(tr model.TimeRange) (string, string) {
	switch tr {
	case model.TimeRange1H:
		return "now-2h", "now-1h"
	case model.TimeRange6H:
		return "now-12h", "now-6h"
	case model.TimeRange24H:
		return "now-48h", "now-24h"
	case model.TimeRange7D:
		return "now-14d", "now-7d"
	case model.TimeRange30D:
		return "now-60d", "now-30d"
	default:
		return "now-2h", "now-1h"
	}
}

func (r *ForensicsRepositoryImpl) executeQuery(ctx context.Context, query map[string]interface{}, index string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := r.osClient.Search(
		r.osClient.Search.WithContext(ctx),
		r.osClient.Search.WithIndex(index),
		r.osClient.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("error executing search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("search error: %s - %s", res.Status(), string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}
	return result, nil
}

func (r *ForensicsRepositoryImpl) GetStats(ctx context.Context, tr model.TimeRange) (*model.ForensicsStats, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": trToGte(tr),
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"active_investigations": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "case_id.keyword",
				},
			},
			"total_evidence_size": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "evidence_size_bytes",
				},
			},
			"pending_analysis": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"status.keyword": "pending",
					},
				},
			},
			"chain_intact": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"chain_verified": true,
					},
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "forensics-*")
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	activeInv := int64(aggs["active_investigations"].(map[string]interface{})["value"].(float64))
	evidenceSize := int64(aggs["total_evidence_size"].(map[string]interface{})["value"].(float64) / (1024 * 1024 * 1024)) // Convert to GB
	pending := int64(aggs["pending_analysis"].(map[string]interface{})["doc_count"].(float64))
	chainIntact := int64(aggs["chain_intact"].(map[string]interface{})["doc_count"].(float64))

	// Get previous period stats for comparison
	prevFrom, prevTo := trPrevBounds(tr)
	prevQuery := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": prevFrom,
								"lt":  prevTo,
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"active_investigations": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "case_id.keyword",
				},
			},
			"total_evidence_size": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "evidence_size_bytes",
				},
			},
			"pending_analysis": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"status.keyword": "pending",
					},
				},
			},
		},
	}

	prevResult, _ := r.executeQuery(ctx, prevQuery, "forensics-*")
	var prevActiveInv, prevEvidenceSize, prevPending int64
	if prevResult != nil {
		prevAggs := prevResult["aggregations"].(map[string]interface{})
		prevActiveInv = int64(prevAggs["active_investigations"].(map[string]interface{})["value"].(float64))
		prevEvidenceSize = int64(prevAggs["total_evidence_size"].(map[string]interface{})["value"].(float64) / (1024 * 1024 * 1024))
		prevPending = int64(prevAggs["pending_analysis"].(map[string]interface{})["doc_count"].(float64))
	}

	return &model.ForensicsStats{
		ActiveInvestigations: activeInv,
		EvidenceCollectedGB:  evidenceSize,
		ChainOfCustodyIntact: chainIntact,
		PendingAnalysis:      pending,
		InvestigationsChange: activeInv - prevActiveInv,
		EvidenceChange:       evidenceSize - prevEvidenceSize,
		AnalysisChange:       pending - prevPending,
	}, nil
}

func (r *ForensicsRepositoryImpl) GetActiveInvestigations(ctx context.Context, tr model.TimeRange, topN int) ([]model.Investigation, error) {
	query := map[string]interface{}{
		"size": topN,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": trToGte(tr),
							},
						},
					},
				},
			},
		},
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": "desc",
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "forensics-investigations-*")
	if err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	investigations := make([]model.Investigation, 0, len(hits))

	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})
		inv := model.Investigation{
			CaseID:          getStringField(source, "case_id"),
			RelatedIncident: getStringField(source, "related_incident"),
			Type:            getStringField(source, "investigation_type"),
			Investigator:    getStringField(source, "investigator"),
			EvidenceItems:   getStringField(source, "evidence_items"),
			Status:          getStringField(source, "status"),
			Started:         getStringField(source, "started_at"),
			Priority:        getStringField(source, "priority"),
		}
		investigations = append(investigations, inv)
	}

	return investigations, nil
}

func (r *ForensicsRepositoryImpl) GetEvidenceRepository(ctx context.Context, tr model.TimeRange, topN int) ([]model.Evidence, error) {
	query := map[string]interface{}{
		"size": topN,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": trToGte(tr),
							},
						},
					},
				},
			},
		},
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": "desc",
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "forensics-evidence-*")
	if err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	evidence := make([]model.Evidence, 0, len(hits))

	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})
		ev := model.Evidence{
			EvidenceID: getStringField(source, "evidence_id"),
			Type:       getStringField(source, "evidence_type"),
			SizeGB:     getStringField(source, "size_gb"),
			Hash:       getStringField(source, "sha256_hash"),
			Collected:  getStringField(source, "collected_at"),
			CaseID:     getStringField(source, "case_id"),
			Status:     getStringField(source, "status"),
		}
		evidence = append(evidence, ev)
	}

	return evidence, nil
}

func (r *ForensicsRepositoryImpl) GetEvidenceTypeDistribution(ctx context.Context, tr model.TimeRange) ([]model.EvidenceTypeDistribution, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": trToGte(tr),
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"evidence_types": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "evidence_type.keyword",
					"size":  10,
				},
				"aggs": map[string]interface{}{
					"total_size": map[string]interface{}{
						"sum": map[string]interface{}{
							"field": "evidence_size_bytes",
						},
					},
				},
			},
			"total_size": map[string]interface{}{
				"sum": map[string]interface{}{
					"field": "evidence_size_bytes",
				},
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "forensics-evidence-*")
	if err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	totalSize := aggs["total_size"].(map[string]interface{})["value"].(float64)
	buckets := aggs["evidence_types"].(map[string]interface{})["buckets"].([]interface{})

	distribution := make([]model.EvidenceTypeDistribution, 0, len(buckets))
	for _, bucket := range buckets {
		b := bucket.(map[string]interface{})
		sizeBytes := b["total_size"].(map[string]interface{})["value"].(float64)
		sizeGB := sizeBytes / (1024 * 1024 * 1024)
		percentage := (sizeBytes / totalSize) * 100

		dist := model.EvidenceTypeDistribution{
			Type:        b["key"].(string),
			Count:       int64(b["doc_count"].(float64)),
			TotalSizeGB: sizeGB,
			Percentage:  percentage,
		}
		distribution = append(distribution, dist)
	}

	return distribution, nil
}

func (r *ForensicsRepositoryImpl) GetForensicTools(ctx context.Context) ([]model.ForensicTool, error) {
	// This would typically come from a tools status index or configuration
	tools := []model.ForensicTool{
		{Name: "Disk Forensics", Icon: "💾", Description: "Analyze disk images and file systems", ActiveTasks: 3, Status: "active"},
		{Name: "Memory Analysis", Icon: "🧠", Description: "Extract artifacts from RAM dumps", ActiveTasks: 2, Status: "active"},
		{Name: "Network Forensics", Icon: "🌐", Description: "Analyze PCAP and network traffic", ActiveTasks: 5, Status: "active"},
		{Name: "Malware Analysis", Icon: "🦠", Description: "Static and dynamic malware examination", ActiveTasks: 4, Status: "active"},
		{Name: "Mobile Forensics", Icon: "📱", Description: "Extract data from mobile devices", ActiveTasks: 0, Status: "idle"},
		{Name: "Cloud Forensics", Icon: "☁️", Description: "Investigate cloud-based incidents", ActiveTasks: 1, Status: "active"},
	}

	return tools, nil
}

func (r *ForensicsRepositoryImpl) GetTimeline(ctx context.Context, caseID string) ([]model.TimelineEvent, error) {
	query := map[string]interface{}{
		"size": 50,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"term": map[string]interface{}{
							"case_id.keyword": caseID,
						},
					},
				},
			},
		},
		"sort": []interface{}{
			map[string]interface{}{
				"event_time": "asc",
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "forensics-timeline-*")
	if err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	timeline := make([]model.TimelineEvent, 0, len(hits))

	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})
		event := model.TimelineEvent{
			Time:        getStringField(source, "event_time"),
			Event:       getStringField(source, "event_name"),
			Detail:      getStringField(source, "event_detail"),
			EvidenceRef: getStringField(source, "evidence_reference"),
			Type:        getStringField(source, "event_type"),
		}
		timeline = append(timeline, event)
	}

	return timeline, nil
}

func (r *ForensicsRepositoryImpl) GetChainOfCustody(ctx context.Context, evidenceID string) ([]model.ChainOfCustodyRecord, error) {
	query := map[string]interface{}{
		"size": 100,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"term": map[string]interface{}{
							"evidence_id.keyword": evidenceID,
						},
					},
				},
			},
		},
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": "asc",
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "forensics-custody-*")
	if err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	records := make([]model.ChainOfCustodyRecord, 0, len(hits))

	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})
		record := model.ChainOfCustodyRecord{
			Action:      getStringField(source, "action"),
			PerformedBy: getStringField(source, "performed_by"),
			Timestamp:   getStringField(source, "@timestamp"),
			Location:    getStringField(source, "location"),
			Verified:    getBoolField(source, "verified"),
		}
		records = append(records, record)
	}

	return records, nil
}

func (r *ForensicsRepositoryImpl) GetAnalysisProgress(ctx context.Context, caseID string) ([]model.AnalysisProgress, error) {
	query := map[string]interface{}{
		"size": 1,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"term": map[string]interface{}{
							"case_id.keyword": caseID,
						},
					},
				},
			},
		},
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": "desc",
			},
		},
	}

	result, err := r.executeQuery(ctx, query, "forensics-analysis-*")
	if err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	if len(hits) == 0 {
		return []model.AnalysisProgress{}, nil
	}

	source := hits[0].(map[string]interface{})["_source"].(map[string]interface{})
	stages := source["progress_stages"].([]interface{})
	
	progress := make([]model.AnalysisProgress, 0, len(stages))
	for _, stage := range stages {
		s := stage.(map[string]interface{})
		prog := model.AnalysisProgress{
			Stage:    getStringField(s, "stage"),
			Progress: getFloatField(s, "progress"),
			Status:   getStringField(s, "status"),
		}
		progress = append(progress, prog)
	}

	return progress, nil
}

func getStringField(source map[string]interface{}, field string) string {
	if val, ok := source[field]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getBoolField(source map[string]interface{}, field string) bool {
	if val, ok := source[field]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

func getFloatField(source map[string]interface{}, field string) float64 {
	if val, ok := source[field]; ok {
		if f, ok := val.(float64); ok {
			return f
		}
	}
	return 0.0
}
