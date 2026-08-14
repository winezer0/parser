package forest

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitWalkerDefinition dispatches walker definitions by their semantic category.
func (e *Extractor) emitWalkerDefinition(
	em *tsemitter.NodeEmitter, kind basetypes.NodeKind, name string,
	n *sitter.Node, meta map[string]any, owner forestContainer,
) string {
	switch kind {
	case basetypes.KindType, basetypes.KindInterface, basetypes.KindPackage:
		return emitWalkerContainer(em, kind, name, n, meta)
	case basetypes.KindFunction, basetypes.KindMethod:
		return emitWalkerCallable(em, kind, name, n, meta, owner)
	case basetypes.KindField:
		return emitWalkerMember(em, name, n, meta, owner)
	case basetypes.KindConstant, basetypes.KindVariable:
		return emitWalkerValue(em, kind, name, n, meta)
	default:
		return ""
	}
}

// emitWalkerContainer creates a type, interface, or package node.
func emitWalkerContainer(em *tsemitter.NodeEmitter, kind basetypes.NodeKind, name string, n *sitter.Node, meta map[string]any) string {
	return emitWalkerNodeSpec(em, walkerNodeSpec(kind, name, n, meta, "", nil))
}

// emitWalkerCallable creates a function or method node with its signature metadata.
func emitWalkerCallable(em *tsemitter.NodeEmitter, kind basetypes.NodeKind, name string, n *sitter.Node, meta map[string]any, owner forestContainer) string {
	typeName := ""
	if kind == basetypes.KindMethod {
		typeName = owner.name
		if typeName != "" {
			meta = withForestReceiver(meta, typeName)
		}
	}
	return emitWalkerNodeSpec(em, walkerNodeSpec(kind, name, n, meta, typeName, forestCallableArgCount(n)))
}

// emitWalkerMember creates a field node and records its owning type.
func emitWalkerMember(em *tsemitter.NodeEmitter, name string, n *sitter.Node, meta map[string]any, owner forestContainer) string {
	if owner.name != "" {
		meta = withForestReceiver(meta, owner.name)
	}
	return emitWalkerNodeSpec(em, walkerNodeSpec(basetypes.KindField, name, n, meta, owner.name, nil))
}

// emitWalkerValue creates a variable or constant node.
func emitWalkerValue(em *tsemitter.NodeEmitter, kind basetypes.NodeKind, name string, n *sitter.Node, meta map[string]any) string {
	return emitWalkerNodeSpec(em, walkerNodeSpec(kind, name, n, meta, "", nil))
}

// walkerNodeSpec converts an AST range into a low-level node specification.
func walkerNodeSpec(kind basetypes.NodeKind, name string, n *sitter.Node, meta map[string]any, typeName string, argCount *int) tsemitter.NodeSpec {
	return tsemitter.NodeSpec{
		Kind: kind, Name: name,
		StartLine: int(n.StartPoint().Row) + 1, StartCol: int(n.StartPoint().Column),
		EndLine: int(n.EndPoint().Row) + 1, EndCol: int(n.EndPoint().Column),
		TypeName: typeName, Meta: meta, ArgCount: argCount,
	}
}

// emitWalkerNodeSpec writes a semantically complete walker node and its defines edge.
func emitWalkerNodeSpec(em *tsemitter.NodeEmitter, spec tsemitter.NodeSpec) string {
	node := em.Node(spec)
	if !em.TryAddID(node.ID) {
		return ""
	}
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
		Kind: basetypes.EdgeDefines, Line: node.StartLine,
	}))
	return node.ID
}
