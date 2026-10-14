package java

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
	for _, v := range varBuf {
		if !shouldInferJavaLocal(tenv, v) || v.defNode == nil {
			continue
		}
		for i := 0; i < int(v.defNode.NamedChildCount()); i++ {
			decl := v.defNode.NamedChild(i)
			if decl == nil || decl.Type() != "variable_declarator" {
				continue
			}
			name := decl.ChildByFieldName("name")
			if name == nil || name.Content(src) != v.name {
				continue
			}
			value := decl.ChildByFieldName("value")
			for value != nil && value.Type() == "parenthesized_expression" {
				value = value.NamedChild(0)
			}
			if value != nil && value.Type() == "object_creation_expression" {
				if typeName := inferTypeFromJavaNewExpr(value, src); typeName != "" {
					tenv[v.name] = typeName
				}
			}
			break
		}
	}
}

// shouldInferJavaLocal reports whether a local variable needs type inference.
func shouldInferJavaLocal(tenv typeEnv, v javaDeferredVar) bool {
	if !v.isLocal || v.defNode == nil {
		return false
	}
	_, exists := tenv[v.name]
	return !exists
}
