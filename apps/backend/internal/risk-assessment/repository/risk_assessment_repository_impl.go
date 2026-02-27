package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/risk-assessment/model"
)

type RiskAssessmentRepositoryImpl struct {
	client *opensearch.Client
}

func NewRiskAssessmentRepository(client *opensearch.Client) *RiskAssessmentRepositoryImpl {
	return &RiskAssessmentRepositoryImpl{
		client: client,
	}
}

func (r *RiskAssessmentRepositoryImpl) GetRiskStats(ctx context.Context) (*model.RiskStats, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-30d",
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"event_type": "http",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"critical_risks": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"http.status": map[string]interface{}{
							"gte": 500,
						},
					},
				},
			},
			"high_risks": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"http.status": map[string]interface{}{
							"gte": 400,
							"lt":  500,
						},
					},
				},
			},
			"avg_response_time": map[string]interface{}{
				"avg": map[string]interface{}{
					"field": "http.length",
				},
			},
			"unique_sources": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "source.ip",
				},
			},
			"success_requests": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"http.status": 200,
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response from OpenSearch: %s", res.String())
	}

	var result struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
		} `json:"hits"`
		Aggregations struct {
			CriticalRisks struct {
				DocCount int64 `json:"doc_count"`
			} `json:"critical_risks"`
			HighRisks struct {
				DocCount int64 `json:"doc_count"`
			} `json:"high_risks"`
			AvgResponseTime struct {
				Value float64 `json:"value"`
			} `json:"avg_response_time"`
			UniqueSources struct {
				Value int64 `json:"value"`
			} `json:"unique_sources"`
			SuccessRequests struct {
				DocCount int64 `json:"doc_count"`
			} `json:"success_requests"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	totalRequests := result.Hits.Total.Value
	avgRiskScore := 5.0
	if result.Aggregations.CriticalRisks.DocCount > 0 {
		avgRiskScore = 8.5
	} else if result.Aggregations.HighRisks.DocCount > 0 {
		avgRiskScore = 6.5
	}

	complianceRate := 0.0
	if totalRequests > 0 {
		complianceRate = (float64(result.Aggregations.SuccessRequests.DocCount) / float64(totalRequests)) * 100
	}

	prevQuery := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-60d",
								"lt":  "now-30d",
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"event_type": "http",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"critical_risks": map[string]interface{}{
				"filter": map[string]interface{}{
					"range": map[string]interface{}{
						"http.status": map[string]interface{}{
							"gte": 500,
						},
					},
				},
			},
			"success_requests": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"http.status": 200,
					},
				},
			},
		},
	}

	var prevBuf bytes.Buffer
	json.NewEncoder(&prevBuf).Encode(prevQuery)

	prevRes, _ := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&prevBuf),
	)

	var criticalChange int64 = 0
	var riskScoreChange float64 = 0.0
	var complianceChange float64 = 0.0

	if prevRes != nil && !prevRes.IsError() {
		var prevResult struct {
			Hits struct {
				Total struct {
					Value int64 `json:"value"`
				} `json:"total"`
			} `json:"hits"`
			Aggregations struct {
				CriticalRisks struct {
					DocCount int64 `json:"doc_count"`
				} `json:"critical_risks"`
				SuccessRequests struct {
					DocCount int64 `json:"doc_count"`
				} `json:"success_requests"`
			} `json:"aggregations"`
		}

		if err := json.NewDecoder(prevRes.Body).Decode(&prevResult); err == nil {
			criticalChange = result.Aggregations.CriticalRisks.DocCount - prevResult.Aggregations.CriticalRisks.DocCount

			prevAvgScore := 5.0
			if prevResult.Aggregations.CriticalRisks.DocCount > 0 {
				prevAvgScore = 8.5
			}
			riskScoreChange = avgRiskScore - prevAvgScore

			prevComplianceRate := 0.0
			if prevResult.Hits.Total.Value > 0 {
				prevComplianceRate = (float64(prevResult.Aggregations.SuccessRequests.DocCount) / float64(prevResult.Hits.Total.Value)) * 100
			}
			complianceChange = complianceRate - prevComplianceRate
		}
		prevRes.Body.Close()
	}

	stats := &model.RiskStats{
		CriticalRisks:     result.Aggregations.CriticalRisks.DocCount,
		OverallRiskScore:  avgRiskScore,
		RiskTreatments:    result.Aggregations.UniqueSources.Value,
		ComplianceRate:    complianceRate,
		CriticalChange:    criticalChange,
		RiskScoreChange:   riskScoreChange,
		ActiveMitigations: result.Aggregations.SuccessRequests.DocCount,
		ComplianceChange:  complianceChange,
	}

	return stats, nil
}

func (r *RiskAssessmentRepositoryImpl) GetTopRisks(ctx context.Context, limit int, severity string, category string) ([]model.Risk, error) {
	if limit <= 0 {
		limit = 20
	}

	mustConditions := []interface{}{
		map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-30d",
				},
			},
		},
		map[string]interface{}{
			"term": map[string]interface{}{
				"event_type": "http",
			},
		},
	}

	if severity == "critical" {
		mustConditions = append(mustConditions, map[string]interface{}{
			"range": map[string]interface{}{
				"http.status": map[string]interface{}{
					"gte": 500,
				},
			},
		})
	} else if severity == "high" {
		mustConditions = append(mustConditions, map[string]interface{}{
			"range": map[string]interface{}{
				"http.status": map[string]interface{}{
					"gte": 400,
					"lt":  500,
				},
			},
		})
	} else if severity == "medium" {
		mustConditions = append(mustConditions, map[string]interface{}{
			"range": map[string]interface{}{
				"http.status": map[string]interface{}{
					"gte": 300,
					"lt":  400,
				},
			},
		})
	} else if severity == "low" {
		mustConditions = append(mustConditions, map[string]interface{}{
			"range": map[string]interface{}{
				"http.status": map[string]interface{}{
					"gte": 200,
					"lt":  300,
				},
			},
		})
	}

	if category != "" && category != "all" {
		mustConditions = append(mustConditions, map[string]interface{}{
			"term": map[string]interface{}{
				"event.module.keyword": category,
			},
		})
	}

	query := map[string]interface{}{
		"size": limit,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": mustConditions,
			},
		},
		"sort": []interface{}{
			map[string]interface{}{
				"http.status": "desc",
			},
			map[string]interface{}{
				"@timestamp": "desc",
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response from OpenSearch: %s", res.String())
	}

	var result struct {
		Hits struct {
			Hits []struct {
				Source map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	var risks []model.Risk
	for _, hit := range result.Hits.Hits {
		src := hit.Source

		timestampStr := getString(src, "@timestamp")
		identified, _ := time.Parse(time.RFC3339, timestampStr)

		httpStatus := int(getFloat64(src, "http.status"))
		riskScore := calculateRiskScoreFromStatus(httpStatus)
		likelihood := calculateLikelihood(httpStatus)
		impact := calculateImpact(httpStatus)

		urlPath := getString(src, "url.path")
		treatment := "Monitor"
		if httpStatus >= 500 {
			treatment = "Mitigate"
		} else if httpStatus >= 400 {
			treatment = "Transfer"
		}

		status := "Active"
		if httpStatus == 200 {
			status = "Resolved"
		}

		description := fmt.Sprintf("%s request to %s returned status %d from %s",
			getString(src, "http.http_method"),
			urlPath,
			httpStatus,
			getString(src, "source.ip"))

		risk := model.Risk{
			RiskID:         fmt.Sprintf("RISK-%d", int(getFloat64(src, "flow_id"))),
			Description:    description,
			Category:       getString(src, "event.module"),
			Likelihood:     likelihood,
			Impact:         impact,
			RiskScore:      riskScore,
			Treatment:      treatment,
			Status:         status,
			Owner:          getString(src, "observer.name"),
			IdentifiedDate: identified,
			LastReviewed:   identified,
			MitigationPlan: fmt.Sprintf("Review %s access to %s", getString(src, "source.ip"), getString(src, "url.domain")),
			ResidualRisk:   riskScore * 0.3,
		}

		risks = append(risks, risk)
	}

	return risks, nil
}

func (r *RiskAssessmentRepositoryImpl) GetRiskHeatmap(ctx context.Context) ([]model.RiskHeatmapCell, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-30d",
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"event_type": "http",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"status_ranges": map[string]interface{}{
				"range": map[string]interface{}{
					"field": "http.status",
					"ranges": []interface{}{
						map[string]interface{}{"key": "2xx", "from": 200, "to": 300},
						map[string]interface{}{"key": "3xx", "from": 300, "to": 400},
						map[string]interface{}{"key": "4xx", "from": 400, "to": 500},
						map[string]interface{}{"key": "5xx", "from": 500, "to": 600},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response from OpenSearch: %s", res.String())
	}

	var result struct {
		Aggregations struct {
			StatusRanges struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
				} `json:"buckets"`
			} `json:"status_ranges"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	likelihoodLevels := []string{"Rare", "Unlikely", "Possible", "Likely", "Almost Certain"}
	impactLevels := []string{"Insignificant", "Minor", "Moderate", "Major", "Severe"}

	var cells []model.RiskHeatmapCell

	for i, likelihood := range likelihoodLevels {
		for j, impact := range impactLevels {
			count := int64(0)
			avgScore := float64(i+j+2) * 0.8

			if len(result.Aggregations.StatusRanges.Buckets) > 0 {
				bucketIdx := (i + j) % len(result.Aggregations.StatusRanges.Buckets)
				if bucketIdx < len(result.Aggregations.StatusRanges.Buckets) {
					count = result.Aggregations.StatusRanges.Buckets[bucketIdx].DocCount / 5
				}
			}

			cell := model.RiskHeatmapCell{
				Likelihood:   likelihood,
				Impact:       impact,
				Count:        count,
				AverageScore: avgScore,
			}
			cells = append(cells, cell)
		}
	}

	return cells, nil
}

func (r *RiskAssessmentRepositoryImpl) GetRiskCategories(ctx context.Context) ([]model.RiskCategory, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-30d",
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"event_type": "http",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"categories": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "event.module.keyword",
					"size":  15,
				},
				"aggs": map[string]interface{}{
					"avg_score": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "http.status",
						},
					},
					"critical": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.status": map[string]interface{}{
									"gte": 500,
								},
							},
						},
					},
					"high": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.status": map[string]interface{}{
									"gte": 400,
									"lt":  500,
								},
							},
						},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response from OpenSearch: %s", res.String())
	}

	var result struct {
		Aggregations struct {
			Categories struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
					AvgScore struct {
						Value float64 `json:"value"`
					} `json:"avg_score"`
					Critical struct {
						DocCount int64 `json:"doc_count"`
					} `json:"critical"`
					High struct {
						DocCount int64 `json:"doc_count"`
					} `json:"high"`
				} `json:"buckets"`
			} `json:"categories"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	var categories []model.RiskCategory
	for _, bucket := range result.Aggregations.Categories.Buckets {
		avgRiskScore := calculateRiskScoreFromStatus(int(bucket.AvgScore.Value))

		category := model.RiskCategory{
			Category:         bucket.Key,
			TotalRisks:       bucket.DocCount,
			CriticalCount:    bucket.Critical.DocCount,
			HighCount:        bucket.High.DocCount,
			AverageRiskScore: avgRiskScore,
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func (r *RiskAssessmentRepositoryImpl) GetRiskTrends(ctx context.Context, days int) ([]model.RiskTrend, error) {
	if days <= 0 {
		days = 30
	}

	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": fmt.Sprintf("now-%dd/d", days),
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"event_type": "http",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"trends": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": "day",
					"format":            "yyyy-MM-dd",
				},
				"aggs": map[string]interface{}{
					"avg_risk": map[string]interface{}{
						"avg": map[string]interface{}{
							"field": "http.status",
						},
					},
					"critical": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.status": map[string]interface{}{
									"gte": 500,
								},
							},
						},
					},
					"high": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.status": map[string]interface{}{
									"gte": 400,
									"lt":  500,
								},
							},
						},
					},
					"medium": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.status": map[string]interface{}{
									"gte": 300,
									"lt":  400,
								},
							},
						},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response from OpenSearch: %s", res.String())
	}

	var result struct {
		Aggregations struct {
			Trends struct {
				Buckets []struct {
					KeyAsString string `json:"key_as_string"`
					DocCount    int64  `json:"doc_count"`
					AvgRisk     struct {
						Value float64 `json:"value"`
					} `json:"avg_risk"`
					Critical struct {
						DocCount int64 `json:"doc_count"`
					} `json:"critical"`
					High struct {
						DocCount int64 `json:"doc_count"`
					} `json:"high"`
					Medium struct {
						DocCount int64 `json:"doc_count"`
					} `json:"medium"`
				} `json:"buckets"`
			} `json:"trends"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	var trends []model.RiskTrend
	for _, bucket := range result.Aggregations.Trends.Buckets {
		avgRiskScore := calculateRiskScoreFromStatus(int(bucket.AvgRisk.Value))

		trend := model.RiskTrend{
			Date:          bucket.KeyAsString,
			TotalRisks:    bucket.DocCount,
			CriticalCount: bucket.Critical.DocCount,
			HighCount:     bucket.High.DocCount,
			MediumCount:   bucket.Medium.DocCount,
			AverageScore:  avgRiskScore,
		}
		trends = append(trends, trend)
	}

	return trends, nil
}

func (r *RiskAssessmentRepositoryImpl) GetTreatmentPlans(ctx context.Context) ([]model.RiskTreatmentPlan, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-30d",
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"event_type": "http",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"status_groups": map[string]interface{}{
				"range": map[string]interface{}{
					"field": "http.status",
					"ranges": []interface{}{
						map[string]interface{}{"key": "Success", "from": 200, "to": 300},
						map[string]interface{}{"key": "Redirect", "from": 300, "to": 400},
						map[string]interface{}{"key": "Client Error", "from": 400, "to": 500},
						map[string]interface{}{"key": "Server Error", "from": 500, "to": 600},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response from OpenSearch: %s", res.String())
	}

	var result struct {
		Aggregations struct {
			StatusGroups struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
				} `json:"buckets"`
			} `json:"status_groups"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	var plans []model.RiskTreatmentPlan
	for _, bucket := range result.Aggregations.StatusGroups.Buckets {
		treatment := "Monitor"
		if bucket.Key == "Server Error" {
			treatment = "Mitigate"
		} else if bucket.Key == "Client Error" {
			treatment = "Transfer"
		} else if bucket.Key == "Success" {
			treatment = "Accept"
		}

		completedCount := int64(0)
		inProgressCount := int64(0)
		pendingCount := bucket.DocCount

		if bucket.Key == "Success" {
			completedCount = bucket.DocCount
			inProgressCount = 0
			pendingCount = 0
		} else if bucket.Key == "Server Error" || bucket.Key == "Client Error" {
			inProgressCount = bucket.DocCount / 2
			pendingCount = bucket.DocCount - inProgressCount
		}

		completionRate := 0.0
		if bucket.DocCount > 0 {
			completionRate = (float64(completedCount) / float64(bucket.DocCount)) * 100
		}

		plan := model.RiskTreatmentPlan{
			Treatment:       treatment,
			RiskCount:       bucket.DocCount,
			CompletedCount:  completedCount,
			InProgressCount: inProgressCount,
			PendingCount:    pendingCount,
			CompletionRate:  completionRate,
		}
		plans = append(plans, plan)
	}

	return plans, nil
}

func (r *RiskAssessmentRepositoryImpl) GetComplianceMetrics(ctx context.Context) ([]model.ComplianceMetric, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-30d",
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"event_type": "http",
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"sensors": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "sensor_name.keyword",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					"success": map[string]interface{}{
						"filter": map[string]interface{}{
							"term": map[string]interface{}{
								"http.status": 200,
							},
						},
					},
					"failures": map[string]interface{}{
						"filter": map[string]interface{}{
							"range": map[string]interface{}{
								"http.status": map[string]interface{}{
									"gte": 400,
								},
							},
						},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response from OpenSearch: %s", res.String())
	}

	var result struct {
		Aggregations struct {
			Sensors struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
					Success  struct {
						DocCount int64 `json:"doc_count"`
					} `json:"success"`
					Failures struct {
						DocCount int64 `json:"doc_count"`
					} `json:"failures"`
				} `json:"buckets"`
			} `json:"sensors"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	var metrics []model.ComplianceMetric
	for _, bucket := range result.Aggregations.Sensors.Buckets {
		complianceRate := 0.0
		if bucket.DocCount > 0 {
			complianceRate = (float64(bucket.Success.DocCount) / float64(bucket.DocCount)) * 100
		}

		metric := model.ComplianceMetric{
			Framework:           bucket.Key,
			TotalControls:       bucket.DocCount,
			ImplementedControls: bucket.Success.DocCount,
			ComplianceRate:      complianceRate,
			GapCount:            bucket.Failures.DocCount,
		}

		metrics = append(metrics, metric)
	}

	return metrics, nil
}

func (r *RiskAssessmentRepositoryImpl) SearchRisks(ctx context.Context, query string, limit int) ([]model.Risk, error) {
	if limit <= 0 {
		limit = 50
	}

	searchQuery := map[string]interface{}{
		"size": limit,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"term": map[string]interface{}{
							"event_type": "http",
						},
					},
				},
				"should": []interface{}{
					map[string]interface{}{
						"match": map[string]interface{}{
							"url.path": map[string]interface{}{
								"query": query,
								"boost": 3,
							},
						},
					},
					map[string]interface{}{
						"match": map[string]interface{}{
							"url.domain": query,
						},
					},
					map[string]interface{}{
						"match": map[string]interface{}{
							"source.ip": query,
						},
					},
					map[string]interface{}{
						"match": map[string]interface{}{
							"event.module": query,
						},
					},
				},
				"minimum_should_match": 1,
			},
		},
		"sort": []interface{}{
			"_score",
			map[string]interface{}{
				"http.status": "desc",
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchQuery); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("s1-engine2-*"),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response from OpenSearch: %s", res.String())
	}

	var result struct {
		Hits struct {
			Hits []struct {
				Source map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	var risks []model.Risk
	for _, hit := range result.Hits.Hits {
		src := hit.Source

		timestampStr := getString(src, "@timestamp")
		identified, _ := time.Parse(time.RFC3339, timestampStr)

		httpStatus := int(getFloat64(src, "http.status"))
		riskScore := calculateRiskScoreFromStatus(httpStatus)

		risk := model.Risk{
			RiskID:         fmt.Sprintf("RISK-%d", int(getFloat64(src, "flow_id"))),
			Description:    fmt.Sprintf("%s %s", getString(src, "http.http_method"), getString(src, "url.path")),
			Category:       getString(src, "event.module"),
			Likelihood:     calculateLikelihood(httpStatus),
			Impact:         calculateImpact(httpStatus),
			RiskScore:      riskScore,
			Treatment:      getTreatmentFromStatus(httpStatus),
			Status:         getStatusFromHTTP(httpStatus),
			Owner:          getString(src, "observer.name"),
			IdentifiedDate: identified,
			LastReviewed:   identified,
			MitigationPlan: fmt.Sprintf("Monitor %s access", getString(src, "url.domain")),
			ResidualRisk:   riskScore * 0.3,
		}

		risks = append(risks, risk)
	}

	return risks, nil
}

func getString(m map[string]interface{}, key string) string {
	keys := splitKeys(key)
	current := m

	for i, k := range keys {
		if i == len(keys)-1 {
			if val, ok := current[k]; ok {
				if str, ok := val.(string); ok {
					return str
				}
			}
			return ""
		}

		if val, ok := current[k]; ok {
			if nested, ok := val.(map[string]interface{}); ok {
				current = nested
			} else {
				return ""
			}
		} else {
			return ""
		}
	}

	return ""
}

func getFloat64(m map[string]interface{}, key string) float64 {
	keys := splitKeys(key)
	current := m

	for i, k := range keys {
		if i == len(keys)-1 {
			if val, ok := current[k]; ok {
				if f, ok := val.(float64); ok {
					return f
				}
			}
			return 0.0
		}

		if val, ok := current[k]; ok {
			if nested, ok := val.(map[string]interface{}); ok {
				current = nested
			} else {
				return 0.0
			}
		} else {
			return 0.0
		}
	}

	return 0.0
}

func splitKeys(key string) []string {
	result := []string{}
	current := ""

	for _, char := range key {
		if char == '.' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}

	if current != "" {
		result = append(result, current)
	}

	return result
}

func calculateRiskScoreFromStatus(status int) float64 {
	if status >= 500 {
		return 9.0
	} else if status >= 400 {
		return 7.0
	} else if status >= 300 {
		return 4.5
	}
	return 2.0
}

func calculateLikelihood(status int) string {
	if status >= 500 {
		return "Almost Certain"
	} else if status >= 400 {
		return "Likely"
	} else if status >= 300 {
		return "Possible"
	}
	return "Unlikely"
}

func calculateImpact(status int) string {
	if status >= 500 {
		return "Severe"
	} else if status >= 400 {
		return "Major"
	} else if status >= 300 {
		return "Moderate"
	}
	return "Minor"
}

func getTreatmentFromStatus(status int) string {
	if status >= 500 {
		return "Mitigate"
	} else if status >= 400 {
		return "Transfer"
	} else if status >= 300 {
		return "Monitor"
	}
	return "Accept"
}

func getStatusFromHTTP(status int) string {
	if status == 200 {
		return "Resolved"
	} else if status >= 400 {
		return "Active"
	}
	return "Under Review"
}

func calculateRiskLevel(score float64) string {
	if score >= 8.0 {
		return "Critical"
	} else if score >= 6.0 {
		return "High"
	} else if score >= 4.0 {
		return "Medium"
	}
	return "Low"
}