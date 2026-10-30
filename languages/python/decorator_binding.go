package python

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// pyModuleClassmethodAlias recognizes a module-scoped expression proven to be builtins.classmethod.
func pyModuleClassmethodAlias(fn *sitter.Node, expression string, src []byte) bool {
	return pyModuleDecoratorAlias(fn, expression, src, pyBuiltinClassmethod)
}

// pyModuleDecoratorAlias reuses the same rebinding checks for each supported builtin descriptor.
func pyModuleDecoratorAlias(fn *sitter.Node, expression string, src []byte, builtin string) bool {
	if fn == nil || expression == "" || strings.ContainsAny(expression, "()[] \t\r\n") {
		return false
	}
	expressionParts := strings.Split(expression, ".")
	if len(expressionParts) > 2 || expressionParts[0] == "" || (len(expressionParts) == 2 && expressionParts[1] != builtin) {
		return false
	}
	var module, classNode *sitter.Node
	for current := fn; current != nil; current = current.Parent() {
		if current.Type() == "class_definition" && classNode == nil {
			classNode = current
		}
		if current.Type() == "module" {
			module = current
			break
		}
	}
	if module == nil || classNode == nil {
		return false
	}

	builtinName := true
	classAliases := make(map[string]bool)
	builtinModules := make(map[string]bool)
	for i := 0; i < int(module.NamedChildCount()); i++ {
		statement := module.NamedChild(i)
		if statement == nil || statement.StartByte() >= classNode.StartByte() {
			break
		}
		if statement.Type() == "function_definition" || statement.Type() == "class_definition" {
			name := statement.ChildByFieldName("name")
			if name != nil {
				boundName := name.Content(src)
				delete(classAliases, boundName)
				delete(builtinModules, boundName)
				if boundName == builtin {
					builtinName = false
				}
			}
			continue
		}
		if statement.Type() == "import_statement" || statement.Type() == "import_from_statement" {
			for _, binding := range pyModuleImportBindings(statement, src) {
				name := binding.localName
				importedModule, importedName := binding.module, binding.name
				isBuiltinClassmethod := importedModule == pyBuiltinModule && importedName == builtin
				classAliases[name] = isBuiltinClassmethod
				builtinModules[name] = importedModule == pyBuiltinModule && importedName == ""
				if name == builtin {
					builtinName = isBuiltinClassmethod
				}
			}
			continue
		}
		assignment := statement
		if assignment.Type() == "expression_statement" && assignment.NamedChildCount() == 1 {
			assignment = assignment.NamedChild(0)
		}
		if assignment != nil && assignment.Type() == "assignment" {
			left := assignment.ChildByFieldName("left")
			right := assignment.ChildByFieldName("right")
			if left != nil && left.Type() == "identifier" {
				name := left.Content(src)
				classAliases[name] = right != nil && pyModuleDecoratorExpression(right.Content(src), builtinName, classAliases, builtinModules, builtin)
				builtinModules[name] = right != nil && pyModuleBuiltinModuleExpression(right.Content(src), builtinModules)
				if name == builtin {
					builtinName = classAliases[name]
				}
				continue
			}
		}
		name := strings.Split(expression, ".")[0]
		if pyModuleStatementMayBind(statement, name, builtinModules, src) {
			if pyModuleIfAssignsSameDecorator(statement, name, pyDecoratorAliases{builtinName, classAliases, builtinModules, builtin}, src) {
				classAliases[name] = true
				delete(builtinModules, name)
				continue
			}
			delete(classAliases, name)
			delete(builtinModules, name)
			if name == builtin {
				builtinName = false
			}
		}
	}
	return pyModuleDecoratorExpression(expression, builtinName, classAliases, builtinModules, builtin)
}

type pyDecoratorAliases struct {
	builtinName      bool
	aliases, modules map[string]bool
	builtin          string
}

// pyModuleIfAssignsSameDecorator accepts only a simple exhaustive branch with identical built-in aliases.
func pyModuleIfAssignsSameDecorator(stmt *sitter.Node, name string, aliases pyDecoratorAliases, src []byte) bool {
	if stmt == nil || stmt.Type() != "if_statement" {
		return false
	}
	condition := stmt.ChildByFieldName("condition")
	consequence := stmt.ChildByFieldName("consequence")
	alternative := stmt.ChildByFieldName("alternative")
	if condition == nil || condition.Type() != "identifier" || consequence == nil || alternative == nil || alternative.Type() != "else_clause" || alternative.NamedChildCount() != 1 {
		return false
	}
	elseBody := alternative.NamedChild(0)
	return pyModuleBranchAssignsDecorator(consequence, name, aliases, src) &&
		pyModuleBranchAssignsDecorator(elseBody, name, aliases, src)
}

// pyModuleBranchAssignsDecorator checks one branch for a single proven built-in alias assignment.
func pyModuleBranchAssignsDecorator(body *sitter.Node, name string, aliases pyDecoratorAliases, src []byte) bool {
	if body == nil || body.Type() != "block" || body.NamedChildCount() != 1 {
		return false
	}
	statement := body.NamedChild(0)
	if statement.Type() == "expression_statement" && statement.NamedChildCount() == 1 {
		statement = statement.NamedChild(0)
	}
	if statement == nil || statement.Type() != "assignment" {
		return false
	}
	left, right := statement.ChildByFieldName("left"), statement.ChildByFieldName("right")
	return left != nil && left.Type() == "identifier" && left.Content(src) == name && right != nil &&
		pyModuleDecoratorExpression(right.Content(src), aliases.builtinName, aliases.aliases, aliases.modules, aliases.builtin)
}

type pyModuleImportBinding struct {
	localName string
	module    string
	name      string
}

// pyModuleImportBindings returns module-scope import bindings and their original names.
func pyModuleImportBindings(stmt *sitter.Node, src []byte) []pyModuleImportBinding {
	if stmt == nil {
		return nil
	}
	if stmt.Type() == "import_from_statement" {
		module := stmt.ChildByFieldName("module_name")
		if module == nil {
			return nil
		}
		var bindings []pyModuleImportBinding
		for _, binding := range pyImportFromBindings(stmt, src) {
			bindings = append(bindings, pyModuleImportBinding{localName: binding.Alias, module: module.Content(src), name: binding.ImportedName})
		}
		return bindings
	}
	if stmt.Type() != "import_statement" {
		return nil
	}
	var bindings []pyModuleImportBinding
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child == nil {
			continue
		}
		imported, local := "", ""
		if child.Type() == "dotted_name" {
			imported = child.Content(src)
			local = strings.Split(imported, ".")[0]
		} else if child.Type() == "aliased_import" {
			importedNode := child.ChildByFieldName("name")
			aliasNode := child.ChildByFieldName("alias")
			if importedNode != nil {
				imported = importedNode.Content(src)
				local = strings.Split(imported, ".")[0]
			}
			if aliasNode != nil {
				local = aliasNode.Content(src)
			}
		}
		if local != "" && imported != "" {
			bindings = append(bindings, pyModuleImportBinding{localName: local, module: imported})
		}
	}
	return bindings
}

// pyModuleDecoratorExpression evaluates a visible static alias without executing Python code.
func pyModuleDecoratorExpression(expression string, builtinName bool, classAliases, builtinModules map[string]bool, builtin string) bool {
	if expression == builtin {
		return builtinName
	}
	if classAliases[expression] {
		return true
	}
	parts := strings.Split(expression, ".")
	return len(parts) == 2 && parts[1] == builtin && builtinModules[parts[0]]
}

// pyModuleBuiltinModuleExpression recognizes direct names bound to the builtins module.
func pyModuleBuiltinModuleExpression(expression string, builtinModules map[string]bool) bool {
	if expression == pyBuiltinModule {
		return builtinModules[pyBuiltinModule]
	}
	return builtinModules[expression]
}

// pyModuleStatementMayBind checks module-level control statements for writes without entering callable scopes.
func pyModuleStatementMayBind(stmt *sitter.Node, name string, builtinModules map[string]bool, src []byte) bool {
	if stmt == nil || name == "" {
		return false
	}
	switch stmt.Type() {
	case "function_definition", "class_definition":
		declared := stmt.ChildByFieldName("name")
		return declared != nil && declared.Content(src) == name
	case "lambda":
		return false
	case "import_statement", "import_from_statement":
		for _, binding := range pyModuleImportBindings(stmt, src) {
			if binding.localName == name {
				return true
			}
		}
	case "assignment", "augmented_assignment", "named_expression", "for_statement", "as_pattern", "type_alias_statement", "case_pattern":
		left := stmt.ChildByFieldName("left")
		if stmt.Type() == "as_pattern" {
			left = stmt.ChildByFieldName("alias")
		} else if stmt.Type() == "named_expression" {
			left = stmt.ChildByFieldName("name")
		}
		if pyBindingTargetContains(left, name, src) || (stmt.Type() == "case_pattern" && name != "_" && stmt.Content(src) == name) {
			return true
		}
	case "delete_statement":
		for i := 0; i < int(stmt.NamedChildCount()); i++ {
			target := stmt.NamedChild(i)
			if pyDeleteTargetContains(target, name, src) || (builtinModules[name] && pyDeleteModuleAttributeContains(target, name, src)) {
				return true
			}
		}
	}
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		if pyModuleStatementMayBind(stmt.NamedChild(i), name, builtinModules, src) {
			return true
		}
	}
	return false
}

// pyDeleteModuleAttributeContains checks for attribute deletion through a known builtins-module alias.
func pyDeleteModuleAttributeContains(target *sitter.Node, name string, src []byte) bool {
	if target == nil {
		return false
	}
	if target.Type() == "attribute" {
		object := target.ChildByFieldName("object")
		return object != nil && object.Type() == "identifier" && object.Content(src) == name
	}
	if target.Type() != "pattern_list" && target.Type() != "tuple" && target.Type() != "list" && target.Type() != "list_splat" {
		return false
	}
	for i := 0; i < int(target.NamedChildCount()); i++ {
		if pyDeleteModuleAttributeContains(target.NamedChild(i), name, src) {
			return true
		}
	}
	return false
}

// pyDeleteTargetContains checks whether a delete target removes a local binding.
func pyDeleteTargetContains(target *sitter.Node, name string, src []byte) bool {
	if target == nil {
		return false
	}
	switch target.Type() {
	case "identifier":
		return target.Content(src) == name
	case "pattern_list", "tuple", "list", "list_splat":
		for i := 0; i < int(target.NamedChildCount()); i++ {
			if pyDeleteTargetContains(target.NamedChild(i), name, src) {
				return true
			}
		}
	}
	return false
}

// pyBindingTargetContains checks whether an assignment target binds a name.
func pyBindingTargetContains(target *sitter.Node, name string, src []byte) bool {
	if target == nil {
		return false
	}
	if target.Type() == "identifier" && target.Content(src) == name {
		return true
	}
	for i := 0; i < int(target.NamedChildCount()); i++ {
		if pyBindingTargetContains(target.NamedChild(i), name, src) {
			return true
		}
	}
	return false
}
