package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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

func (h *PyHandler) resolveCallEdges(
	calls []pyDeferredCall, em *basetypes.NodeEmitter,
	imports map[string]string, tenv typeEnv,
) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := langutils.BuildFuncRanges(result)
	for _, c := range calls {
		callerID := langutils.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		switch {
		case c.isDynamic:
			h.resolveDynamicCall(callerID, c, filePath, result)
		case c.isAttr:
			h.resolveAttrCall(callerID, c, filePath, imports, tenv, result)
		default:
			h.resolvePlainCall(callerID, c, filePath, imports, result)
		}
	}
}

func (h *PyHandler) resolveDynamicCall(
	callerID string, c pyDeferredCall, filePath string,
	result *basetypes.ExtractionResult,
) {
	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: "*", Name: "*", ImportType: "", IsResolved: true}
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	edge.Meta = map[string]any{
		"dyn_shape":    "subscript",
		"dyn_key":      c.key,
		"dyn_receiver": c.receiver,
	}
	result.AddEdge(edge)
}

func (h *PyHandler) resolveAttrCall(
	callerID string, c pyDeferredCall, filePath string,
	imports map[string]string, tenv typeEnv,
	result *basetypes.ExtractionResult,
) {
	if importPath, ok := lookupPyImport(c.receiver, imports); ok {
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindMethod, Name: c.name, PkgName: importPath,
			Language: basetypes.LanguagePython, IsResolved: true,
		}
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
		edge.Source = basetypes.SourceImport
		edge.Origin = basetypes.OriginASTResolved
		h.stampPyReturnUsage(edge, c.expr, c.src)
		result.AddEdge(edge)
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Name: c.name,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	if recvType, ok := tenv[c.receiver]; ok {
		edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
	}
	chainType := langutils.ResolveChainType(c.receiver, tenv, result)
	if chainType != "" {
		if edge.Meta == nil {
			edge.Meta = map[string]any{}
		}
		edge.Meta[basetypes.MetaChainType] = chainType
	}
	h.stampPyReturnUsage(edge, c.expr, c.src)
	result.AddEdge(edge)
}

func (h *PyHandler) resolvePlainCall(
	callerID string, c pyDeferredCall, filePath string,
	imports map[string]string,
	result *basetypes.ExtractionResult,
) {
	if importPath, ok := lookupPyImport(c.name, imports); ok {
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindMethod, Name: c.name, PkgName: importPath,
			Language: basetypes.LanguagePython, IsResolved: true,
		}
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
		edge.Source = basetypes.SourceImport
		edge.Origin = basetypes.OriginASTResolved
		h.stampPyReturnUsage(edge, c.expr, c.src)
		result.AddEdge(edge)
		if c.name == "Depends" {
			h.emitFastAPIDependsEdge(callerID, c, filePath, result)
		}
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: c.name,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	h.stampPyReturnUsage(edge, c.expr, c.src)
	result.AddEdge(edge)
	if c.name == "Depends" {
		h.emitFastAPIDependsEdge(callerID, c, filePath, result)
	}
}

func (h *PyHandler) emitFastAPIDependsEdge(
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
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: arg,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	edge.Meta = map[string]any{basetypes.MetaVia: "fastapi.Depends"}
	result.AddEdge(edge)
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

func (h *PyHandler) stampPyReturnUsage(edge *basetypes.Edge, callNode *sitter.Node, src []byte) {
	if edge == nil || callNode == nil {
		return
	}
	usage := langutils.ClassifyReturnUsage(callNode, src, langutils.PyReturnUsageSpec)
	langutils.StampReturnUsage(edge, usage)
}

func (h *PyHandler) emitPyExtendsEdges(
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
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: parentName,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		edge := basetypes.MakeEdge(classID, toNode, basetypes.EdgeExtends, filePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTResolved
		result.AddEdge(edge)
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
		langutils.EmitAnnotationEdge(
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
		args = langutils.ExtractParenArgs(text[idx:])
	} else {
		name = text
	}
	return name, args
}

func (h *PyHandler) emitPyThrowsEdges(
	funcNode *sitter.Node, em *basetypes.NodeEmitter, callerID string, src []byte,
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
	seen map[string]bool, em *basetypes.NodeEmitter,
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
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeThrows, filePath, line)
			edge.Source = basetypes.SourceUnknown
			em.AddEdgeObj(edge)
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
