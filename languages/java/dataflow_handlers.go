package java

import (
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *javaFlowWalker) handleLocalVarDecl(node *sitter.Node) {
	typeName := ""
	if ty := node.ChildByFieldName("type"); ty != nil {
		typeName = normalizeJavaTypeName(ty.Content(w.src))
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		d := node.NamedChild(i)
		if d == nil || d.Type() != "variable_declarator" {
			continue
		}
		nameNode := d.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(w.src)
		if name == "" || name == "_" {
			continue
		}
		line := int(d.StartPoint().Row) + 1
		localID := w.javaEnsureLocalNode(name, line, typeName)
		w.scope.bindings[name] = []string{localID}
		if typeName != "" {
			w.scope.types[name] = typeName
		}
		val := d.ChildByFieldName("value")
		if val != nil {
			if !w.returnsOnly {
				sources := w.javaExprSources(val)
				w.emitJavaValueFlow(sources, localID, line)
			}
		}
	}
}

func (w *javaFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	if w.returnsOnly {
		return
	}
	sources := w.javaExprSources(right)
	if left.Type() == "identifier" {
		name := left.Content(w.src)
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			targetID := ids[0]
			w.emitJavaValueFlow(sources, targetID, line)
			for _, s := range sources {
				if s != "" {
					w.scope.bindings[name] = append(w.scope.bindings[name], s)
				}
			}
		}
	} else if left.Type() == "field_access" {
		fieldID := w.javaResolveFieldAccess(left)
		if fieldID != "" {
			w.emitJavaValueFlow(sources, fieldID, line)
		}
	}
}

func (w *javaFlowWalker) handleCall(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	name := javaCallMethodName(node, w.src)
	if name == "" {
		return
	}
	// semantic classification
	fn := node.ChildByFieldName("function")
	if fn == nil {
		fn = node
	}
	cs := classifyJavaCall(fn, w.src)
	lineNum := int(node.StartPoint().Row) + 1
	argIndex := 0
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		sources := w.javaExprSources(arg)
		if cs.category != "" {
			w.emitJavaTaggedArgOf(sources, name, argIndex, lineNum, cs.category, cs.helper)
		} else {
			w.emitJavaArgOf(sources, name, argIndex, lineNum)
		}
		argIndex++
	}
}

func (w *javaFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() != ";" {
				expr = c
				break
			}
		}
	}
	if expr == nil {
		return
	}
	sources := w.javaExprSources(expr)
	w.emitJavaReturnsTo(sources, int(node.StartPoint().Row)+1)
}
