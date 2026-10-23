package lexical

import (
	"go/ast"
	"go/token"

	"github.com/winezer0/parser/basetypes"
)

// Visit carries an independent lexical scope into each AST child subtree.
func (v visitor) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}
	b := v.builder
	switch n := node.(type) {
	case *ast.FuncDecl:
		if n.Recv == nil {
			b.bind(n.Name, v.scope, basetypes.LexicalFunction, n.Pos())
		}
		v.scope = b.function(n, n.Type, n.Body, v.scope)
		at := n.End()
		if n.Body != nil {
			at = n.Body.Pos()
		}
		b.fields(n.Recv, v.scope, at)
		b.receiverTypeParameters(n.Recv, v.scope)
	case *ast.FuncLit:
		v.scope = b.function(n, n.Type, n.Body, v.scope)
	case *ast.BlockStmt:
		if id := b.bodyScopes[n]; id != 0 {
			v.scope = id
		} else {
			v.scope = b.scope(n, v.scope, basetypes.LexicalBlock)
		}
	case *ast.IfStmt, *ast.ForStmt, *ast.SwitchStmt, *ast.SelectStmt:
		v.scope = b.scope(node, v.scope, basetypes.LexicalControl)
	case *ast.RangeStmt:
		v.scope = b.scope(n, v.scope, basetypes.LexicalControl)
		if n.Tok == token.DEFINE {
			b.rangeBindings(n, v.scope)
		}
	case *ast.TypeSwitchStmt:
		v.scope = b.scope(n, v.scope, basetypes.LexicalControl)
		b.typeSwitch(n, v.scope)
	case *ast.CaseClause:
		parent := v.scope
		v.scope = b.scope(n, parent, basetypes.LexicalClause)
		b.clauseGuard(parent, v.scope, n.Colon+1)
	case *ast.CommClause:
		v.scope = b.scope(n, v.scope, basetypes.LexicalClause)
	case *ast.AssignStmt:
		if n.Tok == token.DEFINE && !b.skipAssignments[n] {
			b.assignment(n, v.scope)
		}
	case *ast.ValueSpec:
		kind := basetypes.LexicalVariable
		if v.valueKind != "" {
			kind = v.valueKind
		}
		for _, name := range n.Names {
			if i := b.bind(name, v.scope, kind, n.End()); i >= 0 {
				b.facts.Bindings[i].TypeName = b.typeText(n.Type)
			}
		}
	case *ast.GenDecl:
		v.valueKind = basetypes.LexicalVariable
		if n.Tok == token.CONST {
			v.valueKind = basetypes.LexicalConstant
		}
	case *ast.TypeSpec:
		b.bind(n.Name, v.scope, basetypes.LexicalType, n.Name.End())
		if n.TypeParams != nil {
			v.scope = b.scope(n, v.scope, basetypes.LexicalBlock)
			b.fields(n.TypeParams, v.scope, n.Pos())
		}
	case *ast.ImportSpec:
		b.importSpec(n)
	}
	return v
}

// assignment records new short-variable names after the complete RHS.
func (b *builder) assignment(node *ast.AssignStmt, scope int) {
	for _, left := range node.Lhs {
		if name, ok := left.(*ast.Ident); ok {
			b.bind(name, scope, basetypes.LexicalVariable, node.End())
		}
	}
}

// rangeBindings begins key/value visibility in the loop body, after the range expression.
func (b *builder) rangeBindings(node *ast.RangeStmt, scope int) {
	for _, expr := range []ast.Expr{node.Key, node.Value} {
		if name, ok := expr.(*ast.Ident); ok {
			b.bind(name, scope, basetypes.LexicalVariable, node.Body.Pos())
		}
	}
}

// typeSwitch defers the guard's name to each implicit case scope.
func (b *builder) typeSwitch(node *ast.TypeSwitchStmt, scope int) {
	assignment, ok := node.Assign.(*ast.AssignStmt)
	if !ok || assignment.Tok != token.DEFINE || len(assignment.Lhs) != 1 {
		return
	}
	b.skipAssignments[assignment] = true
	if name, ok := assignment.Lhs[0].(*ast.Ident); ok {
		b.guards[scope] = name
	}
}

// clauseGuard finds the enclosing type-switch guard through its body scope.
func (b *builder) clauseGuard(parent, scope int, at token.Pos) {
	for parent != 0 {
		if name := b.guards[parent]; name != nil {
			b.bind(name, scope, basetypes.LexicalVariable, at)
			return
		}
		fact := b.facts.Scopes[parent-1]
		if fact.Kind == basetypes.LexicalClause || fact.Kind == basetypes.LexicalFunction {
			return
		}
		parent = fact.ParentID
	}
}
