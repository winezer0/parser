package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// typeEnv 类型环境
type typeEnv = map[string]string

// normalizePyTypeName 规范化 Python 类型名称，过滤内置类型
func normalizePyTypeName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if i := strings.Index(s, "["); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimPrefix(s, "*")
	if i := strings.LastIndex(s, "."); i >= 0 {
		s = s[i+1:]
	}
	s = strings.TrimSpace(s)
	// 过滤 Python 内置类型
	if isPythonBuiltin(s) {
		return ""
	}
	return s
}

// isPythonBuiltin 判断名称是否为 Python 内置类型或函数
func isPythonBuiltin(name string) bool {
	builtins := map[string]bool{
		"": true, "None": true, "Any": true, "Never": true,
		"object": true, "str": true, "int": true, "float": true,
		"bool": true, "bytes": true, "bytearray": true, "complex": true,
		"list": true, "dict": true, "set": true, "tuple": true,
		"frozenset": true, basetypes.MetaType: true, "Exception": true,
		"BaseException": true, "ValueError": true, "TypeError": true,
		"KeyError": true, "IndexError": true, "RuntimeError": true,
		"OSError": true, "IOError": true, "StopIteration": true,
		"print": true, "len": true, "range": true, "enumerate": true,
		"zip": true, "map": true, "filter": true, "sorted": true,
		"reversed": true, "any": true, "all": true, "min": true,
		"max": true, "sum": true, "abs": true, "round": true,
		"input": true, "open": true, "isinstance": true, "issubclass": true,
		"hasattr": true, "getattr": true, "setattr": true, "delattr": true,
		"super": true, "property": true, "staticmethod": true, "classmethod": true,
		"id": true, "hash": true, "repr": true,
		"next": true, "iter": true, "callable": true, "chr": true, "ord": true,
		"hex": true, "oct": true, "bin": true, "ascii": true, "format": true,
		"vars": true, "dir": true, "globals": true, "locals": true,
		"exec": true, "eval": true, "compile": true, "breakpoint": true,
		"__import__": true, "memoryview": true,
	}
	return builtins[name]
}

// detectPythonORMModel 检测 ORM 模型类并生成 EdgeModelsTable 边
func (h *PyHandler) detectPythonORMModel(
	classNode *sitter.Node, src []byte, filePath, classID string,
	result *basetypes.ExtractionResult, pc *basetypes.ParserContext,
) {
	className := pyClassName(classNode, src)
	// 抽象基类过滤：Base/DeclarativeBase/Model 不生成表节点
	if pyClassLooksLikeAbstractBase(className) {
		return
	}
	bases := pyClassBaseNames(classNode, src)
	if !pyClassLooksLikeORM(bases) {
		return
	}
	tableName, derivation := pyClassExplicitTableName(classNode, src)
	if tableName == "" {
		tableName = pyDefaultTableName(className)
		derivation = "convention"
	}
	if tableName == "" {
		return
	}
	tableID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindTable, Name: tableName, PkgName: "orm", IsResolved: true}, pc)
	// 表节点去重
	if pyTableNodeAlreadyEmitted(result, tableID) {
		return
	}
	node := &basetypes.Node{
		ID: tableID, Kind: basetypes.KindTable, Name: tableName,
		FilePath: filePath, StartLine: int(classNode.StartPoint().Row) + 1,
		EndLine:  int(classNode.EndPoint().Row) + 1,
		Language: basetypes.LanguagePython,
		Meta: map[string]any{
			basetypes.MetaDialect: "orm", basetypes.MetaSchema: "", basetypes.MetaSource: "python-orm",
		},
	}
	result.AddNode(node)
	flavor := pyORMFlavor(bases)
	line := int(classNode.StartPoint().Row) + 1
	edge := &basetypes.Edge{
		From: classID, To: tableID,
		Kind: basetypes.EdgeModelsTable, SourceFile: filePath, Line: line,
		Origin: basetypes.OriginASTInferred,
		Meta: map[string]any{
			basetypes.MetaORM:        flavor,
			basetypes.MetaBinding:    "subclass",
			basetypes.MetaTableName:  tableName,
			basetypes.MetaDerivation: derivation,
		},
	}
	result.AddEdge(edge)
}

// pyClassBaseNames 提取类的父类名称列表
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
		// 去除泛型参数
		if idx := strings.IndexByte(name, '['); idx > 0 {
			name = name[:idx]
		}
		// 去除调用参数
		if idx := strings.IndexByte(name, '('); idx > 0 {
			name = name[:idx]
		}
		bases = append(bases, name)
	}
	return bases
}

// pyClassLooksLikeORM 判断父类列表是否包含 ORM 基类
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

// pyORMFlavor 判断 ORM 框架类型
func pyORMFlavor(bases []string) string {
	for _, b := range bases {
		if b == "models.Model" || b == "Model" {
			return "django"
		}
	}
	return "sqlalchemy"
}

// pyClassExplicitTableName 从类体中提取显式表名
func pyClassExplicitTableName(classNode *sitter.Node, src []byte) (tableName, derivation string) {
	body := classNode.ChildByFieldName("body")
	if body == nil {
		return "", ""
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		stmt := body.NamedChild(i)
		if stmt == nil {
			continue
		}
		// 检查 __tablename__ = "..."
		if name, val := pyCheckAssignment(stmt, "__tablename__", src); name != "" {
			return val, "__tablename__"
		}
		// 检查 class Meta: db_table = "..."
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
							return val, "Meta.db_table"
						}
					}
				}
			}
		}
	}
	return "", ""
}

// pyCheckAssignment 检查语句是否为指定名称的赋值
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

// extractStringLiteral 从节点中提取字符串字面量值
func extractStringLiteral(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	t := node.Type()
	if t == "string" || t == "concatenated_string" || t == "parenthesized_string" {
		text := node.Content(src)
		text = strings.TrimSpace(text)
		// 去除引号
		for _, q := range []string{`"""`, `'''`, `"`, `'`} {
			if strings.HasPrefix(text, q) && strings.HasSuffix(text, q) && len(text) > len(q)*2 {
				return text[len(q) : len(text)-len(q)]
			}
		}
	}
	return ""
}

// pyDefaultTableName 根据类名生成默认表名（snake_case + 复数）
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
	// 简单复数化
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

// pyClassLooksLikeAbstractBase 判断类名是否为 ORM 抽象基类
func pyClassLooksLikeAbstractBase(name string) bool {
	bases := map[string]bool{
		"Base": true, "DeclarativeBase": true, "Model": true,
		"SQLModel": true, "AbstractBase": true,
	}
	return bases[name]
}

// pyTableNodeAlreadyEmitted 检查表节点是否已存在
func pyTableNodeAlreadyEmitted(result *basetypes.ExtractionResult, tableID string) bool {
	for _, n := range result.Nodes {
		if n.ID == tableID {
			return true
		}
	}
	return false
}
