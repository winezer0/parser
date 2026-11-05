package returns

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ClassifyReturnUsage walks upward from a call node and returns the return-value usage label.
func ClassifyReturnUsage(call *sitter.Node, src []byte, spec *returnUsageSpec) string {
	if call == nil || spec == nil {
		return ""
	}
	child := call
	parent := call.Parent()
	for hops := 0; parent != nil && hops < returnUsageMaxHops; hops++ {
		kind := parent.Type()
		if keyword, ok := spec.returnKeywords[kind]; ok {
			if parent.ChildCount() > 0 && parent.Child(0).Type() == keyword {
				return basetypes.ReturnUsageReturned
			}
			return ""
		}
		switch {
		case spec.goroutine[kind]:
			return basetypes.ReturnUsageGoroutine
		case spec.deferred[kind]:
			return basetypes.ReturnUsageDeferred
		case spec.returns[kind]:
			return basetypes.ReturnUsageReturned
		case spec.closures[kind]:
			return basetypes.ReturnUsageReturned
		default:
		}
		if field, ok := spec.assign[kind]; ok {
			return classifyAssign(parent, child, field, src, spec)
		}
		if spec.argument[kind] {
			owner := parent.Parent()
			if len(spec.argOwners) == 0 || (owner != nil && spec.argOwners[owner.Type()]) {
				return basetypes.ReturnUsageArgument
			}
			child, parent = parent, owner
			continue
		}
		if fields, ok := spec.condition[kind]; ok {
			if matchesConditionField(parent, child, fields, spec) {
				return basetypes.ReturnUsageCondition
			}
			child, parent = parent, parent.Parent()
			continue
		}
		if field, ok := spec.chain[kind]; ok {
			if c := parent.ChildByFieldName(field); c != nil && sameSpan(c, child) {
				return basetypes.ReturnUsageArgument
			}
			child, parent = parent, parent.Parent()
			continue
		}
		if spec.discard[kind] {
			return basetypes.ReturnUsageDiscarded
		}
		if spec.body[kind] {
			if isLastNamedChild(parent, child) {
				child, parent = parent, parent.Parent()
				continue
			}
			return basetypes.ReturnUsageDiscarded
		}
		if spec.transparent[kind] {
			child, parent = parent, parent.Parent()
			continue
		}
		return ""
	}
	return ""
}

// MergeReturnUsageMeta classifies a call's return-value usage and merges it into edge metadata.
func MergeReturnUsageMeta(meta map[string]any, call *sitter.Node, src []byte, spec *returnUsageSpec) map[string]any {
	usage := ClassifyReturnUsage(call, src, spec)
	if usage == "" {
		return meta
	}
	if meta == nil {
		meta = make(map[string]any)
	}
	meta[basetypes.MetaReturnUsage] = usage
	return meta
}

func classifyAssign(parent, child *sitter.Node, sinkField string, src []byte, spec *returnUsageSpec) string {
	if sinkField == "" {
		return basetypes.ReturnUsageAssigned
	}
	total, blank := 0, 0
	for i := 0; i < int(parent.ChildCount()); i++ {
		if parent.FieldNameForChild(i) != sinkField {
			continue
		}
		c := parent.Child(i)
		if c == nil {
			continue
		}
		if sameSpan(c, child) || containsSpan(c, child) {
			return ""
		}
		t, b := countSinkLeaves(c, src, spec)
		total += t
		blank += b
	}
	switch {
	case total == 0:
		return basetypes.ReturnUsageDiscarded
	case blank == 0:
		return basetypes.ReturnUsageAssigned
	case blank == total:
		return basetypes.ReturnUsageDiscarded
	default:
		return basetypes.ReturnUsagePartiallyIgnored
	}
}

func countSinkLeaves(n *sitter.Node, src []byte, spec *returnUsageSpec) (total, blank int) {
	isBlank := func(c *sitter.Node) bool {
		return strings.TrimSpace(c.Content(src)) == "_"
	}
	if spec.sinkLists[n.Type()] {
		for i := 0; i < int(n.ChildCount()); i++ {
			c := n.Child(i)
			if c == nil {
				continue
			}
			if !c.IsNamed() && !isBlank(c) {
				continue
			}
			total++
			if isBlank(c) {
				blank++
			}
		}
		return total, blank
	}
	if isBlank(n) {
		return 1, 1
	}
	return 1, 0
}

func matchesConditionField(parent, child *sitter.Node, fields []string, spec *returnUsageSpec) bool {
	if len(fields) == 0 {
		ck := child.Type()
		return !spec.blocks[ck] && !spec.conditionExcludeKinds[ck]
	}
	for _, f := range fields {
		if c := parent.ChildByFieldName(f); c != nil && sameSpan(c, child) {
			return true
		}
	}
	return false
}

func sameSpan(a, b *sitter.Node) bool {
	return a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte()
}

func containsSpan(outer, inner *sitter.Node) bool {
	return outer.StartByte() <= inner.StartByte() && inner.EndByte() <= outer.EndByte() &&
		(outer.StartByte() != inner.StartByte() || outer.EndByte() != inner.EndByte())
}

func isLastNamedChild(parent, child *sitter.Node) bool {
	n := int(parent.NamedChildCount())
	if n == 0 {
		return false
	}
	last := parent.NamedChild(n - 1)
	return last != nil && sameSpan(last, child)
}

func kindSet(kinds ...string) map[string]bool {
	m := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		m[k] = true
	}
	return m
}
