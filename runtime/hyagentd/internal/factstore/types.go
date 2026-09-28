package factstore

import (
	"encoding/json"
	"time"
)

// Fact is a canonical or derived semantic fact with stable identity and provenance.
type Fact struct {
	ID               string          `json:"id"`
	Type             string          `json:"type"`
	Subject          string          `json:"subject"`
	Scope            string          `json:"scope,omitempty"`
	Principal        string          `json:"principal,omitempty"`
	OccurredAt       time.Time       `json:"occurred_at,omitempty"`
	RecordedAt       time.Time       `json:"recorded_at"`
	LifecycleState   string          `json:"lifecycle_state,omitempty"`
	AuthorityContext string          `json:"authority_context,omitempty"`
	Visibility       string          `json:"visibility,omitempty"`
	Payload          json.RawMessage `json:"payload"`
	PayloadDigest    string          `json:"payload_digest"`
	Provenance       json.RawMessage `json:"provenance"`
}

// FactRelation preserves semantic relations between stable facts.
type FactRelation struct {
	ID         string          `json:"id"`
	FromFactID string          `json:"from_fact_id"`
	Type       string          `json:"type"`
	ToFactID   string          `json:"to_fact_id"`
	Provenance json.RawMessage `json:"provenance"`
	RecordedAt time.Time       `json:"recorded_at"`
}

// RelationFact describes a relationship without assigning responsibility.
type RelationFact struct {
	ID          string          `json:"id"`
	ComponentID string          `json:"component_id"`
	Type        string          `json:"type"`
	TargetID    string          `json:"target_id,omitempty"`
	Value       json.RawMessage `json:"value"`
	Provenance  json.RawMessage `json:"provenance"`
	RecordedAt  time.Time       `json:"recorded_at"`
}

type ResponsibilityState string

const (
	ResponsibilityKnown      ResponsibilityState = "KNOWN"
	ResponsibilityUnknown    ResponsibilityState = "UNKNOWN"
	ResponsibilityConflict   ResponsibilityState = "CONFLICT"
)

type ResponsibilityDimension string

const (
	ResponsibilityOwnership         ResponsibilityDimension = "ownership"
	ResponsibilityInstallationOwner ResponsibilityDimension = "installation_owner"
	ResponsibilityLifecycleOwner    ResponsibilityDimension = "lifecycle_owner"
	ResponsibilityResourceOwner     ResponsibilityDimension = "resource_owner"
	ResponsibilityFailureDomain     ResponsibilityDimension = "failure_domain"
	ResponsibilityPackaging         ResponsibilityDimension = "packaging"
	ResponsibilityRequirementLevel  ResponsibilityDimension = "requirement_level"
	ResponsibilityAuthorityBoundary ResponsibilityDimension = "authority_boundary"
	ResponsibilityDataBoundary      ResponsibilityDimension = "data_boundary"
)

// ResponsibilityFact is intentionally independent from RelationFact. A caller
// may only replace a known current responsibility through an explicit,
// provenance-bearing supersession.
type ResponsibilityFact struct {
	ComponentID       string                  `json:"component_id"`
	Dimension         ResponsibilityDimension `json:"dimension"`
	Version           int64                   `json:"version"`
	State             ResponsibilityState     `json:"state"`
	Value             string                  `json:"value,omitempty"`
	Provenance        json.RawMessage         `json:"provenance"`
	DerivationRuleID  string                  `json:"derivation_rule_id,omitempty"`
	SupersedesVersion *int64                  `json:"supersedes_version,omitempty"`
	RecordedAt        time.Time               `json:"recorded_at"`
}

type SearchHit struct {
	FactID  string `json:"fact_id"`
	Type    string `json:"type"`
	Subject string `json:"subject"`
}
