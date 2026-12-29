package java

import (
	"fmt"
	"path"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaLexicalLookup is the sole name-selection adapter used by Java consumers.
func javaLexicalLookup(result *basetypes.ExtractionResult, node *sitter.Node, name, namespace string) basetypes.LexicalLookup {
	unknown := basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	if result == nil || node == nil {
		return unknown
	}
	query, ok := result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	if !ok {
		return unknown
	}
	return query.LookupNamespace(name, namespace, javaSourcePosition(node))
}

// javaSourcePosition converts an AST start to the public source contract.
func javaSourcePosition(node *sitter.Node) basetypes.LexicalPosition {
	p := node.StartPoint()
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// javaLexicalReceiverType preserves occupied unknown types instead of guessing a class by spelling.
func javaLexicalReceiverType(result *basetypes.ExtractionResult, node *sitter.Node, name string) (string, bool) {
	value := javaLexicalLookup(result, node, name, basetypes.LexicalNamespaceValue)
	// A control-flow join can obscure the value without changing Java's declared storage type.
	declaredStorage := value.State == basetypes.LexicalUnknown && !value.Deferred && basetypes.HasLexicalStorageBinding(value)
	if (value.State == basetypes.LexicalBound || declaredStorage) && value.Binding.Kind != basetypes.LexicalImport {
		return javasyntax.NormalizeTypeName(value.Binding.TypeName), true
	}
	if value.State != basetypes.LexicalAbsent {
		return "", true
	}
	typ := javaLexicalLookup(result, node, name, basetypes.LexicalNamespaceType)
	if typ.State == basetypes.LexicalBound {
		return name, true
	}
	return "", typ.State != basetypes.LexicalAbsent
}

// javaBindingSite finds the exact name token selected by facts, without repeating visibility logic.
func javaBindingSite(root *sitter.Node, at basetypes.LexicalPosition) *sitter.Node {
	var site *sitter.Node
	javasyntax.Walk(root, func(node *sitter.Node) bool {
		if site != nil {
			return false
		}
		if (node.Type() == "identifier" || node.Type() == "type_identifier") && javaSourcePosition(node) == at {
			site = node
			return false
		}
		return true
	})
	return site
}

// javaBindingGraphNode maps a selected name token to its existing declaration node.
func javaBindingGraphNode(result *basetypes.ExtractionResult, site *sitter.Node, fact basetypes.LexicalBindingFact) *basetypes.Node {
	if result == nil || site == nil {
		return nil
	}
	declaration := site.Parent()
	if declaration == nil {
		return nil
	}
	if declaration.Type() == "variable_declarator" && fact.Kind == basetypes.LexicalField {
		declaration = declaration.Parent()
	}
	if fact.Kind == basetypes.LexicalParameter && (declaration.Type() == "inferred_parameters" || declaration.Type() == "lambda_expression") {
		declaration = site
	}
	return javaDeclarationGraphNode(result, declaration, fact)
}

// javaDeclarationGraphNode reuses the exact emitted declaration identity for lexical and value-flow bindings.
func javaDeclarationGraphNode(result *basetypes.ExtractionResult, declaration *sitter.Node, fact basetypes.LexicalBindingFact) *basetypes.Node {
	at := javaSourcePosition(declaration)
	for _, node := range result.Nodes {
		if node.Name != fact.Name || node.StartLine != at.Line || node.StartCol != at.Column {
			continue
		}
		switch fact.Kind {
		case basetypes.LexicalParameter:
			if node.Kind == basetypes.KindParam {
				return node
			}
		case basetypes.LexicalField:
			if node.Kind == basetypes.KindField || node.Kind == basetypes.KindConstant {
				return node
			}
		case basetypes.LexicalFunction:
			if node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindFunction {
				return node
			}
		case basetypes.LexicalType:
			if node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface {
				return node
			}
		}
	}
	return nil
}

// javaSelectedBinding materializes only the declaration selected by the authoritative query.
func javaSelectedBinding(em *tsemitter.NodeEmitter, reference *sitter.Node, fact basetypes.LexicalBindingFact) javaResolvedBinding {
	site := javaBindingSite(em.Root, fact.Declaration)
	if site == nil {
		return javaResolvedBinding{}
	}
	methods := javaMethodASTOwners(em.Root, em.Result)
	closures := map[uintptr]string{}
	for _, node := range em.Result.Nodes {
		if node.Kind != basetypes.KindClosure {
			continue
		}
		javasyntax.Walk(em.Root, func(ast *sitter.Node) bool {
			if ast.Type() == "lambda_expression" && javaSourcePosition(ast) == (basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}) {
				closures[ast.Id()] = node.ID
			}
			return true
		})
	}
	owner := javaCallableOwner(site, methods, closures)
	typeName := javasyntax.NormalizeTypeName(fact.TypeName)
	if node := javaBindingGraphNode(em.Result, site, fact); node != nil {
		return javaResolvedBinding{javaFlowBinding: javaFlowBinding{id: node.ID, typeName: typeName}, ownerID: owner}
	}
	if fact.Kind != basetypes.LexicalVariable && fact.Kind != basetypes.LexicalParameter {
		return javaResolvedBinding{}
	}
	declaration := site
	if site.Parent().Type() == "variable_declarator" {
		declaration = site.Parent()
	}
	at := javaSourcePosition(declaration)
	spec := javaLocalBindingSpec{ownerID: owner, name: fact.Name, line: at.Line, col: at.Column, typeName: typeName}
	id := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: fact.Name, FilePath: em.FilePath, StartLine: at.Line, StartCol: at.Column, IsResolved: true})
	return javaResolvedBinding{javaFlowBinding: javaFlowBinding{id: id, typeName: typeName}, ownerID: owner, local: &spec}
}

// stampJavaLexicalDeclarations persists exact name identities without moving declaration spans.
func stampJavaLexicalDeclarations(em *tsemitter.NodeEmitter) {
	for _, fact := range em.Result.LexicalSnapshot.Bindings {
		positions := append([]basetypes.LexicalPosition{fact.Declaration}, fact.AdditionalDeclarations...)
		for _, at := range positions {
			stampJavaLexicalDeclaration(em, fact, at)
		}
	}
}

// stampJavaLexicalDeclaration correlates one exact name token with an emitted declaration.
func stampJavaLexicalDeclaration(em *tsemitter.NodeEmitter, fact basetypes.LexicalBindingFact, at basetypes.LexicalPosition) {
	site := javaBindingSite(em.Root, at)
	node := javaBindingGraphNode(em.Result, site, fact)
	if node == nil {
		return
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	node.Meta[basetypes.MetaLexicalDeclaration] = fmt.Sprintf("%d:%d", at.Line, at.Column)
}

// javaStampCallLexical separates bare method lookup from selector receiver occupancy.
func javaStampCallLexical(meta map[string]any, call javaDeferredCall, em *tsemitter.NodeEmitter, source []byte) {
	result := em.Result
	name, namespace := call.name, basetypes.LexicalNamespaceMethod
	if call.isSelector {
		object := call.callNode.ChildByFieldName("object")
		if object == nil || object.Type() != "identifier" {
			return
		}
		name, namespace = call.receiver, basetypes.LexicalNamespaceValue
	}
	selected := javaLexicalLookup(result, call.callNode, name, namespace)
	if !call.isSelector && selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalFunction {
		site := javaBindingSite(em.Root, selected.Binding.Declaration)
		if declaration := javaBindingGraphNode(result, site, selected.Binding); declaration != nil && declaration.TypeName != "" {
			basetypes.StampReceiverTypeEvidence(meta, result, declaration.TypeName, basetypes.ReceiverEvidenceTyped)
		}
	}
	if !call.isSelector && selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalImport {
		for _, fact := range result.ImportBindingFacts {
			if fact.LocalName != name || fact.BindingKind != basetypes.ImportBindingKindStaticMember {
				continue
			}
			owner := path.Dir(fact.ImportPath)
			basetypes.StampReceiverTypeEvidence(meta, result, path.Base(owner), basetypes.ReceiverEvidenceExplicit)
			meta[basetypes.MetaImportPath] = owner
			meta[basetypes.MetaImportLocalName] = name
			meta[basetypes.MetaImportedName] = fact.ImportedName
		}
	}
	if !call.isSelector && selected.State == basetypes.LexicalUnknown && selected.BoundaryKind == basetypes.LexicalClass {
		// Inheritance is resolved by the receiver graph, not guessed by spelling.
		if owner := javaEnclosingReceiver(call.callNode, source); owner != "" {
			basetypes.StampReceiverTypeEvidence(meta, result, owner, basetypes.ReceiverEvidenceTyped)
		}
	}
	if call.isSelector && selected.State == basetypes.LexicalAbsent {
		return
	}
	meta[basetypes.MetaLexicalName] = name
	meta[basetypes.MetaLexicalNamespace] = namespace
	meta[basetypes.MetaLexicalState] = selected.State
}

// javaLexicalSources separates declaration identity from the walker's value propagation.
func (w *javaFlowWalker) javaLexicalSources(node *sitter.Node) []string {
	fact := javaLexicalLookup(w.em.Result, node, node.Content(w.src), basetypes.LexicalNamespaceValue)
	unknownStorage := fact.State == basetypes.LexicalUnknown && !fact.Deferred && basetypes.HasLexicalStorageBinding(fact)
	if fact.State != basetypes.LexicalBound && !unknownStorage {
		return nil
	}
	selected := javaSelectedBinding(w.em, node, fact.Binding)
	if selected.id == "" {
		return nil
	}
	if selected.local != nil {
		javaEmitLocalNode(w.em, *selected.local)
	}
	values := w.scope.bindings[fact.Binding.Name]
	if len(values) > 0 {
		return append([]string(nil), values...)
	}
	return []string{selected.id}
}
