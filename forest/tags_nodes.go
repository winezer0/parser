package forest

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

type tagsDefinitionInput struct {
	kind                basetypes.NodeKind
	name                string
	startLine, startCol int
	endLine, endCol     int
	typeName            string
	meta                map[string]any
	argCount            *int
}

// emitTagsDefinition dispatches tags definitions by semantic category.
func emitTagsDefinition(em *tsemitter.NodeEmitter, input tagsDefinitionInput) {
	switch input.kind {
	case basetypes.KindType, basetypes.KindInterface, basetypes.KindPackage:
		emitTagsContainer(em, input)
	case basetypes.KindFunction, basetypes.KindMethod:
		emitTagsCallable(em, input)
	case basetypes.KindField:
		emitTagsField(em, input)
	case basetypes.KindConstant, basetypes.KindVariable:
		emitTagsValue(em, input)
	}
}

// emitTagsContainer creates a container definition node.
func emitTagsContainer(em *tsemitter.NodeEmitter, input tagsDefinitionInput) {
	emitTagsNode(em, tsemitter.NodeSpec{
		Kind: input.kind, Name: input.name,
		StartLine: input.startLine, StartCol: input.startCol,
		EndLine: input.endLine, EndCol: input.endCol,
		Meta: input.meta,
	})
}

// emitTagsCallable creates a function or method definition node.
func emitTagsCallable(em *tsemitter.NodeEmitter, input tagsDefinitionInput) {
	emitTagsNode(em, tsemitter.NodeSpec{
		Kind: input.kind, Name: input.name,
		StartLine: input.startLine, StartCol: input.startCol,
		EndLine: input.endLine, EndCol: input.endCol,
		TypeName: input.typeName, Meta: input.meta, ArgCount: input.argCount,
	})
}

// emitTagsField creates a field definition node.
func emitTagsField(em *tsemitter.NodeEmitter, input tagsDefinitionInput) {
	emitTagsNode(em, tsemitter.NodeSpec{
		Kind: basetypes.KindField, Name: input.name,
		StartLine: input.startLine, StartCol: input.startCol,
		EndLine: input.endLine, EndCol: input.endCol,
		TypeName: input.typeName, Meta: input.meta,
	})
}

// emitTagsValue creates a constant or variable definition node.
func emitTagsValue(em *tsemitter.NodeEmitter, input tagsDefinitionInput) {
	emitTagsNode(em, tsemitter.NodeSpec{
		Kind: input.kind, Name: input.name,
		StartLine: input.startLine, StartCol: input.startCol,
		EndLine: input.endLine, EndCol: input.endCol,
		Meta: input.meta,
	})
}

// emitTagsNode writes one complete tags node and its file definition edge.
func emitTagsNode(em *tsemitter.NodeEmitter, spec tsemitter.NodeSpec) {
	node := em.Node(spec)
	if !em.TryAddID(node.ID) {
		return
	}
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
		Kind: basetypes.EdgeDefines, Line: node.StartLine,
	}))
}
