package basetypes

import (
	"fmt"
	"strings"
)

const closurePrefix = "closure@"

func MakeClosureName(line int) string {
	return fmt.Sprintf("%s%d", closurePrefix, line)
}

// EnclosingFromID extracts the enclosing owner identifier from a unified node ID.
// The id argument must be a unified node identifier such as NODE::... or UNRS::...
// and is parsed through ParseUnifiedNodeID.
// The kind argument is the kind of the current node.
//
// Extraction rules by node kind:
//   - Method / Field / EnumMember: use ToNode.TypeName as the owning type name
//   - Closure: use ToNode.TypeName as the enclosing function or type name
//   - Other kinds: not applicable, both return values are empty
//
// ownerID is returned as the unified identifier of the owner object. Because no owner
// line or column is available, it is emitted as an unresolved-style ID.
// ownerName is the display short name of the owner, taken as the last dot-separated segment.
func EnclosingFromID(id string, kind NodeKind) (ownerID, ownerName string) {
	tn := ParseUnifiedNodeID(id)

	// Only Method, Field, EnumMember, and Closure can have enclosing owners.
	switch kind {
	case KindMethod, KindField, KindEnumMember, KindClosure:
	default:
		return "", ""
	}

	if tn.TypeName == "" {
		return "", ""
	}

	// Extract the short display name as the last dot-separated segment.
	ownerName = lastIDSegment(tn.TypeName)

	// Build the unified identifier for the owner node.
	// Because the owner line and column are unknown, it is marked as unresolved.
	ownerTn := ToNode{
		NodeKind: ownerKindFor(kind),
		Name:     tn.TypeName,
		FilePath: tn.FilePath,
	}
	ownerID = ownerTn.ToNodeID()
	return
}

// ownerKindFor infers the owner NodeKind from the child node kind.
func ownerKindFor(kind NodeKind) NodeKind {
	if kind == KindClosure {
		return KindFunction
	}
	return KindType
}

// EnclosingShortName extracts the display short name from a node ID.
// It parses the unified format and returns the last dot-separated segment of the Name field.
func EnclosingShortName(id string) string {
	tn := ParseUnifiedNodeID(id)
	if tn.Name != "" {
		return lastIDSegment(tn.Name)
	}
	return ""
}

// lastIDSegment returns the last dot-separated segment used as the display short name.
func lastIDSegment(s string) string {
	if i := strings.LastIndexByte(s, '.'); i >= 0 {
		return s[i+1:]
	}
	return s
}
