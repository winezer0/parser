package basetypes

import (
	"encoding/json"
	"slices"
	"strings"
)

// MetaRouteParticipants identifies ordered syntactic route registration arguments.
const MetaRouteParticipants = "route_participants"

// MetaRouteParticipantState describes the completeness of registration evidence.
const MetaRouteParticipantState = "route_participant_state"

// MetaRouteParticipantAlternatives retains incompatible registration observations separately.
const MetaRouteParticipantAlternatives = "route_participant_alternatives"

// RouteParticipantDiagnosticConflict warns consumers about incompatible source observations.
const RouteParticipantDiagnosticConflict = "route_participant_conflict"

// Route participant kinds describe syntax without asserting runtime execution.
const (
	RouteParticipantArgument          = "argument"
	RouteParticipantCandidate         = "candidate"
	RouteParticipantUnknown           = "unknown"
	RouteParticipantRoleHandler       = "handler"
	RouteParticipantRoleMiddleware    = "middleware"
	RouteParticipantRoleUnknown       = "unknown"
	RouteParticipantStatePartial      = "partial"
	RouteParticipantStateUnknown      = "unknown"
	RouteParticipantStateConflict     = "conflict"
	RouteReferenceResolved            = "resolved"
	RouteReferenceUnresolved          = "unresolved"
	RouteApplicabilityCandidate       = "candidate"
	RouteApplicabilityUnknown         = "unknown"
	RouteApplicabilityExcluded        = "excluded"
	RouteApplicabilityPathMismatch    = "literal_path_mismatch"
	RouteApplicabilityRegisteredLater = "registered_after_route"
	RouteApplicabilityScopeUnknown    = "scope_or_timing_unknown"
)

// RouteParticipant records one argument in source order, including unresolved expressions.
type RouteParticipant struct {
	SourceFile          string `json:"source_file,omitempty"`
	ScopePath           string `json:"scope_path,omitempty"`
	ScopeRouter         string `json:"scope_router,omitempty"`
	Phase               string `json:"phase,omitempty"`
	RegistrationLine    int    `json:"registration_line,omitempty"`
	Applicability       string `json:"applicability,omitempty"`
	ApplicabilityReason string `json:"applicability_reason,omitempty"`
	Registration        string `json:"registration,omitempty"`
	BindingState        string `json:"binding_state,omitempty"`
	TargetID            string `json:"target_id,omitempty"`
	Expression          string `json:"expression"`
	Property            string `json:"property,omitempty"`
	Kind                string `json:"kind"`
	Role                string `json:"role"`
	Origin              string `json:"origin"`
	Position            int    `json:"position"`
	Line                int    `json:"line"`
	Column              int    `json:"column"`
}

// DecodeRouteParticipants validates typed and persisted registration metadata identically.
func DecodeRouteParticipants(value any) ([]RouteParticipant, bool) {
	participants, typed := value.([]RouteParticipant)
	if !typed {
		data, err := json.Marshal(value)
		if err != nil {
			return nil, false
		}
		if err := json.Unmarshal(data, &participants); err != nil {
			return nil, false
		}
	}
	if len(participants) == 0 {
		return nil, false
	}
	for _, participant := range participants {
		if strings.TrimSpace(participant.Expression) == "" || participant.Position < 0 || participant.Line < 0 || participant.Column < 0 {
			return nil, false
		}
	}
	return slices.Clone(participants), true
}

// DecodeRouteParticipantAlternatives validates separately observed registration sequences.
func DecodeRouteParticipantAlternatives(value any) [][]RouteParticipant {
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var values []json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		return nil
	}
	var result [][]RouteParticipant
	for _, item := range values {
		var sequence []RouteParticipant
		if err := json.Unmarshal(item, &sequence); err != nil {
			continue
		}
		if sequence, valid := DecodeRouteParticipants(sequence); valid {
			result = append(result, sequence)
		}
	}
	return result
}
