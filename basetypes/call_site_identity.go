package basetypes

import (
	"strconv"
	"strings"
)

// EnsureCallSiteIdentity adds a language-neutral invocation identity when the
// edge has enough exact source evidence. Existing producer identities win.
func EnsureCallSiteIdentity(edge *Edge) {
	if edge == nil || (edge.Kind != EdgeCalls && edge.Kind != EdgeSpawns && edge.Kind != EdgeArgOf && edge.Kind != EdgeReturnsTo) {
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	callSiteID, _ := edge.Meta[MetaCallSiteID].(string)
	if callSiteID == "" {
		if edge.SourceFile == "" || edge.Line <= 0 {
			return
		}
		parts := []string{
			callSiteMetaString(edge.Meta, MetaWorkspaceID), callSiteMetaString(edge.Meta, MetaRepoPrefix),
			callSiteMetaString(edge.Meta, MetaProjectID), callSiteMetaString(edge.Meta, MetaScopeID),
			NormalizePhysicalPath(edge.SourceFile), strconv.Itoa(edge.Line), strconv.Itoa(edge.SourceCol),
		}
		callSiteID = strings.Join(parts, "\x00")
		edge.Meta[MetaCallSiteID] = callSiteID
	}
	if occurrence, _ := edge.Meta[MetaOccurrenceID].(string); occurrence != "" {
		return
	}
	edge.Meta[MetaOccurrenceOrdinal] = 0
	if span, ok := CallSourceSpanFromMeta(edge.Meta); ok {
		edge.Meta[MetaOccurrenceID] = callSiteID + "\x00span:" + strconv.FormatUint(uint64(span.StartByte), 10) + ":" + strconv.FormatUint(uint64(span.EndByte), 10)
		return
	}
	edge.Meta[MetaOccurrenceID] = callSiteID + "\x00occurrence:0"
}

func callSiteMetaString(meta map[string]any, key string) string {
	value, _ := meta[key].(string)
	return value
}
