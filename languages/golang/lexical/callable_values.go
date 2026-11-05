package lexical

import (
	"go/ast"
	"go/token"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// callableValues records direct literal identities and discards proofs exposed to later writes or aliases.
func (b *builder) callableValues(file *ast.File) {
	bindings := make(map[basetypes.LexicalPosition]int)
	for i, fact := range b.facts.Bindings {
		bindings[fact.Declaration] = i
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				b.callableInitializers(n.Lhs, n.Rhs, bindings)
			}
		case *ast.ValueSpec:
			names := make([]ast.Expr, len(n.Names))
			for i, name := range n.Names {
				names[i] = name
			}
			b.callableInitializers(names, n.Values, bindings)
		}
		return true
	})
	index, err := shared.New(b.facts)
	if err != nil {
		b.facts.Complete = false
		return
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignStmt:
			for _, left := range n.Lhs {
				b.invalidateCallable(index, left, n.End(), bindings)
				b.recordStorageWrite(index, left, n.End(), bindings)
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				b.invalidateCallable(index, n.X, n.End(), bindings)
			}
		}
		return true
	})
}

// recordStorageWrite preserves real reassignment tokens for deferred captured-cell reads.
func (b *builder) recordStorageWrite(index *shared.Index, expression ast.Expr, at token.Pos, bindings map[basetypes.LexicalPosition]int) {
	name, ok := expression.(*ast.Ident)
	if !ok {
		return
	}
	selected := index.Lookup(name.Name, b.position(at))
	if selected.Binding.Declaration == b.position(name.Pos()) || selected.Dynamic {
		return
	}
	if slot, exists := bindings[selected.Binding.Declaration]; exists {
		b.facts.Bindings[slot].Events = append(b.facts.Bindings[slot].Events, basetypes.LexicalBindingEvent{
			At: b.position(at), State: basetypes.LexicalBound, WriteTarget: b.position(name.Pos()),
		})
	}
}

// callableInitializers accepts only independent, directly declared literal values.
func (b *builder) callableInitializers(left, right []ast.Expr, bindings map[basetypes.LexicalPosition]int) {
	if len(left) != len(right) {
		return
	}
	for i, expression := range left {
		name, named := expression.(*ast.Ident)
		literal, callable := right[i].(*ast.FuncLit)
		if !named || !callable {
			continue
		}
		if slot, exists := bindings[b.position(name.Pos())]; exists {
			at := b.position(literal.Pos())
			b.facts.Bindings[slot].CallableDeclaration = &at
			b.facts.Bindings[slot].Stable = true
		}
	}
}

// invalidateCallable removes a literal proof when its selected slot is reassigned or address-exposed.
func (b *builder) invalidateCallable(index *shared.Index, expression ast.Expr, at token.Pos, bindings map[basetypes.LexicalPosition]int) {
	name, ok := expression.(*ast.Ident)
	if !ok {
		return
	}
	selected := index.Lookup(name.Name, b.position(at))
	if selected.Binding.Declaration == b.position(name.Pos()) {
		return
	}
	if slot, exists := bindings[selected.Binding.Declaration]; exists {
		b.facts.Bindings[slot].CallableDeclaration = nil
	}
}
