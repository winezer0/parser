package jsts

import (
	"path/filepath"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
	sitter "github.com/winezer0/parser/tsitter"
)

type lexicalBuilder struct {
	*lexical.Builder
	src          []byte
	importFacts  []basetypes.ImportBindingFact
	assignments  []lexicalAssignment
	evals        []lexicalAssignment
	constructors []lexicalConstructor
	captured     map[int]bool
	globalSlots  map[string]int
}

type lexicalConstructor struct {
	binding     int
	constructor *sitter.Node
}

type lexicalAssignment struct {
	node  *sitter.Node
	state lexicalWalk
}

type lexicalWalk struct {
	scope, variable int
	strict          bool
	joins           []*sitter.Node
	phaseStart      *basetypes.LexicalPosition
}

// BuildLexicalSnapshot shares runtime name semantics between JavaScript and TypeScript.
func BuildLexicalSnapshot(root *sitter.Node, src []byte, filePath string, imports ...[]basetypes.ImportBindingFact) *basetypes.LexicalSnapshot {
	start, end := basetypes.LexicalPosition{Line: 1, Column: 1}, basetypes.LexicalPosition{Line: 1, Column: 1}
	for _, ch := range src {
		if ch == '\n' {
			end.Line++
			end.Column = 1
		} else {
			end.Column++
		}
	}
	if len(src) == 0 {
		end.Column++
	}
	b := &lexicalBuilder{Builder: lexical.NewBuilder(start, end), src: src, captured: make(map[int]bool), globalSlots: make(map[string]int)}
	if len(imports) > 0 {
		b.importFacts = imports[0]
	}
	if root == nil || root.HasError() {
		b.Incomplete("incomplete JavaScript/TypeScript syntax")
		return b.Snapshot
	}
	mode := basetypes.LexicalScriptMode
	if ext := strings.ToLower(filepath.Ext(filePath)); ext == ".mjs" || ext == ".mts" {
		mode = basetypes.LexicalModuleMode
	}
	lexicalChildren(root, func(child *sitter.Node) {
		if child.Type() == "import_statement" || child.Type() == "export_statement" {
			mode = basetypes.LexicalModuleMode
		}
	})
	if mode == basetypes.LexicalScriptMode && strictDirective(root, src) {
		mode = basetypes.LexicalStrictMode
	}
	b.Snapshot.Mode = mode
	b.walk(root, lexicalWalk{scope: 1, variable: 1, strict: mode != basetypes.LexicalScriptMode})
	for _, assignment := range b.assignments {
		b.assignment(assignment.node, assignment.state)
	}
	for index := range b.captured {
		binding := &b.Snapshot.Bindings[index]
		binding.Stable, binding.DeferredWrite = false, true
		for i := range binding.Events {
			binding.Events[i].State = basetypes.LexicalUnknown
		}
	}
	query, err := lexical.New(b.Snapshot)
	if err != nil {
		b.Incomplete(err.Error())
		return b.Snapshot
	}
	for _, value := range b.constructors {
		selected := LexicalAt(query, value.constructor, value.constructor.Content(src))
		if selected.Dynamic || selected.Binding.Name != "" && selected.Binding.Kind != basetypes.LexicalType {
			b.Snapshot.Bindings[value.binding].TypeName = ""
		}
	}
	for _, call := range b.evals {
		selected := LexicalAt(query, call.node, "eval")
		if selected.State == basetypes.LexicalAbsent || selected.State == basetypes.LexicalUnknown {
			b.dynamic(call.state.variable, "direct JavaScript eval")
		}
	}
	return b.Snapshot
}

// lexicalPosition converts native syntax coordinates exactly once at the adapter boundary.
func lexicalPosition(node *sitter.Node, end bool) basetypes.LexicalPosition {
	p := node.StartPoint()
	if end {
		p = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// strictDirective inspects only the directive prologue of a script or callable body.
func strictDirective(node *sitter.Node, src []byte) bool {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		statement := node.NamedChild(i)
		if statement.Type() == "comment" {
			continue
		}
		if statement.Type() != "expression_statement" || statement.NamedChildCount() != 1 || statement.NamedChild(0).Type() != "string" {
			return false
		}
		text := statement.NamedChild(0).Content(src)
		if text == "\"use strict\"" || text == "'use strict'" {
			return true
		}
	}
	return false
}

// slot records name occupancy independently of the value's initialization point.
func (b *lexicalBuilder) slot(name *sitter.Node, scope int, kind string, initialized *basetypes.LexicalPosition) int {
	return b.AddBinding(basetypes.LexicalBindingFact{Name: name.Content(b.src), ScopeID: scope, Kind: kind, Declaration: lexicalPosition(name, false), VisibleFrom: b.Snapshot.Scopes[scope-1].Start, InitializedAt: initialized})
}

// dynamic records unresolved runtime lookup without discarding surrounding syntax facts.
func (b *lexicalBuilder) dynamic(scope int, message string) {
	b.Snapshot.Scopes[scope-1].Dynamic = true
	b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, message)
}

// LexicalAt performs a public-coordinate lookup for an existing syntax occurrence.
func LexicalAt(query basetypes.LexicalQuery, node *sitter.Node, name string) basetypes.LexicalLookup {
	if query == nil || node == nil {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	return query.Lookup(name, lexicalPosition(node, false))
}

// LexicalImportVisible shares import and implicit-runtime-name visibility decisions.
func LexicalImportVisible(query basetypes.LexicalQuery, node *sitter.Node, name string) bool {
	result := LexicalAt(query, node, name)
	return result.State == basetypes.LexicalBound && result.Binding.Kind == basetypes.LexicalImport || result.State == basetypes.LexicalAbsent && (name == "require" || name == "process")
}
