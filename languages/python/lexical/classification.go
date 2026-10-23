package lexical

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// directives collects whole-block name redirects before any local classification.
func (b *builder) directives(node *sitter.Node, scope int) {
	if node == nil || blockBoundary(node) {
		return
	}
	if node.Type() == "global_statement" || node.Type() == "nonlocal_statement" {
		children(node, func(name *sitter.Node) { b.redirect(name, scope, node.Type() == "global_statement") })
		return
	}
	children(node, func(child *sitter.Node) { b.directives(child, scope) })
}

// redirect resolves nonlocal through function scopes and diagnoses invalid declarations.
func (b *builder) redirect(name *sitter.Node, scope int, global bool) {
	if name.Type() != "identifier" {
		return
	}
	if scope == 1 {
		if !global {
			b.Incomplete("nonlocal declaration at module level")
		}
		return
	}
	b.validateDirective(name, scope)
	text, target := name.Content(b.src), 1
	if !global {
		target = b.nonlocalScope(scope, text)
	}
	if target == 0 {
		b.Incomplete("nonlocal name has no enclosing function binding: " + text)
		return
	}
	if b.redirects[scope] == nil {
		b.redirects[scope] = make(map[string]int)
	}
	if previous, exists := b.redirects[scope][text]; exists {
		if previous != target {
			b.Incomplete("conflicting Python name directives: " + text)
		}
		return
	}
	b.redirects[scope][text] = target
	b.Snapshot.Redirects = append(b.Snapshot.Redirects, basetypes.LexicalRedirectFact{Name: text, ScopeID: scope, TargetScopeID: target})
}

// nonlocalScope finds an already classified enclosing function slot, skipping class namespaces.
func (b *builder) nonlocalScope(scope int, name string) int {
	for parent := b.Snapshot.Scopes[scope-1].ParentID; parent != 0; parent = b.Snapshot.Scopes[parent-1].ParentID {
		if b.Snapshot.Scopes[parent-1].Kind != basetypes.LexicalFunction {
			continue
		}
		if _, exists := b.Binding(parent, name); exists {
			return parent
		}
	}
	return 0
}

// collect preclassifies all assignments in one code block, including conditional writes.
func (b *builder) collect(node *sitter.Node, scope int) {
	if node == nil {
		return
	}
	if blockBoundary(node) {
		if name := node.ChildByFieldName("name"); name != nil && (node.Type() == "function_definition" || node.Type() == "class_definition") {
			kind := basetypes.LexicalFunction
			if node.Type() == "class_definition" {
				kind = basetypes.LexicalType
			}
			b.declare(name, scope, kind)
		}
		b.collectWalrus(node, scope)
		return
	}
	switch node.Type() {
	case "assignment", "augmented_assignment", "for_statement":
		b.declareNames(boundNames(node.ChildByFieldName("left")), scope)
	case "named_expression":
		b.declareNames(boundNames(node.ChildByFieldName("name")), scope)
	case "as_pattern":
		b.declareNames(boundNames(node.ChildByFieldName("alias")), scope)
	case "delete_statement":
		children(node, func(child *sitter.Node) { b.declareNames(boundNames(child), scope) })
	case "case_pattern":
		b.declareNames(patternNames(node), scope)
	case "import_statement", "import_from_statement":
		b.importSlots(node, scope)
	case "type_alias_statement":
		if name := node.ChildByFieldName("left"); name != nil {
			b.declareNames(aliasNames(name), scope)
		}
	}
	children(node, func(child *sitter.Node) { b.collect(child, scope) })
}

// declareNames records the runtime names selected by the syntax pattern.
func (b *builder) declareNames(names []*sitter.Node, scope int) {
	for _, name := range names {
		b.declare(name, scope, basetypes.LexicalVariable)
	}
}

// collectWalrus classifies comprehension assignment expressions in their enclosing block.
func (b *builder) collectWalrus(node *sitter.Node, scope int) {
	outerWalrus(node, func(name *sitter.Node) { b.declareNames(boundNames(name), scope) })
}

// importSlots uses authoritative import occurrences instead of re-parsing import aliases.
func (b *builder) importSlots(node *sitter.Node, scope int) {
	start, end := position(node, false), position(node, true)
	for _, imported := range b.imports {
		at := basetypes.LexicalPosition{Line: imported.StartLine, Column: imported.StartCol}
		if imported.LocalName == "" || imported.LocalName == "*" {
			continue
		}
		if at.Line < start.Line || at.Line > end.Line {
			continue
		}
		if at.Line == start.Line && at.Column < start.Column || at.Line == end.Line && at.Column >= end.Column {
			continue
		}
		fact := b.Snapshot.Scopes[b.targetScope(scope, imported.LocalName)-1]
		initialized := fact.End
		b.AddBinding(basetypes.LexicalBindingFact{Name: imported.LocalName, ScopeID: fact.ID, Kind: basetypes.LexicalImport, Declaration: at, VisibleFrom: fact.Start, InitializedAt: &initialized, FallbackOnUnbound: fact.Kind == basetypes.LexicalFile || fact.Kind == basetypes.LexicalClass})
	}
}

// validateDirective rejects a use or assignment preceding a global/nonlocal declaration.
func (b *builder) validateDirective(name *sitter.Node, scope int) {
	root := name.Parent()
	for root.Parent() != nil && position(root, false) != b.Snapshot.Scopes[scope-1].Start {
		root = root.Parent()
	}
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node == nil || node.StartByte() >= name.Parent().StartByte() {
			return
		}
		if node.Type() == "global_statement" || node.Type() == "nonlocal_statement" {
			return
		}
		if blockBoundary(node) {
			declared := node.ChildByFieldName("name")
			if declared != nil && declared.Content(b.src) == name.Content(b.src) {
				b.Incomplete("Python directive follows a name binding")
			}
			b.directiveHeader(node, visit)
			return
		}
		if node.Type() == "identifier" && node.Content(b.src) == name.Content(b.src) && directiveNameRole(node) {
			b.Incomplete("Python directive follows a name use")
		}
		children(node, visit)
	}
	visit(root)
}
