package graphrelations

import "github.com/winezer0/parser/basetypes"

// AppendRouteParticipants retains existing handler observations when adding lifecycle evidence.
func AppendRouteParticipants(meta map[string]any, participants []basetypes.RouteParticipant) {
	if len(participants) == 0 {
		return
	}
	normalizeRouteParticipants(meta)
	if meta[basetypes.MetaRouteParticipantState] == basetypes.RouteParticipantStateConflict {
		alternatives := basetypes.DecodeRouteParticipantAlternatives(meta[basetypes.MetaRouteParticipantAlternatives])
		for index := range alternatives {
			alternatives[index] = append(alternatives[index], participants...)
		}
		meta[basetypes.MetaRouteParticipantAlternatives] = alternatives
		return
	}
	current, _ := basetypes.DecodeRouteParticipants(meta[basetypes.MetaRouteParticipants])
	meta[basetypes.MetaRouteParticipants] = append(current, participants...)
	meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
}

// normalizeRouteParticipants retains existing framework candidates without inventing order.
func normalizeRouteParticipants(meta map[string]any) {
	if _, exists := meta[basetypes.MetaRouteParticipantState]; exists {
		return
	}
	if _, exists := meta[basetypes.MetaRouteParticipants]; exists {
		meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
		return
	}
	var participants []basetypes.RouteParticipant
	participants = appendRouteCandidates(participants, meta[basetypes.MetaRouteMiddlewares], basetypes.RouteParticipantRoleMiddleware)
	participants = appendRouteCandidates(participants, meta[basetypes.MetaRouteHandlers], basetypes.RouteParticipantRoleHandler)
	meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStateUnknown
	if len(participants) != 0 {
		meta[basetypes.MetaRouteParticipants] = participants
		meta[basetypes.MetaRouteParticipantState] = basetypes.RouteParticipantStatePartial
	}
}

// appendRouteCandidates preserves metadata candidates; position zero explicitly means unknown.
func appendRouteCandidates(result []basetypes.RouteParticipant, value any, role string) []basetypes.RouteParticipant {
	var names []string
	switch values := value.(type) {
	case []string:
		names = values
	case string:
		names = []string{values}
	case []any:
		for _, item := range values {
			if name, ok := item.(string); ok {
				names = append(names, name)
			}
		}
	}
	for _, name := range names {
		if name != "" {
			result = append(result, basetypes.RouteParticipant{Expression: name, Kind: basetypes.RouteParticipantCandidate, Role: role, Origin: basetypes.OriginASTInferred})
		}
	}
	return result
}
