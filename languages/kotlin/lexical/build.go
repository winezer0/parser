// Package lexical adapts Kotlin declaration environments to shared lexical facts.
package lexical

import (
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/kotlin/syntax"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type builder struct {
	*shared.Builder
	source       []byte
	packageScope int
	importScope  int
	script       bool
}

type environment struct {
	scope       int
	memberScope int
	ordered     bool
}

// Build extracts file-local name facts without loading dependencies or resolving overloads.
func Build(root *tsitter.Node, source []byte, filePath string, imports []basetypes.ImportBindingFact) *basetypes.LexicalSnapshot {
	start, end := basetypes.LexicalPosition{Line: 1, Column: 1}, basetypes.LexicalPosition{Line: 1, Column: 2}
	if root != nil && root.EndByte() > 0 {
		end = position(root, true)
	}
	b := &builder{Builder: shared.NewBuilder(start, end), source: source, script: strings.EqualFold(path.Ext(strings.ReplaceAll(filePath, `\`, "/")), ".kts")}
	b.packageScope = b.AddScope(1, basetypes.LexicalPackage, start, end)
	b.importScope = b.AddScope(b.packageScope, basetypes.LexicalBlock, start, end)
	b.imports(imports)
	if root == nil || root.HasError() {
		b.Incomplete("incomplete Kotlin syntax")
		return b.Snapshot
	}
	b.verifyImports(root, imports)
	env := environment{scope: b.importScope}
	if b.script {
		env = environment{scope: b.AddScope(b.importScope, basetypes.LexicalBlock, start, end), ordered: true}
		b.Snapshot.Mode = basetypes.LexicalScriptMode
	}
	b.children(root, env)
	return b.Snapshot
}

// verifyImports prevents missing parser import facts from proving a name absent.
func (b *builder) verifyImports(node *tsitter.Node, imports []basetypes.ImportBindingFact) {
	known := make(map[basetypes.LexicalPosition]bool)
	for _, fact := range imports {
		known[basetypes.LexicalPosition{Line: fact.StartLine, Column: fact.StartCol}] = true
	}
	var visit func(*tsitter.Node)
	visit = func(current *tsitter.Node) {
		if current.Type() == "import_header" && !known[position(current, false)] {
			b.Incomplete("missing Kotlin import binding")
			return
		}
		if current != node && current.Type() != "import_list" {
			return
		}
		for i := 0; i < int(current.NamedChildCount()); i++ {
			visit(current.NamedChild(i))
		}
	}
	visit(node)
}

// position converts grammar coordinates at the adapter boundary.
func position(node *tsitter.Node, end bool) basetypes.LexicalPosition {
	p := node.StartPoint()
	if end {
		p = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// child finds a direct grammar child without descending into types or expressions.
func child(node *tsitter.Node, kind string) *tsitter.Node {
	return syntax.Child(node, kind)
}

// imports reuses parser-owned import identities and isolates wildcard uncertainty.
func (b *builder) imports(imports []basetypes.ImportBindingFact) {
	for _, fact := range imports {
		if fact.BindingKind == basetypes.ImportBindingKindWildcard {
			b.Snapshot.Scopes[0].Dynamic = true
			continue
		}
		if fact.LocalName == "" {
			continue
		}
		at := basetypes.LexicalPosition{Line: fact.StartLine, Column: fact.StartCol}
		visible := b.Snapshot.Scopes[0].Start
		b.AddBinding(basetypes.LexicalBindingFact{Name: fact.LocalName, ScopeID: b.importScope, Kind: basetypes.LexicalImport, Declaration: at, VisibleFrom: visible, InitializedAt: &visible, Stable: true})
	}
}
