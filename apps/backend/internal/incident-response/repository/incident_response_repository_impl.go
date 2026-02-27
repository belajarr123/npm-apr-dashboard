package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"backend/internal/incident-response/model"
)

type IncidentResponseRepositoryImpl struct {
	client *opensearch.Client
}

func NewIncidentResponseRepository(client *opensearch.Client) *IncidentResponseRepositoryImpl {
	return &IncidentResponseRepositoryImpl{
		client: client,
	}
}

// GetResponseStats retrieves overall incident response statistics
func (r *IncidentResponseRepositoryImpl) GetResponseStats(ctx context.Context) (*model.ResponseStats, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
				},
			},
		},
		"aggs": map[string]interface{}{
			"active_playbooks": map[string]interface{}{
				"cardinality": map[string]interface{}{
					"field": "playbook.id.keyword",
				},
			},
			"running_playbooks": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"playbook.status.keyword": "running",
					},
				},
			},
			"success_rate": map[string]interface{}{
				"avg": map[string]interface{}{
					"field": "playbook.success_rate",
				},
			},
			"containment_time": map[string]interface{}{
				"avg": map[string]interface{}{
					"field": "response.containment_time_minutes",
				},
			},
			"escalated": map[string]interface{}{
				"filter": map[string]interface{}{
					"term": map[string]interface{}{
						"incident.escalated": true,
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
		r.client.Search.WithIndex("incident-response-*"),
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
			ActivePlaybooks struct {
				Value int64 `json:"value"`
			} `json:"active_playbooks"`
			RunningPlaybooks struct {
				DocCount int64 `json:"doc_count"`
			} `json:"running_playbooks"`
			SuccessRate struct {
				Value float64 `json:"value"`
			} `json:"success_rate"`
			ContainmentTime struct {
				Value float64 `json:"value"`
			} `json:"containment_time"`
			Escalated struct {
				DocCount int64 `json:"doc_count"`
			} `json:"escalated"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	containmentMins := int(result.Aggregations.ContainmentTime.Value)
	
	stats := &model.ResponseStats{
		ActivePlaybooks:      result.Aggregations.ActivePlaybooks.Value,
		RunningPlaybooks:     result.Aggregations.RunningPlaybooks.DocCount,
		SuccessRate:          result.Aggregations.SuccessRate.Value,
		SuccessRateChange:    1.8, // This should be calculated from historical data
		AvgContainmentTime:   fmt.Sprintf("%dm", containmentMins),
		ContainmentImprovement: "-7m",
		EscalatedCases:       result.Aggregations.Escalated.DocCount,
	}

	return stats, nil
}

// GetWorkflowPhases retrieves NIST incident response lifecycle phases
func (r *IncidentResponseRepositoryImpl) GetWorkflowPhases(ctx context.Context) ([]model.WorkflowPhase, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
				},
			},
		},
		"aggs": map[string]interface{}{
			"phases": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "incident.phase.keyword",
					"size":  10,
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
		r.client.Search.WithIndex("incident-response-*"),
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
			Phases struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
				} `json:"buckets"`
			} `json:"phases"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	// Define NIST phases
	phases := []model.WorkflowPhase{
		{
			Number:      1,
			Title:       "Preparation",
			Description: "Training, tools, and readiness",
			Status:      "✅ Complete",
			ActiveCases: 0,
			IsActive:    true,
		},
		{
			Number:      2,
			Title:       "Detection & Analysis",
			Description: "Identify and validate incidents",
			Status:      "🔄 In Progress",
			ActiveCases: 0,
			IsActive:    false,
		},
		{
			Number:      3,
			Title:       "Containment",
			Description: "Isolate and limit damage",
			Status:      "🔄 In Progress",
			ActiveCases: 0,
			IsActive:    false,
		},
		{
			Number:      4,
			Title:       "Eradication",
			Description: "Remove threat from environment",
			Status:      "⏸️ Pending",
			ActiveCases: 0,
			IsActive:    false,
		},
		{
			Number:      5,
			Title:       "Recovery",
			Description: "Restore systems and services",
			Status:      "⏸️ Pending",
			ActiveCases: 0,
			IsActive:    false,
		},
		{
			Number:      6,
			Title:       "Lessons Learned",
			Description: "Document and improve",
			Status:      "⏸️ Pending",
			ActiveCases: 0,
			IsActive:    false,
		},
	}

	// Update counts from OpenSearch data
	for _, bucket := range result.Aggregations.Phases.Buckets {
		switch bucket.Key {
		case "detection", "analysis":
			phases[1].ActiveCases += bucket.DocCount
			phases[1].IsActive = true
			phases[1].Status = fmt.Sprintf("🔄 In Progress (%d cases)", phases[1].ActiveCases)
		case "containment":
			phases[2].ActiveCases += bucket.DocCount
			phases[2].IsActive = true
			phases[2].Status = fmt.Sprintf("🔄 In Progress (%d cases)", phases[2].ActiveCases)
		case "eradication":
			phases[3].ActiveCases += bucket.DocCount
			phases[3].IsActive = true
			phases[3].Status = fmt.Sprintf("🔄 In Progress (%d cases)", phases[3].ActiveCases)
		case "recovery":
			phases[4].ActiveCases += bucket.DocCount
			phases[4].IsActive = true
			phases[4].Status = fmt.Sprintf("🔄 In Progress (%d cases)", phases[4].ActiveCases)
		}
	}

	return phases, nil
}

// GetActivePlaybooks retrieves currently active response playbooks
func (r *IncidentResponseRepositoryImpl) GetActivePlaybooks(ctx context.Context) ([]model.ActivePlaybook, error) {
	query := map[string]interface{}{
		"size": 20,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-24h",
							},
						},
					},
					map[string]interface{}{
						"term": map[string]interface{}{
							"playbook.status.keyword": "active",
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
		"_source": []string{
			"playbook.name",
			"incident.id",
			"incident.phase",
			"playbook.progress",
			"playbook.steps_complete",
			"playbook.total_steps",
			"assigned_to",
			"@timestamp",
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("incident-response-*"),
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

	var playbooks []model.ActivePlaybook
	for _, hit := range result.Hits.Hits {
		src := hit.Source
		
		playbookName := getStringField(src, "playbook", "name")
		incidentID := getStringField(src, "incident", "id")
		phase := getStringField(src, "incident", "phase")
		assignedTo := getString(src, "assigned_to")
		
		progress := getFloat64Field(src, "playbook", "progress")
		stepsComplete := getInt64Field(src, "playbook", "steps_complete")
		totalSteps := getInt64Field(src, "playbook", "total_steps")
		
		timestamp := getString(src, "@timestamp")
		startedAt, _ := time.Parse(time.RFC3339, timestamp)
		timeElapsed := formatDuration(time.Since(startedAt))

		playbook := model.ActivePlaybook{
			PlaybookName:  playbookName,
			IncidentID:    incidentID,
			Phase:         phase,
			Progress:      progress,
			StepsComplete: stepsComplete,
			TotalSteps:    totalSteps,
			AssignedTo:    assignedTo,
			TimeElapsed:   timeElapsed,
			StartedAt:     startedAt,
		}

		playbooks = append(playbooks, playbook)
	}

	return playbooks, nil
}

// GetQuickActions returns predefined quick response actions
func (r *IncidentResponseRepositoryImpl) GetQuickActions(ctx context.Context) ([]model.QuickAction, error) {
	// Quick actions are usually predefined
	actions := []model.QuickAction{
		{
			Icon:        "🔒",
			Title:       "Isolate Host",
			Description: "Quarantine affected system",
			ActionType:  "isolation",
		},
		{
			Icon:        "🚫",
			Title:       "Block IP",
			Description: "Add to firewall blocklist",
			ActionType:  "blocking",
		},
		{
			Icon:        "🔐",
			Title:       "Reset Credentials",
			Description: "Force password reset",
			ActionType:  "credential-reset",
		},
		{
			Icon:        "📸",
			Title:       "Take Snapshot",
			Description: "Preserve system state",
			ActionType:  "snapshot",
		},
		{
			Icon:        "🔍",
			Title:       "Collect Evidence",
			Description: "Gather forensic artifacts",
			ActionType:  "evidence",
		},
		{
			Icon:        "📢",
			Title:       "Notify Team",
			Description: "Alert response team",
			ActionType:  "notification",
		},
	}

	return actions, nil
}

// GetPlaybookLibrary retrieves playbook library with usage statistics
func (r *IncidentResponseRepositoryImpl) GetPlaybookLibrary(ctx context.Context) ([]model.PlaybookLibrary, error) {
	query := map[string]interface{}{
		"size": 0,
		"aggs": map[string]interface{}{
			"playbooks": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "playbook.name.keyword",
					"size":  20,
				},
				"aggs": map[string]interface{}{
					"category": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "playbook.category.keyword",
							"size":  1,
						},
					},
					"last_used": map[string]interface{}{
						"max": map[string]interface{}{
							"field": "@timestamp",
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
		r.client.Search.WithIndex("incident-response-*"),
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
			Playbooks struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
					Category struct {
						Buckets []struct {
							Key string `json:"key"`
						} `json:"buckets"`
					} `json:"category"`
					LastUsed struct {
						ValueAsString string `json:"value_as_string"`
					} `json:"last_used"`
				} `json:"buckets"`
			} `json:"playbooks"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	var library []model.PlaybookLibrary
	for _, bucket := range result.Aggregations.Playbooks.Buckets {
		category := "General"
		if len(bucket.Category.Buckets) > 0 {
			category = bucket.Category.Buckets[0].Key
		}

		lastUsed, _ := time.Parse(time.RFC3339, bucket.LastUsed.ValueAsString)

		playbook := model.PlaybookLibrary{
			Name:       bucket.Key,
			Category:   category,
			UsageCount: bucket.DocCount,
			LastUsed:   lastUsed,
		}

		library = append(library, playbook)
	}

	return library, nil
}

// GetCommunicationLog retrieves recent communication log entries
func (r *IncidentResponseRepositoryImpl) GetCommunicationLog(ctx context.Context, limit int) ([]model.CommunicationLog, error) {
	if limit <= 0 {
		limit = 20
	}

	query := map[string]interface{}{
		"size": limit,
		"query": map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": "now-24h",
				},
			},
		},
		"sort": []interface{}{
			map[string]interface{}{
				"@timestamp": "desc",
			},
		},
		"_source": []string{
			"@timestamp",
			"user",
			"message",
			"entry_type",
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex("incident-communication-*"),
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

	var logs []model.CommunicationLog
	for _, hit := range result.Hits.Hits {
		src := hit.Source

		timestamp := getString(src, "@timestamp")
		logTime, _ := time.Parse(time.RFC3339, timestamp)

		log := model.CommunicationLog{
			Time:      logTime,
			User:      getString(src, "user"),
			Message:   getString(src, "message"),
			EntryType: getString(src, "entry_type"),
		}

		logs = append(logs, log)
	}

	return logs, nil
}

// GetEscalationMatrix returns the escalation matrix
func (r *IncidentResponseRepositoryImpl) GetEscalationMatrix(ctx context.Context) ([]model.EscalationLevel, error) {
	// Escalation matrix is usually predefined
	matrix := []model.EscalationLevel{
		{
			Level:     "Tier 1",
			Severity:  "Low/Medium",
			Notify:    "SOC Analysts",
			Timeframe: "Immediate",
		},
		{
			Level:     "Tier 2",
			Severity:  "High",
			Notify:    "Senior Analysts + SOC Lead",
			Timeframe: "15 minutes",
		},
		{
			Level:     "Tier 3",
			Severity:  "Critical",
			Notify:    "CISO + Security Team",
			Timeframe: "30 minutes",
		},
		{
			Level:     "Executive",
			Severity:  "Critical (Business Impact)",
			Notify:    "C-Level + Legal",
			Timeframe: "1 hour",
		},
	}

	return matrix, nil
}

// Helper functions
func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getStringField(m map[string]interface{}, keys ...string) string {
	current := m
	for i, key := range keys {
		if i == len(keys)-1 {
			return getString(current, key)
		}
		if next, ok := current[key].(map[string]interface{}); ok {
			current = next
		} else {
			return ""
		}
	}
	return ""
}

func getFloat64Field(m map[string]interface{}, keys ...string) float64 {
	current := m
	for i, key := range keys {
		if i == len(keys)-1 {
			if val, ok := current[key]; ok {
				if f, ok := val.(float64); ok {
					return f
				}
			}
			return 0
		}
		if next, ok := current[key].(map[string]interface{}); ok {
			current = next
		} else {
			return 0
		}
	}
	return 0
}

func getInt64Field(m map[string]interface{}, keys ...string) int64 {
	return int64(getFloat64Field(m, keys...))
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}
