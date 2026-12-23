package csharp

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp/syntax"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

// addNestedCallables establishes exact owners before calls, captures and value flow run.
func (h *CSharpHandler) addNestedCallables(src []byte, em *tsemitter.NodeEmitter, bodies csharpFunctionBodyIndex) {
	syntax.Walk(em.Root, func(declaration *tsitter.Node) bool {
		if !isCSharpNestedCallable(declaration) {
			return true
		}
		owner := csharpOwnerIDAtByte(declaration.StartByte(), bodies)
		body := csharpCallableBody(declaration)
		if body == nil {
			return true
		}
		at := csharpSourcePosition(declaration)
		name, kind := fmt.Sprintf("closure@%d", at.Line), basetypes.KindClosure
		meta := map[string]any{basetypes.MetaIsClosure: true, basetypes.MetaReceiver: csharpCallerReceiverType(owner, em.Result)}
		if declaration.Type() == "local_function_statement" {
			name, kind = declaration.ChildByFieldName("name").Content(src), basetypes.KindFunction
			delete(meta, basetypes.MetaIsClosure)
			stampCSharpDeclaration(meta, declaration.ChildByFieldName("name"))
		}
		stampCSharpFunctionShape(declaration, src, meta)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: kind, Name: name, FilePath: em.FilePath, StartLine: at.Line, StartCol: at.Column, EndLine: basetypes.SourceLineFromTreeSitterRow(declaration.EndPoint().Row), EndCol: basetypes.SourceColumnFromTreeSitterColumn(declaration.EndPoint().Column), TypeName: basetypes.ShortModuleName(owner), Language: basetypes.LanguageCSharp, Meta: meta, ArgCount: csharpParameterArity(declaration, src)})
		em.Result.AddNode(node)
		if owner == "" {
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNodeFromID(node.ID), Kind: basetypes.EdgeDefines, SourceNode: declaration}))
		} else {
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: node.ID, To: basetypes.ToNodeFromID(owner), Kind: basetypes.EdgeMemberOf, SourceNode: declaration}))
		}
		h.emitCSFunctionShapeSubGraph(node.ID, declaration, src, em.FilePath, at.Line, em)
		bodies[node.ID] = csharpFunctionBody{declaration: declaration, body: body, startLine: at.Line}
		return true
	})
}

// csharpCallableBody also handles anonymous methods whose block has no body field.
func csharpCallableBody(declaration *tsitter.Node) *tsitter.Node {
	if body := declaration.ChildByFieldName("body"); body != nil {
		return body
	}
	for i := 0; i < int(declaration.NamedChildCount()); i++ {
		if child := declaration.NamedChild(i); child.Type() == "block" {
			return child
		}
	}
	return nil
}

// stampCSharpDeclaration records exact name tokens independently of graph display spans.
func stampCSharpDeclaration(meta map[string]any, name *tsitter.Node) {
	if name == nil {
		return
	}
	at := csharpSourcePosition(name)
	meta[basetypes.MetaLexicalDeclaration] = fmt.Sprintf("%d:%d", at.Line, at.Column)
}

// csharpParameterName handles typed and implicit lambda parameter syntax.
func csharpParameterName(parameter *tsitter.Node) *tsitter.Node {
	if parameter.Type() == "implicit_parameter" {
		return parameter
	}
	return parameter.ChildByFieldName("name")
}

// csharpParameterMeta retains ordinal and exact name-token identity together.
func csharpParameterMeta(name, parameter *tsitter.Node, position int, source []byte) map[string]any {
	meta := map[string]any{basetypes.MetaPosition: position, basetypes.MetaParameterKind: basetypes.ParameterPositionalOrKeyword}
	if csharpReferenceParameter(parameter, source) {
		meta[basetypes.MetaParameterKind] = basetypes.ParameterByReference
		meta[basetypes.MetaReferenceMode] = sourceReferenceMode(parameter, source)
	}
	if parameter.Type() == csParameterListKind {
		meta[basetypes.MetaVariadic] = true
	}
	stampCSharpDeclaration(meta, name)
	return meta
}

// csharpReferenceParameter preserves declaration-side reference semantics even when a caller omits in.
func csharpReferenceParameter(parameter *tsitter.Node, source []byte) bool {
	for index := uint32(0); index < parameter.ChildCount(); index++ {
		child := parameter.Child(int(index))
		switch child.Content(source) {
		case operationRef, operationOut, operationIn:
			return true
		}
	}
	return false
}

// emitLexicalCaptures emits only outer locals and parameters selected by lexical facts.
func (h *CSharpHandler) emitLexicalCaptures(src []byte, em *tsemitter.NodeEmitter, bodies csharpFunctionBodyIndex) {
	context := newCSharpExpressionContext(src, em.Result, em.Root)
	for owner, entry := range bodies {
		if !isCSharpNestedCallable(entry.declaration) {
			continue
		}
		syntax.Walk(entry.body, func(reference *tsitter.Node) bool {
			if reference != entry.body && isCSharpNestedCallable(reference) {
				return false
			}
			if reference.Type() == "identifier" {
				context.emitCapture(reference, owner, entry, em)
			}
			return true
		})
	}
}

// emitCapture excludes syntactic labels and checks the exact declaration owner.
func (context csharpExpressionContext) emitCapture(reference *tsitter.Node, owner string, entry csharpFunctionBody, em *tsemitter.NodeEmitter) {
	if !csharpIsValueReference(reference) {
		return
	}
	lookup := context.lookup(reference, strings.TrimSpace(reference.Content(context.src)), "")
	if lookup.State != basetypes.LexicalBound || (lookup.Binding.Kind != basetypes.LexicalVariable && lookup.Binding.Kind != basetypes.LexicalParameter) {
		return
	}
	declaration := context.sites[lookup.Binding.Declaration]
	if declaration == nil || (declaration.StartByte() >= entry.declaration.StartByte() && declaration.EndByte() <= entry.declaration.EndByte()) {
		return
	}
	if target := context.bindingGraphNode(lookup.Binding); target != nil {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: owner, To: basetypes.ToNodeFromID(target.ID), Kind: basetypes.EdgeCaptures, SourceNode: reference}))
	}
}

// csharpIsValueReference excludes declaration names, labels and type-only syntax.
func csharpIsValueReference(reference *tsitter.Node) bool {
	parent := reference.Parent()
	if parent == nil {
		return false
	}
	if name := parent.ChildByFieldName("name"); name != nil && name.Equal(reference) {
		return false
	}
	if parent.Type() == "argument" && parent.NamedChildCount() > 1 && reference.Equal(parent.NamedChild(0)) {
		return false
	}
	for current := reference; current.Parent() != nil; current = current.Parent() {
		parent = current.Parent()
		if csharpIsTypeOnlySyntax(parent.Type()) || csharpIsTypeField(parent, current) {
			return false
		}
		if parent.Type() == "block" || isCSharpFunctionDeclaration(parent) {
			return true
		}
	}
	return true
}

// csharpIsTypeOnlySyntax classifies names that cannot read runtime values.
func csharpIsTypeOnlySyntax(kind string) bool {
	switch kind {
	case "qualified_name", "type_argument_list", "type_parameter_list", "type_parameter_constraints_clause", "typeof_expression", "sizeof_expression", "default_expression", "goto_statement", "labeled_statement", "attribute":
		return true
	}
	return false
}

// csharpIsTypeField checks immediate grammar fields while walking toward a value body.
func csharpIsTypeField(parent, child *tsitter.Node) bool {
	for _, field := range []string{"type", "returns", "type_parameters"} {
		if value := parent.ChildByFieldName(field); value != nil && value.Equal(child) {
			return true
		}
	}
	return false
}
