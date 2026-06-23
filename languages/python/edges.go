package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

type pyDeferredCall struct {
	name      string
	receiver  string
	line      int
	isAttr    bool
	isDynamic bool
	key       string
	expr      *sitter.Node
	src       []byte
	argCount  *int
}

func resolveCallEdges(
	calls []pyDeferredCall, em *basetypes.NodeEmitter,
	imports map[string]string, tenv typeEnv,
) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := langutils2.BuildFuncRanges(result)
	for _, c := range calls {
		callerID := langutils2.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if c.isAttr {
			detectPyPubsubCall(c.expr, c.name, c.src, filePath, c.line, result, callerID, importPaths(imports))
		}
		switch {
		case c.isDynamic:
			resolveDynamicCall(callerID, c, filePath, result)
		case c.isAttr:
			resolveAttrCall(callerID, c, filePath, imports, tenv, result)
		default:
			resolvePlainCall(callerID, c, filePath, imports, result)
		}
	}
}

func resolveDynamicCall(
	callerID string, c pyDeferredCall, filePath string,
	result *basetypes.ExtractionResult,
) {
	toNode := basetypes.MakeToNodeIMPORT("*", "*", "")
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Origin = basetypes.OriginASTInferred
	edge.Meta = map[string]any{
		"dyn_shape":    "subscript",
		"dyn_key":      c.key,
		"dyn_receiver": c.receiver,
	}
	result.Edges = append(result.Edges, edge)
}

func resolveAttrCall(
	callerID string, c pyDeferredCall, filePath string,
	imports map[string]string, tenv typeEnv,
	result *basetypes.ExtractionResult,
) {
	if importPath, ok := lookupPyImport(c.receiver, imports); ok {
		toNode := basetypes.MakeToNodeMETH("", "", c.name, importPath)
		toNode.Name = c.name
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, c.line)
		edge.Origin = basetypes.OriginASTResolved
		stampPyReturnUsage(edge, c.expr, c.src)
		result.Edges = append(result.Edges, edge)
		return
	}
	toNode := basetypes.MakeToNodeMETH("", "", c.name, "")
	toNode.Name = c.name
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Origin = basetypes.OriginASTInferred
	if recvType, ok := tenv[c.receiver]; ok {
		edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
	}
	chainType := langutils2.ResolveChainType(c.receiver, tenv, result)
	if chainType != "" {
		if edge.Meta == nil {
			edge.Meta = map[string]any{}
		}
		edge.Meta[basetypes.MetaChainType] = chainType
	}
	stampPyReturnUsage(edge, c.expr, c.src)
	result.Edges = append(result.Edges, edge)
}

func resolvePlainCall(
	callerID string, c pyDeferredCall, filePath string,
	imports map[string]string,
	result *basetypes.ExtractionResult,
) {
	if importPath, ok := lookupPyImport(c.name, imports); ok {
		toNode := basetypes.MakeToNodeMETH("", "", c.name, importPath)
		toNode.Name = c.name
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, c.line)
		edge.Origin = basetypes.OriginASTResolved
		stampPyReturnUsage(edge, c.expr, c.src)
		result.Edges = append(result.Edges, edge)
		if c.name == "Depends" {
			emitFastAPIDependsEdge(callerID, c, filePath, result)
		}
		return
	}
	toNode := basetypes.MakeToNodeFUNC("", c.name, "")
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Origin = basetypes.OriginASTInferred
	stampPyReturnUsage(edge, c.expr, c.src)
	result.Edges = append(result.Edges, edge)
	if c.name == "Depends" {
		emitFastAPIDependsEdge(callerID, c, filePath, result)
	}
}

func emitFastAPIDependsEdge(
	callerID string, c pyDeferredCall, filePath string,
	result *basetypes.ExtractionResult,
) {
	if c.expr == nil {
		return
	}
	arg := pyFirstIdentifierArg(c.expr, c.src)
	if arg == "" {
		return
	}
	toNode := basetypes.MakeToNodeFUNC("", arg, "")
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Origin = basetypes.OriginASTInferred
	edge.Meta = map[string]any{"via": "fastapi.Depends"}
	result.Edges = append(result.Edges, edge)
}

func pyFirstIdentifierArg(callNode *sitter.Node, src []byte) string {
	if callNode == nil {
		return ""
	}
	argList := callNode.ChildByFieldName("arguments")
	if argList == nil {
		return ""
	}
	for i := 0; i < int(argList.NamedChildCount()); i++ {
		arg := argList.NamedChild(i)
		if arg == nil || arg.Type() == "keyword_argument" {
			continue
		}
		if arg.Type() == "identifier" {
			return arg.Content(src)
		}
		if arg.Type() == "attribute" {
			text := arg.Content(src)
			if idx := strings.LastIndexByte(text, '.'); idx >= 0 {
				return text[idx+1:]
			}
			return text
		}
		break
	}
	return ""
}

func stampPyReturnUsage(edge *basetypes.Edge, callNode *sitter.Node, src []byte) {
	if edge == nil || callNode == nil {
		return
	}
	usage := langutils2.ClassifyReturnUsage(callNode, src, langutils2.PyReturnUsageSpec)
	langutils2.StampReturnUsage(edge, usage)
}

func emitPyExtendsEdges(
	classNode *sitter.Node, src []byte, filePath, classID string,
	result *basetypes.ExtractionResult,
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
		toNode := basetypes.MakeToNodeTYPE("", parentName, "")
		edge := basetypes.MakeEdge(basetypes.NodeString(classID), toNode, basetypes.EdgeExtends, filePath, line)
		edge.Origin = basetypes.OriginASTResolved
		result.Edges = append(result.Edges, edge)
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

func emitPyAnnotationEdges(
	defNode *sitter.Node, fromID, filePath string, line int,
	src []byte, result *basetypes.ExtractionResult,
	seen map[string]bool,
) {
	decorators := pyCollectDecorators(defNode)
	for _, dec := range decorators {
		name, args := pyDecoratorNameAndArgs(dec, src)
		if name == "" {
			continue
		}
		langutils2.EmitAnnotationEdge(
			fromID, basetypes.LanguagePython, name, args,
			filePath, line, result, seen,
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
		args = langutils2.ExtractParenArgs(text[idx:])
	} else {
		name = text
	}
	return name, args
}

func emitPyThrowsEdges(
	funcNode *sitter.Node, em *basetypes.NodeEmitter, callerID string, src []byte,
) {
	filePath := em.FilePath
	result := em.Result
	body := funcNode.ChildByFieldName("body")
	if body == nil {
		return
	}
	seen := map[string]bool{}
	pyWalkRaises(body, src, filePath, callerID, seen, result)
}

func pyWalkRaises(
	node *sitter.Node, src []byte, filePath, callerID string,
	seen map[string]bool, result *basetypes.ExtractionResult,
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
			toNode := basetypes.MakeToNodeTYPE("", excName, "")
			result.Edges = append(result.Edges, basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeThrows, filePath, line))
		}
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		pyWalkRaises(node.NamedChild(i), src, filePath, callerID, seen, result)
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
				return fn.Content(src)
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

// importPaths 将 imports map 转换为路径切片
func importPaths(imports map[string]string) []string {
	out := make([]string, 0, len(imports))
	for _, path := range imports {
		out = append(out, path)
	}
	return out
}
