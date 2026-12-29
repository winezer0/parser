package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// typeEnv is the type environment.
type typeEnv = map[string]string

var pythonBuiltinNames = map[string]struct{}{
	"": {}, "None": {}, "Any": {}, "Never": {},
	"object": {}, "str": {}, "int": {}, "float": {},
	"bool": {}, "bytes": {}, "bytearray": {}, "complex": {},
	"list": {}, "dict": {}, "set": {}, "tuple": {},
	"frozenset": {}, basetypes.MetaType: {}, "Exception": {},
	"BaseException": {}, "ValueError": {}, "TypeError": {},
	"KeyError": {}, "IndexError": {}, "RuntimeError": {},
	"OSError": {}, "IOError": {}, "StopIteration": {},
	"print": {}, "len": {}, "range": {}, "enumerate": {},
	"zip": {}, "map": {}, "filter": {}, "sorted": {},
	"reversed": {}, "any": {}, "all": {}, "min": {},
	"max": {}, "sum": {}, "abs": {}, "round": {},
	"input": {}, "open": {}, "isinstance": {}, "issubclass": {},
	"hasattr": {}, "getattr": {}, "setattr": {}, "delattr": {},
	"super": {}, "property": {}, "staticmethod": {}, "classmethod": {},
	"id": {}, "hash": {}, "repr": {}, "next": {}, "iter": {},
	"callable": {}, "chr": {}, "ord": {}, "hex": {}, "oct": {},
	"bin": {}, "ascii": {}, "format": {}, "vars": {}, "dir": {},
	"globals": {}, "locals": {}, "exec": {}, "eval": {},
	"compile": {}, "breakpoint": {}, "__import__": {}, "memoryview": {},
}

// normalizePyTypeName preserves concrete built-in receiver types as local facts.
func normalizePyTypeName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if i := strings.Index(s, "["); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimPrefix(s, "*")
	qualified := s
	if i := strings.LastIndex(s, "."); i >= 0 {
		s = s[i+1:]
	}
	s = strings.TrimSpace(s)
	// A qualified homonym must not acquire the identity of a built-in type.
	if builtin.LookupKind(basetypes.LanguagePython, s, basetypes.KindType) && s != "None" {
		if strings.Contains(qualified, ".") {
			return strings.TrimSpace(qualified)
		}
		return s
	}
	// Unknown typing markers and callable names do not identify receiver types.
	if isPythonBuiltin(s) {
		return ""
	}
	return s
}

// isPythonBuiltin reports whether a name is a Python built-in type or function.
func isPythonBuiltin(name string) bool {
	_, ok := pythonBuiltinNames[name]
	return ok
}

// detectPythonORMModel detects an ORM model class and emits an EdgeModelsTable edge.
func (h *PyHandler) detectPythonORMModel(classNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	filePath, result := em.FilePath, em.Result
	classID := em.FindNodeID(basetypes.KindType, pyClassName(classNode, src))
	className := pyClassName(classNode, src)
	// Filter abstract base classes: Base, DeclarativeBase, and Model do not emit table nodes.
	if pyClassLooksLikeAbstractBase(className) {
		return
	}
	bases := pyClassBaseNames(classNode, src)
	if !pyClassLooksLikeORM(bases) {
		return
	}
	tableName, derivation, declared := pyClassExplicitTableName(classNode, src)
	if tableName == "" {
		if declared {
			return
		}
		tableName = pyDefaultTableName(className)
		derivation = "convention"
	}
	if tableName == "" {
		return
	}
	tableID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindTable, Name: tableName, PkgName: "orm", IsResolved: true})
	// Deduplicate table nodes.
	if pyTableNodeAlreadyEmitted(result, tableID) {
		return
	}
	result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
		ID: tableID, Kind: basetypes.KindTable, Name: tableName, FilePath: filePath,
		StartLine: int(classNode.StartPoint().Row) + 1, EndLine: int(classNode.EndPoint().Row) + 1,
		Language: basetypes.LanguagePython,
		Meta:     map[string]any{basetypes.MetaDialect: "orm", basetypes.MetaSchema: "", basetypes.MetaSource: "python-orm"},
	}))
	flavor := pyORMFlavor(bases)
	line := int(classNode.StartPoint().Row) + 1
	result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: classID, To: basetypes.ToNodeFromID(tableID), Kind: basetypes.EdgeModelsTable,
		SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
		Meta: map[string]any{basetypes.MetaORM: flavor, basetypes.MetaBinding: "subclass", basetypes.MetaTableName: tableName, basetypes.MetaDerivation: derivation},
	}))
}

// pyClassBaseNames extracts the list of base class names.
func pyClassBaseNames(classNode *sitter.Node, src []byte) []string {
	superclasses := classNode.ChildByFieldName("superclasses")
	if superclasses == nil {
		return nil
	}
	var bases []string
	for i := 0; i < int(superclasses.NamedChildCount()); i++ {
		child := superclasses.NamedChild(i)
		if child == nil {
			continue
		}
		name := extractSuperclassName(child, src)
		if name == "" {
			continue
		}
		// Remove generic parameters.
		if idx := strings.IndexByte(name, '['); idx > 0 {
			name = name[:idx]
		}
		// Remove call arguments.
		if idx := strings.IndexByte(name, '('); idx > 0 {
			name = name[:idx]
		}
		bases = append(bases, name)
	}
	return bases
}

// pyClassLooksLikeORM reports whether the base class list contains an ORM base class.
func pyClassLooksLikeORM(bases []string) bool {
	ormBases := map[string]bool{
		"Base": true, "DeclarativeBase": true, "Model": true,
		"db.Model": true, "models.Model": true, "SQLModel": true,
	}
	for _, b := range bases {
		if ormBases[b] {
			return true
		}
	}
	return false
}

// pyORMFlavor determines the ORM framework flavor.
func pyORMFlavor(bases []string) string {
	for _, b := range bases {
		if b == "models.Model" || b == "Model" {
			return "django"
		}
	}
	return "sqlalchemy"
}

// pyClassExplicitTableName extracts an explicit table name from the class body.
func pyClassExplicitTableName(classNode *sitter.Node, src []byte) (tableName, derivation string, declared bool) {
	body := classNode.ChildByFieldName("body")
	if body == nil {
		return "", "", false
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		stmt := body.NamedChild(i)
		if stmt == nil {
			continue
		}
		// Check __tablename__ = "...".
		if name, val := pyCheckAssignment(stmt, "__tablename__", src); name != "" {
			return val, "__tablename__", true
		}
		if pyAssignmentTargets(stmt, "__tablename__", src) {
			return "", "", true
		}
		// Check class Meta: db_table = "...".
		if stmt.Type() == "class_definition" {
			metaName := stmt.ChildByFieldName("name")
			if metaName != nil && metaName.Content(src) == "Meta" {
				metaBody := stmt.ChildByFieldName("body")
				if metaBody != nil {
					for j := 0; j < int(metaBody.NamedChildCount()); j++ {
						metaStmt := metaBody.NamedChild(j)
						if metaStmt == nil {
							continue
						}
						if name, val := pyCheckAssignment(metaStmt, "db_table", src); name != "" {
							return val, "Meta.db_table", true
						}
						if pyAssignmentTargets(metaStmt, "db_table", src) {
							return "", "", true
						}
					}
				}
			}
		}
	}
	return "", "", false
}

// pyAssignmentTargets reports whether an assignment explicitly targets a table name.
func pyAssignmentTargets(stmt *sitter.Node, target string, src []byte) bool {
	if stmt == nil {
		return false
	}
	if stmt.Type() == "expression_statement" && stmt.NamedChildCount() > 0 {
		stmt = stmt.NamedChild(0)
	}
	if stmt.Type() != "assignment" {
		return false
	}
	left := stmt.ChildByFieldName("left")
	return left != nil && left.Type() == "identifier" && left.Content(src) == target
}

// pyCheckAssignment checks whether a statement assigns to the specified name.
func pyCheckAssignment(stmt *sitter.Node, want string, src []byte) (name, value string) {
	if stmt == nil {
		return "", ""
	}
	if stmt.Type() == "expression_statement" && stmt.NamedChildCount() > 0 {
		stmt = stmt.NamedChild(0)
	}
	if stmt.Type() != "assignment" {
		return "", ""
	}
	left := stmt.ChildByFieldName("left")
	if left == nil || left.Type() != "identifier" {
		return "", ""
	}
	leftName := left.Content(src)
	if leftName != want {
		return "", ""
	}
	right := stmt.ChildByFieldName("right")
	if right == nil {
		return "", ""
	}
	val := extractStringLiteral(right, src)
	if val == "" {
		return "", ""
	}
	return leftName, val
}

// extractStringLiteral extracts a string literal value from a node.
func extractStringLiteral(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	t := node.Type()
	if t == "string" || t == "concatenated_string" || t == "parenthesized_string" {
		text := node.Content(src)
		text = strings.TrimSpace(text)
		// Remove surrounding quotes.
		for _, q := range []string{`"""`, `'''`, `"`, `'`} {
			if strings.HasPrefix(text, q) && strings.HasSuffix(text, q) && len(text) > len(q)*2 {
				return text[len(q) : len(text)-len(q)]
			}
		}
	}
	return ""
}

// pyDefaultTableName generates a default table name from a class name using snake_case plus pluralization.
func pyDefaultTableName(className string) string {
	if className == "" {
		return ""
	}
	var b strings.Builder
	for i, r := range className {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteByte(byte(r - 'A' + 'a'))
		} else {
			b.WriteRune(r)
		}
	}
	name := b.String()
	// Simple pluralization.
	if strings.HasSuffix(name, "y") && len(name) > 1 {
		prev := name[len(name)-2]
		if prev != 'a' && prev != 'e' && prev != 'i' && prev != 'o' && prev != 'u' {
			return name[:len(name)-1] + "ies"
		}
	}
	if strings.HasSuffix(name, "s") || strings.HasSuffix(name, "x") || strings.HasSuffix(name, "z") ||
		strings.HasSuffix(name, "ch") || strings.HasSuffix(name, "sh") {
		return name + "es"
	}
	return name + "s"
}

// pyClassLooksLikeAbstractBase reports whether the class name is an ORM abstract base class.
func pyClassLooksLikeAbstractBase(name string) bool {
	bases := map[string]bool{
		"Base": true, "DeclarativeBase": true, "Model": true,
		"SQLModel": true, "AbstractBase": true,
	}
	return bases[name]
}

// pyTableNodeAlreadyEmitted checks whether the table node already exists.
func pyTableNodeAlreadyEmitted(result *basetypes.ExtractionResult, tableID string) bool {
	for _, n := range result.Nodes {
		if n.ID == tableID {
			return true
		}
	}
	return false
}

// pyAssignedReceiverType scans one lexical scope without entering nested callables.
func pyAssignedReceiverType(scope *sitter.Node, src []byte, name string, limit uint32) (string, bool) {
	typeName, bound := "", false
	var walk func(*sitter.Node)
	walk = func(current *sitter.Node) {
		if current == nil {
			return
		}
		if current != scope && (current.Type() == "function_definition" || current.Type() == "lambda" || current.Type() == "class_definition") {
			// Definitions bind their name in this scope without exposing their body bindings.
			declared := current.ChildByFieldName("name")
			if declared != nil && declared.Content(src) == name && (scope.Type() != "module" || current.EndByte() <= limit) {
				bound = true
				if current.EndByte() <= limit {
					typeName = ""
				}
			}
			return
		}
		if current.Type() == "assignment" {
			left := current.ChildByFieldName("left")
			if left != nil && left.Type() == "identifier" && strings.TrimSpace(left.Content(src)) == name {
				bound = true
				if current.EndByte() <= limit {
					typeName = pyAssignmentReceiverType(current, src)
				}
			}
		}
		for i := 0; i < int(current.NamedChildCount()); i++ {
			walk(current.NamedChild(i))
		}
	}
	walk(scope)
	return typeName, bound
}

// pyParameterReceiverType identifies direct parameters before considering outer bindings.
func pyParameterReceiverType(callable *sitter.Node, src []byte, name string) (string, bool) {
	parameters := callable.ChildByFieldName("parameters")
	if parameters == nil {
		return "", false
	}
	for i := 0; i < int(parameters.NamedChildCount()); i++ {
		parameter := parameters.NamedChild(i)
		if parameter == nil {
			continue
		}
		nameNode := parameter
		if parameter.Type() != "identifier" {
			nameNode = parameter.ChildByFieldName("name")
			if nameNode == nil {
				nameNode = parameter.NamedChild(0)
			}
		}
		if nameNode == nil || nameNode.Type() != "identifier" || strings.TrimSpace(nameNode.Content(src)) != name {
			continue
		}
		if annotation := parameter.ChildByFieldName("type"); annotation != nil {
			return normalizePyTypeName(annotation.Content(src)), true
		}
		return "", true
	}
	return "", false
}
