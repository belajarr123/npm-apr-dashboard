package model

import "time"

// ResponseStats represents overall incident response statistics
type ResponseStats struct {
	ActivePlaybooks      int64   `json:"activePlaybooks"`
	RunningPlaybooks     int64   `json:"runningPlaybooks"`
	SuccessRate          float64 `json:"successRate"`
	SuccessRateChange    float64 `json:"successRateChange"`
	AvgContainmentTime   string  `json:"avgContainmentTime"`
	ContainmentImprovement string  `json:"containmentImprovement"`
	EscalatedCases       int64   `json:"escalatedCases"`
}

// WorkflowPhase represents a phase in the NIST incident response lifecycle
type WorkflowPhase struct {
	Number      int    `json:"number"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	ActiveCases int64  `json:"activeCases"`
	IsActive    bool   `json:"isActive"`
}

// ActivePlaybook represents an active response playbook
type ActivePlaybook struct {
	PlaybookName  string    `json:"playbookName"`
	IncidentID    string    `json:"incidentId"`
	Phase         string    `json:"phase"`
	Progress      float64   `json:"progress"`
	StepsComplete int64     `json:"stepsComplete"`
	TotalSteps    int64     `json:"totalSteps"`
	AssignedTo    string    `json:"assignedTo"`
	TimeElapsed   string    `json:"timeElapsed"`
	StartedAt     time.Time `json:"startedAt"`
}

// QuickAction represents a quick response action
type QuickAction struct {
	Icon        string `json:"icon"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ActionType  string `json:"actionType"`
}

// PlaybookLibrary represents a playbook in the library
type PlaybookLibrary struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	UsageCount int64 `json:"usageCount"`
	LastUsed time.Time `json:"lastUsed"`
}

// CommunicationLog represents a communication log entry
type CommunicationLog struct {
	Time      time.Time `json:"time"`
	User      string    `json:"user"`
	Message   string    `json:"message"`
	EntryType string    `json:"entryType"` // user, system, alert
}

// EscalationLevel represents an escalation matrix level
type EscalationLevel struct {
	Level     string `json:"level"`
	Severity  string `json:"severity"`
	Notify    string `json:"notify"`
	Timeframe string `json:"timeframe"`
}

// IncidentResponseData is the main data structure containing all incident response information
type IncidentResponseData struct {
	Stats            ResponseStats      `json:"stats"`
	WorkflowPhases   []WorkflowPhase    `json:"workflowPhases"`
	ActivePlaybooks  []ActivePlaybook   `json:"activePlaybooks"`
	QuickActions     []QuickAction      `json:"quickActions"`
	PlaybookLibrary  []PlaybookLibrary  `json:"playbookLibrary"`
	CommunicationLog []CommunicationLog `json:"communicationLog"`
	EscalationMatrix []EscalationLevel  `json:"escalationMatrix"`
	LastUpdate       time.Time          `json:"lastUpdate"`
}
