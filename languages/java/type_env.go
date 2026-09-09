package java

import (
	langreferences "github.com/winezer0/parser/languages/langutils/references"
	sitter "github.com/winezer0/parser/tsitter"
)

// buildJavaTypeEnv builds explicit and inferred variable types for one file.
func buildJavaTypeEnv(varBuf []javaDeferredVar, src []byte) typeEnv {
	tenv := make(typeEnv)
	addJavaExplicitLocals(tenv, varBuf)
	addJavaExplicitFields(tenv, varBuf)
	inferJavaLocalTypes(tenv, varBuf, src)
	return tenv
}

// addJavaExplicitLocals adds explicitly typed local variables to the environment.
func addJavaExplicitLocals(tenv typeEnv, varBuf []javaDeferredVar) {
	for _, v := range varBuf {
		if v.isLocal && v.explicit != "" {
			tenv[v.name] = v.explicit
		}
	}
}

// addJavaExplicitFields adds explicitly typed fields without replacing locals.
func addJavaExplicitFields(tenv typeEnv, varBuf []javaDeferredVar) {
	for _, v := range varBuf {
		if v.isLocal || v.explicit == "" {
			continue
		}
		if _, exists := tenv[v.name]; !exists {
			tenv[v.name] = v.explicit
		}
	}
}

// inferJavaLocalTypes infers missing local types from object creation expressions.
func inferJavaLocalTypes(tenv typeEnv, varBuf []javaDeferredVar, src []byte) {
	definitions := make(map[uintptr][]javaDeferredVar)
	for _, v := range varBuf {
		if !shouldInferJavaLocal(tenv, v) || v.defNode == nil {
			continue
		}
		definitions[v.defNode.Id()] = append(definitions[v.defNode.Id()], v)
	}
	for _, vars := range definitions {
		if len(vars) == 0 {
			continue
		}
		langreferences.WalkNodes(vars[0].defNode, func(n *sitter.Node) {
			if n.Type() != "object_creation_expression" {
				return
			}
			typeName := inferTypeFromJavaNewExpr(n, src)
			if typeName == "" {
				return
			}
			variableName := javaObjectCreationVariableName(n, src, vars[0].defNode)
			for _, variable := range vars {
				if variableName != "" && variableName != variable.name {
					continue
				}
				if _, exists := tenv[variable.name]; !exists {
					tenv[variable.name] = typeName
				}
			}
		})
	}
}

// javaObjectCreationVariableName returns the local declarator owning an object creation.
func javaObjectCreationVariableName(node *sitter.Node, src []byte, declaration *sitter.Node) string {
	if node == nil || declaration == nil {
		return ""
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "variable_declarator" {
			if name := parent.ChildByFieldName("name"); name != nil {
				return name.Content(src)
			}
		}
		if parent.Id() == declaration.Id() {
			break
		}
	}
	return ""
}

// shouldInferJavaLocal reports whether a local variable needs type inference.
func shouldInferJavaLocal(tenv typeEnv, v javaDeferredVar) bool {
	if !v.isLocal || v.defNode == nil {
		return false
	}
	_, exists := tenv[v.name]
	return !exists
}
