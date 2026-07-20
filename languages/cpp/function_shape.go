package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCppFunctionShapeSubGraph 鍙戝皠 C++ 鍑芥暟绛惧悕鐨勫瓙鍥捐妭鐐瑰拰杈癸細
//   - KindParam 鑺傜偣 + EdgeParamOf + EdgeTypedAs锛堝舰鍙傦級
//   - EdgeReturns锛堣繑鍥炲€肩被鍨嬶級
//
// 涓?stampCppFunctionShape锛堝厓鏁版嵁濉厖锛夌嫭绔嬭繍琛岋紝浜掍笉骞叉壈
func (h *CppHandler) emitCppFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if declNode == nil {
		return
	}
	declarator := declNode.ChildByFieldName("declarator")
	if declarator == nil {
		return
	}
	paramList := cppFindParametersNode(declarator)
	if paramList == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		p := paramList.NamedChild(i)
		if p == nil || p.Type() != "parameter_declaration" {
			continue
		}
		if cppParameterIsVoid(p, src) {
			continue
		}
		name := cppParameterName(p, src)
		if name == "" {
			continue
		}
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: filePath, StartLine: declLine, IsResolved: false}, pc)
		startLine := int(p.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			ID:        paramID,
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(p.EndPoint().Row) + 1,
			Language:  basetypes.LanguageCpp,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
			StartCol:  int(p.StartPoint().Column), EndCol: int(p.EndPoint().Column),
		}
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       paramID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(edge)
		// 鎻愬彇鍙傛暟绫诲瀷澹版槑骞跺彂灏?typed_as 杈?
		if typeNode := p.ChildByFieldName("type"); typeNode != nil {
			typeName := cppNormalizeTypeName(typeNode.Content(src))
			if typeName != "" {
				typedAsEdge := &basetypes.Edge{
					From:       paramID,
					To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, IsResolved: false}, pc),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       startLine,
					Origin:     basetypes.OriginASTInferred,
				}
				result.AddEdge(typedAsEdge)
			}
		}
		pos++
	}
	// 鍙戝皠杩斿洖绫诲瀷杈?
	if ret := cppReturnType(declNode, src); ret != "" {
		edgeReturns := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: cppNormalizeTypeName(ret), IsResolved: false}, pc),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       declLine,
			Origin:     basetypes.OriginASTInferred,
		}
		result.AddEdge(edgeReturns)
	}
}

// stampCppFunctionShape 鎻愬彇鍑芥暟绛惧悕缁撴瀯骞跺啓鍏?meta銆?// 鍐欏叆瀛楁锛歁etaParams锛堝弬鏁板悕鍒楄〃锛夈€丮etaReturnType锛堣繑鍥炵被鍨嬪瓧绗︿覆锛?
func stampCppFunctionShape(node *sitter.Node, src []byte, meta map[string]any) {
	if node == nil || meta == nil {
		return
	}
	if params := cppParameterNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	if ret := cppReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

// cppCallableArgCount 缁熻鍑芥暟澹版槑涓殑褰㈠弬涓暟
func cppCallableArgCount(node *sitter.Node, src []byte) *int {
	paramsNode := cppFindParametersNode(node.ChildByFieldName("declarator"))
	if paramsNode == nil {
		return nil
	}
	count := 0
	for index := 0; index < int(paramsNode.NamedChildCount()); index++ {
		param := paramsNode.NamedChild(index)
		if param == nil || param.Type() != "parameter_declaration" {
			continue
		}
		if cppParameterIsVoid(param, src) {
			continue
		}
		count++
	}
	return &count
}

// cppCallArgCount 鑾峰彇璋冪敤琛ㄨ揪寮忕殑瀹炲弬涓暟
func cppCallArgCount(node *sitter.Node) *int {
	count := cppCallArity(node)
	if count < 0 {
		return nil
	}
	return &count
}

// cppParameterNames 鎻愬彇鍑芥暟澹版槑鐨勫弬鏁板悕鍒楄〃锛堟棤鍚嶅弬鏁扮敤绌哄瓧绗︿覆鍗犱綅锛?
func cppParameterNames(node *sitter.Node, src []byte) []string {
	declarator := node.ChildByFieldName("declarator")
	if declarator == nil {
		return nil
	}
	paramsNode := cppFindParametersNode(declarator)
	if paramsNode == nil {
		return nil
	}
	params := make([]string, 0, int(paramsNode.NamedChildCount()))
	for index := 0; index < int(paramsNode.NamedChildCount()); index++ {
		param := paramsNode.NamedChild(index)
		if param == nil || param.Type() != "parameter_declaration" {
			continue
		}
		if cppParameterIsVoid(param, src) {
			continue
		}
		name := cppParameterName(param, src)
		if name != "" {
			params = append(params, name)
			continue
		}
		params = append(params, "")
	}
	return params
}

// cppParameterIsVoid 鍒ゆ柇鍙傛暟澹版槑鏄惁涓?void锛圕 椋庢牸绌哄弬鏁帮級
func cppParameterIsVoid(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		if typeNode.Type() == "primitive_type" {
			return strings.TrimSpace(typeNode.Content(src)) == "void"
		}
		return false
	}
	return node.NamedChildCount() == 1 && node.NamedChild(0) != nil &&
		node.NamedChild(0).Type() == "primitive_type" &&
		strings.TrimSpace(node.NamedChild(0).Content(src)) == "void"
}

// cppFindParametersNode 閫掑綊鏌ユ壘 parameter_list 鑺傜偣
func cppFindParametersNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "parameter_list" {
		return node
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if found := cppFindParametersNode(child); found != nil {
			return found
		}
	}
	return nil
}

// cppParameterName 鎻愬彇鍗曚釜鍙傛暟鐨勫悕绉帮紝浼樺厛浣跨敤 declarator 瀛愯妭鐐?
func cppParameterName(node *sitter.Node, src []byte) string {
	declarator := node.ChildByFieldName("declarator")
	if declarator != nil {
		if name := cppExtractDeclaratorName(declarator, src); name != "" {
			return name
		}
	}
	text := strings.TrimSpace(node.Content(src))
	if text == "" {
		return ""
	}
	if idx := strings.Index(text, "="); idx >= 0 {
		text = text[:idx]
	}
	text = strings.TrimSpace(text)
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return ""
	}
	// 鍙栨渶鍚庝竴涓瓧娈典綔涓哄弬鏁板悕
	name := parts[len(parts)-1]
	name = strings.TrimLeft(name, "*&")
	if name == "" {
		return ""
	}
	// 鎺掗櫎 C++ 鍏抽敭瀛楀拰绫诲瀷鍚?
	if name == "const" || name == "volatile" || name == "auto" {
		return ""
	}
	return strings.TrimSpace(name)
}

// cppExtractDeclaratorName 浠?declarator 瀛愭爲涓彁鍙栧弬鏁板悕
func cppExtractDeclaratorName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier", "field_identifier":
		return strings.TrimSpace(node.Content(src))
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if name := cppExtractDeclaratorName(child, src); name != "" {
			return name
		}
	}
	return ""
}

// cppReturnType 鎻愬彇鍑芥暟澹版槑鐨勮繑鍥炵被鍨嬪瓧绗︿覆
func cppReturnType(node *sitter.Node, src []byte) string {
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	text := strings.TrimSpace(typeNode.Content(src))
	if text == "" {
		return ""
	}
	parts := strings.Fields(text)
	var filtered []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		filtered = append(filtered, p)
	}
	return strings.Join(filtered, " ")
}

// cppQualifiedReceiverName 浠?qualified_identifier 涓彁鍙栨帴鏀惰€呯被鍨嬪悕
func cppQualifiedReceiverName(node *sitter.Node, src []byte) string {
	declarator := node.ChildByFieldName("declarator")
	if declarator == nil {
		return ""
	}
	qualified := cppFindQualifiedIdentifier(declarator)
	if qualified == nil {
		return ""
	}
	scope := qualified.ChildByFieldName("scope")
	if scope != nil {
		return strings.TrimSpace(scope.Content(src))
	}
	text := strings.TrimSpace(qualified.Content(src))
	name := qualified.ChildByFieldName("name")
	if name == nil {
		return ""
	}
	suffix := "::" + strings.TrimSpace(name.Content(src))
	if strings.HasSuffix(text, suffix) {
		return strings.TrimSpace(strings.TrimSuffix(text, suffix))
	}
	return ""
}

// cppFindQualifiedIdentifier 閫掑綊鏌ユ壘 qualified_identifier 鑺傜偣
func cppFindQualifiedIdentifier(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "qualified_identifier" {
		return node
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if found := cppFindQualifiedIdentifier(child); found != nil {
			return found
		}
	}
	return nil
}
