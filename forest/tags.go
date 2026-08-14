package forest

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Main entry point: extractByTags performs parsing based on SCM rules.
// Overall flow (two-phase parsing):
// Phase 1: Iterate over syntax match results.
//   - Recognize @definition.*: call emitDefinition to generate code definition nodes,
//     deduplicated globally via a seen map.
//   - Recognize @reference.call / @reference.function: store the call name + line number
//     without immediately emitting an edge.
// Phase 2: Batch-process call relationships.
//   - Call buildFuncRanges (from the previous section) to collect all function line ranges.
//   - Call findEnclosingFunc to match line-by-line and determine which function/file
//     each call belongs to.
//   - Automatically filter out recursive self-cycles to avoid circular edges.
//   - Uniformly generate EdgeCalls edges, with targets marked as UNRS::xxx
//     (no cross-file resolution; only local reference recording).
// Compatibility design:
//   Recognizes both reference.call and reference.function to accommodate naming differences
//   across language grammars, providing stronger compatibility.

// extractByTags performs parsing based on the grammar's built-in tags.scm rules.
// Purpose: converts nvim-treesitter standard capture syntax into Gortex internal
// graph nodes and their associated edges.
//
// Follows industry-standard capture rules (referencing tree-sitter-tags / nvim-treesitter specs):
//
//	@definition.xxx    code definitions (functions, methods, classes, interfaces, structs,
//	                   enums, modules, constants, variables, fields, macros, types, parameters)
//	@reference.call    function call references
//	@reference.implementation  implementation references
//	@reference.type    type references
//	@name              the name node bound inside a definition/reference (extracts identifier names)
//
// Parsing is divided into two phases:
//  1. First pass: prioritize parsing all code definitions, generating corresponding nodes
//     and deduplicating them.
//  2. Second pass: process call references by matching line numbers to determine which
//     function each call belongs to; calls at module top-level are attributed to the file root node.
//
// The design of emitting all definitions first, then matching calls, requires only a single
// traversal to collect function line ranges — no need to re-parse the syntax tree, improving efficiency.
func (e *Extractor) extractByTags(
	root *sitter.Node, src []byte, em *tsemitter.NodeEmitter,
) {
	type pendingCall struct {
		name string
		line int
	}
	var calls []pendingCall

	prequery.EachMatch(e.tagsQ, root, src, func(qr prequery.QueryResult) {
		var (
			defKind   basetypes.NodeKind
			defNode   *prequery.CapturedNode
			isRefCall bool
			refLine   int
		)
		nameCap := qr.Captures["name"]

		for capName, captured := range qr.Captures {
			switch {
			case strings.HasPrefix(capName, "definition."):
				if defNode == nil {
					defKind = mapDefinitionKind(capName)
					defNode = captured
				}
			case capName == "reference.call", capName == "reference.function":
				// Two captures cover the same intent across grammars:
				// nvim-treesitter convention is `@reference.call`,
				// but Elm and a few others use `@reference.function`
				// for call-site name references. Treat both as
				// calls; the actual identifier comes from @name.
				isRefCall = true
				refLine = captured.StartLine + 1
			}
		}

		if defNode != nil && defKind != "" && nameCap != nil {
			emitDefinition(em, defKind, nameCap, defNode)
			return
		}
		if isRefCall && nameCap != nil {
			calls = append(calls, pendingCall{name: strings.TrimSpace(nameCap.Text), line: refLine})
		}
	})

	// member_of attribution: match methods to their owning container by line range
	buildMemberOfFromRanges(em)

	if len(calls) == 0 {
		return
	}
	ranges := buildFuncRanges(em.Result)
	for _, c := range calls {
		callerID := findEnclosingFunc(ranges, c.line)
		if callerID == "" {
			callerID = em.FileID
		}
		// Skip self-edges (e.g. recursive function calling itself).
		if parseNodeName(callerID) == c.name {
			continue
		}
		// Heuristic filter: skip symbol references inside type signatures.
		// Characteristic: the call has no enclosing function (attributed to the file node)
		// AND a same-named function definition exists in the same file with a nearby line number.
		if callerID == em.FileID && isNearDefinition(c.name, c.line, em.Result) {
			continue
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.name, IsResolved: false}, Kind: basetypes.EdgeCalls, Line: c.line}))
	}
}

// buildMemberOfFromRanges establishes EdgeMemberOf membership for member nodes along the
// tags path based on line ranges. Iterates over all emitted definition nodes; for method/field
// members, finds the nearest container (type/interface/package) and creates a membership edge.
// Same principle as findEnclosingFunc: determines nesting relationships via line-range matching.
func buildMemberOfFromRanges(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	// Collect line ranges of container nodes (type/interface/package)
	type containerRange struct {
		id        string
		startLine int
		endLine   int
	}
	var containers []containerRange
	for _, n := range em.Result.Nodes {
		if n == nil {
			continue
		}
		switch n.Kind {
		case basetypes.KindType, basetypes.KindInterface, basetypes.KindPackage:
			if n.EndLine >= n.StartLine {
				containers = append(containers, containerRange{
					id: n.ID, startLine: n.StartLine, endLine: n.EndLine,
				})
			}
		}
	}
	if len(containers) == 0 {
		return
	}

	// Find the nearest container for each method/field
	for _, n := range em.Result.Nodes {
		if n == nil {
			continue
		}
		if n.Kind != basetypes.KindMethod && n.Kind != basetypes.KindField {
			continue
		}
		// Select the innermost container whose line range contains this member
		var best *string
		bestSpan := 0
		for _, c := range containers {
			if n.StartLine >= c.startLine && n.EndLine <= c.endLine {
				span := c.endLine - c.startLine
				if best == nil || span < bestSpan {
					best = &c.id
					bestSpan = span
				}
			}
		}
		// If the member is at file level (no container), skip it
		if best == nil {
			continue
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: n.ID, To: basetypes.ToNode{ID: *best, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: n.StartLine}))
	}
}

// parseNodeName extracts the symbol name from a unified-format node ID.
// Unified format example: NODE::[function]::[add]::[foo.rs]::[10]::[0]
func parseNodeName(id string) string {
	tn := basetypes.ParseToNode(id)
	return tn.Name
}

// isNearDefinition checks whether a call site is near a symbol definition (line diff ≤ 1).
// Used in the tags path to filter out symbol references in type signatures
// (characteristic: the reference line is immediately adjacent to the definition line).
func isNearDefinition(name string, callLine int, result *basetypes.ExtractionResult) bool {
	for _, n := range result.Nodes {
		if n.Name == name {
			diff := n.StartLine - callLine
			if diff < 0 {
				diff = -diff
			}
			if diff <= 1 {
				return true
			}
		}
	}
	return false
}

// mapDefinitionKind maps nvim-treesitter standard definition identifiers to Gortex's
// internal unified graph node types. Unknown types default to the generic function type
// (the most universal symbol kind).
func mapDefinitionKind(capName string) basetypes.NodeKind {
	switch strings.TrimPrefix(capName, "definition.") {
	case "function", "macro":
		return basetypes.KindFunction
	case "method":
		return basetypes.KindMethod
	case "class", "struct", "union", "enum", "type":
		return basetypes.KindType
	case "interface", "trait":
		return basetypes.KindInterface
	case "constant":
		return basetypes.KindConstant
	case "variable":
		return basetypes.KindVariable
	case "field":
		return basetypes.KindField
	case "module", "namespace":
		return basetypes.KindPackage
	case "parameter":
		// Only perform coarse-grained signature parsing; skip function parameters
		// (to avoid an explosion in node count)
		return ""
	default:
		return basetypes.KindFunction
	}
}

// emitDefinition is a general-purpose definition-node generation function.
// Shared by both tags.scm parsing and plain traversal parsing.
// Capabilities: filters empty names, deduplicates nodes, and emits a symbol node plus
// a file→symbol defines edge.
func emitDefinition(
	em *tsemitter.NodeEmitter,
	kind basetypes.NodeKind,
	nameCap *prequery.CapturedNode,
	bodyCap *prequery.CapturedNode,
) {
	name := strings.TrimSpace(nameCap.Text)
	if name == "" || kind == "" {
		return
	}

	startLine := bodyCap.StartLine + 1
	endLine := bodyCap.EndLine + 1
	startCol := bodyCap.StartCol
	endCol := bodyCap.EndCol
	if startLine == 0 {
		startLine = nameCap.StartLine + 1
	}
	if endLine == 0 {
		endLine = nameCap.EndLine + 1
	}
	owner := forestOwnerForRange(em.Result, kind, startLine, endLine)
	typeName := owner.name
	argCount := forestCallableArgCount(bodyCap.Node)
	meta := withForestReceiver(nil, typeName)
	if typeName == "" {
		meta = nil
	}

	emitTagsDefinition(em, tagsDefinitionInput{
		kind: kind, name: name, startLine: startLine, startCol: startCol,
		endLine: endLine, endCol: endCol, typeName: typeName,
		meta: meta, argCount: argCount,
	})
}

// forestOwnerForRange finds the nearest emitted container for a member definition.
func forestOwnerForRange(result *basetypes.ExtractionResult, kind basetypes.NodeKind, startLine, endLine int) forestContainer {
	if result == nil || !isMemberKindWalker(kind) {
		return forestContainer{}
	}
	var owner forestContainer
	bestSpan := 0
	for _, node := range result.Nodes {
		if node == nil || !isContainerKindWalker(node.Kind) {
			continue
		}
		if startLine < node.StartLine || endLine > node.EndLine {
			continue
		}
		span := node.EndLine - node.StartLine
		if owner.id == "" || span < bestSpan {
			owner = forestContainer{id: node.ID, name: node.Name}
			bestSpan = span
		}
	}
	return owner
}
