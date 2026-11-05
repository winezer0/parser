// Package lexical adapts Go declarations to language-independent lexical facts.
package lexical

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"

	"github.com/winezer0/parser/basetypes"
)

type builder struct {
	source          []byte
	files           *token.FileSet
	facts           *basetypes.LexicalSnapshot
	imports         map[string]string
	explicitImports map[string]bool
	names           map[int]map[string]bool
	bodyScopes      map[*ast.BlockStmt]int
	guards          map[int]*ast.Ident
	skipAssignments map[*ast.AssignStmt]bool
}

type visitor struct {
	builder   *builder
	scope     int
	valueKind string
}

// Build extracts lexical ranges without importing or type-checking dependencies.
func Build(source []byte, imports map[string]string) *basetypes.LexicalSnapshot {
	b := &builder{source: source, files: token.NewFileSet(), imports: imports, explicitImports: make(map[string]bool), names: make(map[int]map[string]bool), bodyScopes: make(map[*ast.BlockStmt]int), guards: make(map[int]*ast.Ident), skipAssignments: make(map[*ast.AssignStmt]bool)}
	file, err := parser.ParseFile(b.files, "", source, parser.AllErrors|parser.SkipObjectResolution)
	b.facts = &basetypes.LexicalSnapshot{Version: basetypes.LexicalVersion, Complete: err == nil}
	end := basetypes.LexicalPosition{Line: 1, Column: 1}
	for _, ch := range source {
		if ch == '\n' {
			end.Line++
			end.Column = 1
		} else {
			end.Column++
		}
	}
	// An empty file still needs a nonempty root range for validation.
	if len(source) == 0 {
		end.Column++
	}
	b.facts.Scopes = []basetypes.LexicalScopeFact{{ID: 1, Kind: basetypes.LexicalFile, Start: basetypes.LexicalPosition{Line: 1, Column: 1}, End: end}}
	if file != nil && err == nil {
		for _, spec := range file.Imports {
			if spec.Name != nil {
				b.explicitImports[spec.Name.Name] = true
			}
		}
		ast.Walk(visitor{builder: b, scope: 1}, file)
		b.callableValues(file)
	}
	return b.facts
}

// position converts Go's native one-based coordinates without line-directive remapping.
func (b *builder) position(pos token.Pos) basetypes.LexicalPosition {
	p := b.files.PositionFor(pos, false)
	return basetypes.LexicalPosition{Line: p.Line, Column: p.Column}
}

// scope appends one lexical range; IDs are local to this immutable file snapshot.
func (b *builder) scope(node ast.Node, parent int, kind string) int {
	id := len(b.facts.Scopes) + 1
	b.facts.Scopes = append(b.facts.Scopes, basetypes.LexicalScopeFact{ID: id, ParentID: parent, Kind: kind, Start: b.position(node.Pos()), End: b.position(node.End())})
	return id
}

// bind records a newly introduced identifier; short redeclarations retain the old binding.
func (b *builder) bind(name *ast.Ident, scope int, kind string, at token.Pos) int {
	if name == nil || name.Name == "_" {
		return -1
	}
	if b.names[scope] == nil {
		b.names[scope] = make(map[string]bool)
	}
	if b.names[scope][name.Name] {
		return -1
	}
	b.names[scope][name.Name] = true
	visible := b.position(at)
	if scope == 1 {
		visible = b.facts.Scopes[0].Start
	}
	initialized := visible
	b.facts.Bindings = append(b.facts.Bindings, basetypes.LexicalBindingFact{Name: name.Name, ScopeID: scope, Kind: kind, Declaration: b.position(name.Pos()), VisibleFrom: visible, InitializedAt: &initialized})
	return len(b.facts.Bindings) - 1
}

// fields records only declared parameter names, never identifiers in their types.
func (b *builder) fields(fields *ast.FieldList, scope int, at token.Pos) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			if i := b.bind(name, scope, basetypes.LexicalParameter, at); i >= 0 {
				b.facts.Bindings[i].TypeName = b.typeText(field.Type)
			}
		}
	}
}

// typeText preserves declared type evidence independently of name visibility.
func (b *builder) typeText(node ast.Node) string {
	if node == nil {
		return ""
	}
	start, end := b.files.PositionFor(node.Pos(), false).Offset, b.files.PositionFor(node.End(), false).Offset
	if start < 0 || end > len(b.source) || start > end {
		return ""
	}
	return string(b.source[start:end])
}

// function creates the shared parameter/body scope used by short redeclarations.
func (b *builder) function(node ast.Node, typ *ast.FuncType, body *ast.BlockStmt, parent int) int {
	scope := b.scope(node, parent, basetypes.LexicalFunction)
	at := node.End()
	if body != nil {
		at = body.Pos()
	}
	b.fields(typ.Params, scope, at)
	b.fields(typ.Results, scope, at)
	b.fields(typ.TypeParams, scope, node.Pos())
	if body != nil {
		b.bodyScopes[body] = scope
	}
	return scope
}

// receiverTypeParameters records names declared by an instantiated method receiver.
func (b *builder) receiverTypeParameters(fields *ast.FieldList, scope int) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, expr := range receiverArguments(field.Type) {
			if name, ok := expr.(*ast.Ident); ok {
				b.bind(name, scope, basetypes.LexicalType, field.Pos())
			}
		}
	}
}

// receiverArguments returns the declared type arguments of a value or pointer receiver.
func receiverArguments(expr ast.Expr) []ast.Expr {
	if pointer, ok := expr.(*ast.StarExpr); ok {
		expr = pointer.X
	}
	switch instantiated := expr.(type) {
	case *ast.IndexExpr:
		return []ast.Expr{instantiated.Index}
	case *ast.IndexListExpr:
		return instantiated.Indices
	default:
		return nil
	}
}

// importSpec reuses parser-owned import aliases rather than guessing package names.
func (b *builder) importSpec(spec *ast.ImportSpec) {
	path, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		b.facts.Complete = false
		return
	}
	if spec.Name != nil {
		if spec.Name.Name == "." {
			b.facts.Complete = false
			return
		}
		b.bind(spec.Name, 1, basetypes.LexicalImport, spec.Pos())
		return
	}
	alias := ""
	for name, imported := range b.imports {
		if imported != path || b.explicitImports[name] {
			continue
		}
		if alias != "" {
			b.facts.Complete = false
			return
		}
		alias = name
	}
	if alias != "" {
		b.bind(&ast.Ident{Name: alias, NamePos: spec.Pos()}, 1, basetypes.LexicalImport, spec.Pos())
		return
	}
	// Unclassified imports can introduce a name, so builtin fallback is not proven.
	b.facts.Complete = false
}
