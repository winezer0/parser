package basetypes

import (
	"sort"
	"strings"
)

// Node returns a node by its canonical ID.
func (i *FileFactIndex) Node(id string) *Node {
	if i == nil {
		return nil
	}
	return i.nodeByID[id]
}

// FunctionsNamed returns all same-name function and method candidates.
func (i *FileFactIndex) FunctionsNamed(name string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.functionsByName[name])
}

// FunctionsAtStartLine returns function candidates beginning at one source line.
func (i *FileFactIndex) FunctionsAtStartLine(line int) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.functionsByStartLine[line])
}

// CallsAtLine returns call edges emitted at one source line.
func (i *FileFactIndex) CallsAtLine(line int) []*Edge {
	if i == nil {
		return nil
	}
	return copyEdges(i.callsByLine[line])
}

// LineAtOffset converts a zero-based source byte offset to a one-based line number.
func (i *FileFactIndex) LineAtOffset(offset int) int {
	if i == nil || offset < 0 {
		return 0
	}
	line := sort.Search(len(i.newlineOffsets), func(index int) bool {
		return i.newlineOffsets[index] > offset
	})
	if line == 0 {
		return 1
	}
	return line
}

// Receiver returns the unique receiver for a function, or an empty string when ambiguous.
func (i *FileFactIndex) Receiver(functionID string) string {
	if i == nil || len(i.receiversByFunction[functionID]) != 1 {
		return ""
	}
	return i.receiversByFunction[functionID][0]
}

// Params returns all parameters with the given owner and source name.
func (i *FileFactIndex) Params(ownerID, name string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.paramsByOwnerAndName[fileAnalysisKey(ownerID, name)])
}

// ParamsForOwner returns all parameters belonging to one owner in source order.
func (i *FileFactIndex) ParamsForOwner(ownerID string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.paramsByOwner[ownerID])
}

// Fields returns all fields matching a receiver and source name.
func (i *FileFactIndex) Fields(receiver, name string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.fieldsByReceiverAndName[fileAnalysisKey(receiver, name)])
}

// TypesNamed returns all type candidates with the given source name.
func (i *FileFactIndex) TypesNamed(name string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.typesByName[name])
}

// EdgesForOwner returns edges of one kind whose target is the owner node.
func (i *FileFactIndex) EdgesForOwner(kind EdgeKind, ownerID string) []*Edge {
	if i == nil {
		return nil
	}
	return copyEdges(i.edgesByKindAndOwner[fileAnalysisKey(string(kind), ownerID)])
}

// buildNewlineOffsets builds source line-start offsets for framework scanners.
func buildNewlineOffsets(source []byte) []int {
	if len(source) == 0 {
		return nil
	}
	offsets := []int{0}
	for offset, value := range source {
		if value == '\n' && offset+1 < len(source) {
			offsets = append(offsets, offset+1)
		}
	}
	return offsets
}

// fileAnalysisKey creates a collision-resistant key for two source names.
func fileAnalysisKey(left, right string) string {
	return left + fileAnalysisIndexSeparator + right
}

// nodeReceiver returns the declared receiver or owner type of a member node.
func nodeReceiver(node *Node) string {
	if node == nil {
		return ""
	}
	if node.Meta == nil {
		return strings.TrimSpace(node.TypeName)
	}
	if receiver, ok := node.Meta[MetaReceiver].(string); ok && strings.TrimSpace(receiver) != "" {
		return strings.TrimSpace(receiver)
	}
	return strings.TrimSpace(node.TypeName)
}

// isFieldNode reports whether a node contributes a field lookup entry.
func isFieldNode(node *Node) bool {
	return node != nil && (node.Kind == KindField || node.Kind == KindConstant)
}

// isTypeNode reports whether a node contributes a type lookup entry.
func isTypeNode(node *Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case KindType, KindInterface:
		return true
	default:
		return false
	}
}

// appendUniqueString appends a receiver only once.
func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
