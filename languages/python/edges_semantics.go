package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/annotations"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// pyScopedCallTypes resolves chain roots in their lexical scope before consulting return types.
func pyScopedCallTypes(call pyDeferredCall, tenv typeEnv, result *basetypes.ExtractionResult) (string, string) {
	root := call.expr
	if root != nil {
		root = root.ChildByFieldName("function")
	}
	if root != nil {
		root = root.ChildByFieldName("object")
	}
	for root != nil {
		switch root.Type() {
		case "attribute":
			root = root.ChildByFieldName("object")
		case "call":
			callee := root.ChildByFieldName("function")
			if callee != nil && callee.Type() == "identifier" {
				factoryType := pyVisibleFactoryReturn(root, call.src, result)
				if factoryType == "" {
					return "", ""
				}
				return "", pyUniqueChainType(call.receiver, typeEnv{callee.Content(call.src): factoryType}, result)
			}
			if callee == nil || callee.Type() != "attribute" {
				root = nil
			} else {
				root = callee
			}
		case "identifier":
			name := root.Content(call.src)
			if localType, scoped := pyLocalReceiverTypeAt(root, call.src, name, result.LexicalIndex); scoped {
				if localType == "" {
					return "", ""
				}
				receiverType := ""
				if name == call.receiver {
					receiverType = localType
				}
				return receiverType, pyUniqueChainType(call.receiver, typeEnv{name: localType}, result)
			}
			root = nil
		default:
			root = nil
		}
	}
	return tenv[call.receiver], pyUniqueChainType(call.receiver, tenv, result)
}

// pyUniqueChainType preserves declarations but excludes repeated methods from chain inference.
func pyUniqueChainType(receiver string, tenv typeEnv, result *basetypes.ExtractionResult) string {
	counts := map[[2]string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod {
			owner, _ := node.Meta[basetypes.MetaReceiver].(string)
			counts[[2]string{owner, node.Name}]++
		}
	}
	facts := &basetypes.ExtractionResult{}
	for _, node := range result.Nodes {
		owner, _ := node.Meta[basetypes.MetaReceiver].(string)
		if node.Kind == basetypes.KindMethod && counts[[2]string{owner, node.Name}] > 1 {
			continue
		}
		facts.Nodes = append(facts.Nodes, node)
	}
	return callsutils.ResolveChainType(receiver, tenv, facts)
}

// pyVisibleFactoryReturn requires a unique lexical definition before using its emitted return annotation.
func pyVisibleFactoryReturn(call *sitter.Node, src []byte, result *basetypes.ExtractionResult) string {
	name := call.ChildByFieldName("function").Content(src)
	selected := pyLexicalAt(call, name, result.LexicalIndex)
	if selected.State != basetypes.LexicalBound || selected.Binding.Kind != basetypes.LexicalFunction {
		return ""
	}
	root := call
	for root.Parent() != nil {
		root = root.Parent()
	}
	declaration := pyDeclarationNode(root, selected.Binding.Declaration)
	if declaration == nil || declaration.Parent() == nil || declaration.Parent().Type() != "function_definition" {
		return ""
	}
	definition := declaration.Parent()
	if definition.Parent() != nil && definition.Parent().Type() == "decorated_definition" {
		return ""
	}
	return pyFactoryNodeReturn(definition, result)
}

// pyFactoryNodeReturn reads existing metadata only from the exact selected definition.
func pyFactoryNodeReturn(definition *sitter.Node, result *basetypes.ExtractionResult) string {
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction || node.StartLine != basetypes.SourceLineFromTreeSitterRow(definition.StartPoint().Row) || node.StartCol != basetypes.SourceColumnFromTreeSitterColumn(definition.StartPoint().Column) {
			continue
		}
		returnType, _ := node.Meta[basetypes.MetaReturnType].(string)
		return returnType
	}
	return ""
}

func (h *PyHandler) emitPyExtendsEdges(
	classNode *sitter.Node, src []byte, filePath, classID string,
	result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter,
) {
	superclasses := classNode.ChildByFieldName("superclasses")
	if superclasses == nil {
		for i := 0; i < int(classNode.ChildCount()); i++ {
			child := classNode.Child(i)
			if child != nil && child.Type() == "argument_list" {
				superclasses = child
				break
			}
		}
	}
	if superclasses == nil {
		return
	}
	for i := 0; i < int(superclasses.NamedChildCount()); i++ {
		child := superclasses.NamedChild(i)
		if child == nil {
			continue
		}
		parentName := extractSuperclassName(child, src)
		if parentName == "" {
			continue
		}
		line := int(classNode.StartPoint().Row) + 1
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: parentName,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: classID, To: toNode, Kind: basetypes.EdgeExtends, Line: line,
			Origin: basetypes.OriginASTResolved, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
		}))
	}
}

func extractSuperclassName(child *sitter.Node, src []byte) string {
	switch child.Type() {
	case "identifier":
		return child.Content(src)
	case basetypes.MetaAttribute:
		text := child.Content(src)
		if idx := strings.LastIndex(text, "."); idx >= 0 {
			return text[idx+1:]
		}
		return text
	case "call":
		fn := child.ChildByFieldName("function")
		if fn != nil {
			return extractSuperclassName(fn, src)
		}
	case "subscript":
		value := child.ChildByFieldName("value")
		if value != nil {
			return extractSuperclassName(value, src)
		}
	}
	return ""
}

func (h *PyHandler) emitPyAnnotationEdges(
	defNode *sitter.Node, fromID string, line int,
	src []byte, em *tsemitter.NodeEmitter,
	seen map[string]bool,
) {
	decorators := pyCollectDecorators(defNode)
	for _, dec := range decorators {
		name, args := pyDecoratorNameAndArgs(dec, src)
		if name == "" {
			continue
		}
		annotations.EmitAnnotationEdge(
			fromID, basetypes.LanguagePython, name, args,
			line, em, seen,
		)
	}
}

func pyCollectDecorators(defNode *sitter.Node) []*sitter.Node {
	parent := defNode.Parent()
	if parent == nil || parent.Type() != "decorated_definition" {
		return nil
	}
	var decorators []*sitter.Node
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		child := parent.NamedChild(i)
		if child != nil && child.Type() == "decorator" {
			decorators = append(decorators, child)
		}
	}
	return decorators
}

func pyDecoratorNameAndArgs(dec *sitter.Node, src []byte) (name, args string) {
	if dec == nil {
		return "", ""
	}
	text := dec.Content(src)
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "@")
	if idx := strings.IndexByte(text, '('); idx >= 0 {
		name = strings.TrimSpace(text[:idx])
		args = annotations.ExtractParenArgs(text[idx:])
	} else {
		name = text
	}
	return name, args
}

func (h *PyHandler) emitPyThrowsEdges(
	funcNode *sitter.Node, em *tsemitter.NodeEmitter, callerID string, src []byte,
) {
	filePath := em.FilePath
	body := funcNode.ChildByFieldName("body")
	if body == nil {
		return
	}
	seen := map[string]bool{}
	pyWalkRaises(body, src, filePath, callerID, seen, em)
}

func pyWalkRaises(
	node *sitter.Node, src []byte, filePath, callerID string,
	seen map[string]bool, em *tsemitter.NodeEmitter,
) {
	if node == nil {
		return
	}
	t := node.Type()
	if t == "function_definition" || t == "class_definition" || t == "lambda" || t == "decorated_definition" {
		return
	}
	if t == "raise_statement" {
		excName := pyRaiseExceptionName(node, src)
		if excName != "" && !seen[excName] {
			seen[excName] = true
			line := int(node.StartPoint().Row) + 1
			toNode := basetypes.ToNode{
				NodeKind: basetypes.KindType, Name: excName,
				Language: basetypes.LanguagePython, IsResolved: false,
			}
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeThrows, Line: line, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

			em.Result.AddEdge(edge)
		}
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		pyWalkRaises(node.NamedChild(i), src, filePath, callerID, seen, em)
	}
}

func pyRaiseExceptionName(raise *sitter.Node, src []byte) string {
	if raise == nil {
		return ""
	}
	for i := 0; i < int(raise.NamedChildCount()); i++ {
		child := raise.NamedChild(i)
		if child == nil {
			continue
		}
		ct := child.Type()
		if ct == "from_clause" {
			continue
		}
		switch ct {
		case "identifier":
			return child.Content(src)
		case basetypes.MetaAttribute:
			text := child.Content(src)
			if idx := strings.LastIndex(text, "."); idx >= 0 {
				return text[idx+1:]
			}
			return text
		case "call":
			fn := child.ChildByFieldName("function")
			if fn != nil {
				return extractSuperclassName(fn, src)
			}
		}
	}
	return ""
}

func isExternalPyImport(path string) bool {
	parts := strings.Split(path, ".")
	base := parts[0]
	pythonStdlib := map[string]bool{
		"os": true, "sys": true, "io": true, "re": true, "json": true,
		"math": true, "random": true, "time": true, "datetime": true,
		"collections": true, "itertools": true, "functools": true,
		"typing": true, "asyncio": true, "logging": true, "pathlib": true,
		"subprocess": true, "threading": true, "multiprocessing": true,
		"abc": true, basetypes.MetaEnum: true, "dataclasses": true, "contextlib": true,
		"copy": true, "tempfile": true, "shutil": true, "string": true,
		"struct": true, "hashlib": true, "unittest": true, "ast": true,
		"types": true, "warnings": true, "weakref": true, "inspect": true,
		"operator": true, "textwrap": true, "difflib": true, "fnmatch": true,
		"glob": true, "csv": true, "configparser": true, "argparse": true,
		"socket": true, "http": true, "urllib": true, "email": true,
		"xml": true, "html": true, "sqlite3": true, "dbm": true,
		"pickle": true, "shelve": true, "marshal": true, "base64": true,
		"binascii": true, "codecs": true, "unicodedata": true,
	}
	return !pythonStdlib[base]
}

// importPaths converts the imports map into a path slice.

func importPaths(imports map[string]string) []string {
	out := make([]string, 0, len(imports))
	for _, path := range imports {
		out = append(out, path)
	}
	return out
}
