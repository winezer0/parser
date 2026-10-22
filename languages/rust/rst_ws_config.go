package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessConfigKeys emits one read per statically known environment access.
func (h *RustHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, _ := ctx.Get(rustCtxKey).(*rustHandlerContext)
	if hc == nil || hc.functionBodies == nil {
		return
	}
	seen := make(map[string]bool)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "call_expression" {
			if key := rustConfigCallKey(node, src); key != "" {
				h.emitRustConfigRead(node, key, hc.functionBodies, seen, em)
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(em.Root)
}

// rustConfigCallKey returns a complete literal argument to an environment read.
func rustConfigCallKey(node *sitter.Node, src []byte) string {
	call := node.ChildByFieldName("function")
	args := node.ChildByFieldName("arguments")
	if call == nil || args == nil || args.NamedChildCount() != 1 {
		return ""
	}
	if path := call.Content(src); path != "std::env::var" && path != "env::var" {
		return ""
	}
	arg := args.NamedChild(0)
	if arg == nil || arg.Type() != "string_literal" {
		return ""
	}
	value := arg.Content(src)
	if len(value) < 2 || value[0] != '"' || value[len(value)-1] != '"' || strings.Contains(value, "\\") {
		return ""
	}
	return value[1 : len(value)-1]
}

// rustConfigOwner selects the innermost emitted callable containing a call.
func rustConfigOwner(node *sitter.Node, bodies *functions.FunctionBodyIndex, result *basetypes.ExtractionResult) string {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "closure_expression" {
			line := int(parent.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(parent.StartPoint().Column)
			for _, candidate := range result.Nodes {
				if candidate.Kind == basetypes.KindClosure && candidate.StartLine == line && candidate.StartCol == col {
					return candidate.ID
				}
			}
			return ""
		}
		if parent.Type() == "function_item" {
			break
		}
	}
	owner := ""
	var width uint32
	for _, id := range bodies.Order {
		body := bodies.ByID[id].Body
		if body == nil || body.StartByte() > node.StartByte() || body.EndByte() < node.EndByte() {
			continue
		}
		span := body.EndByte() - body.StartByte()
		if owner == "" || span < width {
			owner, width = id, span
		}
	}
	return owner
}

// emitRustConfigRead records an occurrence while sharing one key node.
func (h *RustHandler) emitRustConfigRead(call *sitter.Node, key string, bodies *functions.FunctionBodyIndex, seen map[string]bool, em *tsemitter.NodeEmitter) {
	owner := rustConfigOwner(call, bodies, em.Result)
	if owner == "" {
		return
	}
	line := int(call.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	keyID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: "env", Name: key, IsResolved: true})
	if !seen[keyID] {
		seen[keyID] = true
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			ID: keyID, Kind: basetypes.KindConfigKey, Name: key, FilePath: em.FilePath,
			Language: basetypes.LanguageRust, Ecosys: "env", StartLine: line, EndLine: line,
			Meta: map[string]any{basetypes.MetaSource: "env", basetypes.MetaKey: key, basetypes.MetaContractID: graphrelations.BuildContractID("env", "read", key)},
		}))
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: owner, To: basetypes.ToNode{ID: keyID, IsResolved: true}, Kind: basetypes.EdgeReadsConfig,
		Line: line, SourceCol: col, SourceNode: call, Origin: basetypes.OriginASTInferred,
	}))
}
