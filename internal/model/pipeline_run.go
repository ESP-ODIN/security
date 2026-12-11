package model

import (
	"time"

	"github.com/google/uuid"
)

// PipelineRun tracks a security pipeline execution for a version.
type PipelineRun struct {
	ID           uuid.UUID  `json:"id" format:"uuid" swaggertype:"string"`
	AgentID      uuid.UUID  `json:"agent_id" format:"uuid" swaggertype:"string"`
	VersionID    uuid.UUID  `json:"version_id" format:"uuid" swaggertype:"string"`
	AgentName    string     `json:"agent_name"`
	VersionLabel string     `json:"version_label"`
	Status       string     `json:"status"`
	Step         string     `json:"step"`
	Decision     string     `json:"decision"`
	Reason       string     `json:"reason"`
	DecidedBy    *uuid.UUID `json:"decided_by,omitempty" format:"uuid" swaggertype:"string"`
	CreatedAt    time.Time  `json:"created_at"`
}

// AgentSecuritySummary is the aggregated admin view for one agent:
// its latest pipeline run's status, decision, and version info.
type AgentSecuritySummary struct {
	AgentID      uuid.UUID  `json:"agent_id" format:"uuid" swaggertype:"string"`
	AgentName    string     `json:"agent_name"`
	VersionLabel string     `json:"latest_version"`
	Status       string     `json:"status"`
	Decision     string     `json:"decision"`
	DecidedBy    *uuid.UUID `json:"decided_by,omitempty" format:"uuid" swaggertype:"string"`
	CreatedAt    time.Time  `json:"created_at"`
}
