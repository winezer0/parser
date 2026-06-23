package c_lang

import (
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"
	prequery2 "github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/c"
)

var (
	qDataflowOnce sync.Once
	qDataflow     *prequery2.PreparedQuery
)

// getQDataflow 返回缓存的数据流查询实例，延迟初始化
func getQDataflow() *prequery2.PreparedQuery {
	qDataflowOnce.Do(func() {
		qDataflow = prequery2.MustPreparedQuery(qCDataflow, c.GetLanguage())
	})
	return qDataflow
}

type cFlowScope struct {
	bindings map[string][]string
}

func newCFlowScope() *cFlowScope {
	return &cFlowScope{bindings: map[string][]string{}}
}

type cFlowWalker struct {
	ownerID        string
	ownerStartLine int
	filePath       string
	src            []byte
	scope          *cFlowScope
	result         *basetypes.ExtractionResult
	emittedLocals  map[string]struct{}
	emittedParams  map[string]struct{}
}

func emitCDataflow(root *sitter.Node, filePath string, src []byte, result *basetypes.ExtractionResult) {
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	q := getQDataflow()
	walkCFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		body := cFindFunctionBody(fn)
		if body == nil {
			return
		}
		walker := &cFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			filePath:       filePath,
			src:            src,
			scope:          newCFlowScope(),
			result:         result,
			emittedLocals:  map[string]struct{}{},
			emittedParams:  map[string]struct{}{},
		}
		walker.seedCParams(fn)
		// 使用预编译查询替代手动 AST 遍历
		prequery2.EachMatch(q, body, src, func(m prequery2.QueryResult) {
			switch {
			case m.Captures["flow.decl"] != nil:
				walker.handleCDeclaration(m.Captures["flow.decl"].Node)
			case m.Captures["flow.assign"] != nil:
				walker.handleCAssignment(m.Captures["flow.assign"].Node)
			case m.Captures["flow.call"] != nil:
				walker.handleCCall(m.Captures["flow.call"].Node)
			case m.Captures["flow.ret"] != nil:
				walker.handleCReturn(m.Captures["flow.ret"].Node)
			}
		})
	})
}

func cFindFunctionBody(fn *sitter.Node) *sitter.Node {
	if fn == nil {
		return nil
	}
	body := fn.ChildByFieldName("body")
	if body != nil {
		return body
	}
	for i := 0; i < int(fn.NamedChildCount()); i++ {
		c := fn.NamedChild(i)
		if c != nil && c.Type() == "compound_statement" {
			return c
		}
	}
	return nil
}

func walkCFunctions(node *sitter.Node, ranges []funcRange, visit func(fn *sitter.Node, ownerID string, startLine int)) {
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "function_definition" {
			ownerID := findEnclosingFunc(ranges, int(n.StartPoint().Row)+1)
			if ownerID != "" {
				visit(n, ownerID, int(n.StartPoint().Row)+1)
			}
			return
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(node)
}

func (w *cFlowWalker) seedCParams(fn *sitter.Node) {
	paramList := cFindParameterList(fn)
	if paramList == nil {
		return
	}
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		p := paramList.NamedChild(i)
		if p == nil || p.Type() != "parameter_declaration" {
			continue
		}
		name := cExtractParamName(p, w.src)
		if name == "" || name == "void" {
			continue
		}
		// 查找已由 P0 emitCFunctionShapeSubGraph 创建的 param 节点
		var paramID string
		for _, n := range w.result.Nodes {
			if n.Kind == basetypes.KindParam && n.Name == name && string(n.ID) != "" {
				// 按 name+ownerID 匹配：检查 param_of 边是否指向当前 owner
				for _, e := range w.result.Edges {
					if e.Kind == basetypes.EdgeParamOf && string(e.From) == string(n.ID) && string(e.To) == w.ownerID {
						paramID = string(n.ID)
						break
					}
				}
				if paramID != "" {
					break
				}
			}
		}
		// 未找到 P0 创建的节点，则在此创建（兜底）
		if paramID == "" {
			paramID = string(basetypes.MakeToNodePARAM(w.ownerID, name, 0).ToNodeID())
			startLine := int(p.StartPoint().Row) + 1
			w.result.Nodes = append(w.result.Nodes, &basetypes.Node{
				ID: basetypes.NodeString(paramID), Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: startLine,
				EndLine: int(p.EndPoint().Row) + 1, Language: basetypes.LanguageC,
			})
			w.result.Edges = append(w.result.Edges, &basetypes.Edge{
				From: basetypes.NodeString(paramID), To: basetypes.NodeString(w.ownerID),
				Kind: basetypes.EdgeParamOf, SourceFile: w.filePath, Line: startLine,
			})
			if typeNode := p.ChildByFieldName("type"); typeNode != nil {
				typeName := strings.TrimSpace(typeNode.Content(w.src))
				if typeName != "" {
					w.result.Edges = append(w.result.Edges, &basetypes.Edge{
						From:       basetypes.NodeString(paramID),
						To:         basetypes.MakeToNodeUNRESOLVED(typeName).ToNodeID(),
						Kind:       basetypes.EdgeTypedAs,
						SourceFile: w.filePath,
						Line:       startLine,
						Origin:     basetypes.OriginASTInferred,
					})
				}
			}
		}
		w.scope.bindings[name] = []string{paramID}
	}
}

func cExtractParamName(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	decl := param.ChildByFieldName("declarator")
	if decl != nil {
		name := cExtractDeclaratorName(decl, src)
		if name != "" {
			return name
		}
	}
	for i := 0; i < int(param.NamedChildCount()); i++ {
		c := param.NamedChild(i)
		if c != nil && c.Type() == "identifier" {
			return strings.TrimSpace(c.Content(src))
		}
	}
	return ""
}
