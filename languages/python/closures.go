package python

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyClosureNodes 遍历函数体检测 lambda 和内部函数定义为闭包节点
func emitPyClosureNodes(ownerID string, ownerStartLine int, body *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	if body == nil {
		return
	}
	idx := 0
	walkPyNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda" && n.Type() != "function_definition" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		offset := startLine
		if ownerStartLine > 0 {
			offset = startLine - ownerStartLine + 1
		}
		closureID := string(ownerID) + "#closure@+" + strconv.Itoa(offset)
		if idx > 0 {
			closureID += "#" + strconv.Itoa(idx)
		}
		idx++
		result.Nodes = append(result.Nodes, &basetypes.Node{
			ID:        basetypes.NodeString(closureID),
			Kind:      basetypes.KindClosure,
			Name:      "closure@" + strconv.Itoa(startLine),
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(n.EndPoint().Row) + 1,
			Language:  basetypes.LanguagePython,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
		})
		result.Edges = append(result.Edges, &basetypes.Edge{
			From:       basetypes.NodeString(closureID),
			To:         basetypes.NodeString(ownerID),
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		})
		emitPyClosureCaptures(closureID, n, src, filePath, startLine, result)
		// 不进入嵌套函数子节点，避免重复检测
		return n.Type() == "lambda"
	})
}

// pyFuncBody 从结果节点查找函数体 AST 节点
func pyFuncBody(n *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	var findDecl func(*sitter.Node) *sitter.Node
	findDecl = func(node *sitter.Node) *sitter.Node {
		if node == nil {
			return nil
		}
		startLine := int(node.StartPoint().Row) + 1
		endLine := int(node.EndPoint().Row) + 1
		if startLine == n.StartLine && endLine == n.EndLine {
			if body := node.ChildByFieldName("body"); body != nil {
				return body
			}
			return nil
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if found := findDecl(node.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	return findDecl(root)
}

// emitPyClosureCaptures 检测嵌套函数/lambda 中捕获的外部变量，生成 EdgeCaptures 边
func emitPyClosureCaptures(
	ownerID string, funcNode *sitter.Node, src []byte,
	filePath string, line int,
	result *basetypes.ExtractionResult,
) {
	body := funcNode.ChildByFieldName("body")
	if body == nil {
		return
	}
	// 收集函数参数名
	params := collectPyParamNames(funcNode, src)
	// 收集函数体中赋值的局部变量名
	locals := collectPyLocalAssigns(body, src)
	// 合并排除列表
	excluded := make(map[string]bool)
	for _, p := range params {
		excluded[p] = true
	}
	for _, l := range locals {
		excluded[l] = true
	}
	// 遍历函数体收集外部引用
	captured := collectPyCapturedVars(body, src, excluded)
	for _, varName := range captured {
		edge := basetypes.MakeEdge(basetypes.NodeString(ownerID), basetypes.MakeToNodeTYPE("", varName, ""), basetypes.EdgeCaptures, filePath, line)
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = map[string]any{basetypes.MetaCapturedVar: varName}
		result.Edges = append(result.Edges, edge)
	}
}

// collectPyParamNames 收集函数参数名
func collectPyParamNames(funcNode *sitter.Node, src []byte) []string {
	params := funcNode.ChildByFieldName("parameters")
	if params == nil {
		return nil
	}
	var names []string
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil {
			continue
		}
		name := extractPyParamName(param, src)
		if name != "" && name != "self" && name != "cls" {
			names = append(names, name)
		}
	}
	return names
}

// collectPyLocalAssigns 收集函数体中赋值的局部变量名
func collectPyLocalAssigns(body *sitter.Node, src []byte) []string {
	locals := make(map[string]bool)
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		t := n.Type()
		// 跳过嵌套函数/类
		if t == "function_definition" || t == "class_definition" || t == "lambda" {
			return
		}
		if t == "assignment" {
			left := n.ChildByFieldName("left")
			if left != nil && left.Type() == "identifier" {
				locals[left.Content(src)] = true
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	result := make([]string, 0, len(locals))
	for name := range locals {
		result = append(result, name)
	}
	return result
}

// collectPyCapturedVars 收集函数体中引用的外部变量
func collectPyCapturedVars(body *sitter.Node, src []byte, excluded map[string]bool) []string {
	captured := make(map[string]bool)
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		t := n.Type()
		// 跳过嵌套函数/类/lambda
		if t == "function_definition" || t == "class_definition" || t == "lambda" {
			return
		}
		if t == "identifier" {
			name := n.Content(src)
			if name == "" || name == "self" || name == "cls" || name == "_" ||
				excluded[name] || isPythonBuiltin(name) || captured[name] {
				return
			}
			// 跳过作为调用目标的标识符：VulnChild()、func_name()
			if parent := n.Parent(); parent != nil {
				if parent.Type() == "call" {
					if fn := parent.ChildByFieldName("function"); fn != nil && fn.Equal(n) {
						return
					}
				}
				// 跳过属性访问中的方法名：child.run 中的 run
				if parent.Type() == "attribute" {
					if attr := parent.ChildByFieldName("attribute"); attr != nil && attr.Equal(n) {
						return
					}
				}
			}
			captured[name] = true
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	result := make([]string, 0, len(captured))
	for name := range captured {
		result = append(result, name)
	}
	return result
}
