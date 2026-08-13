package c_lang

import (
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/c"
)

var (
	qDataflowOnce sync.Once
	qDataflow     *prequery.PreparedQuery
)

// getQDataflow returns the cached data flow query instance, delayed initialization
func getQDataflow() *prequery.PreparedQuery {
	qDataflowOnce.Do(func() {
		qDataflow = prequery.MustPreparedQuery(qCDataflow, c.GetLanguage())
	})
	return qDataflow
}

type cFlowScope struct {
	bindings map[string][]string
}

type cFlowMode uint8

const (
	cFlowFull cFlowMode = iota
	cFlowBase
	cFlowReturnsTo
)

func newCFlowScope() *cFlowScope {
	return &cFlowScope{bindings: map[string][]string{}}
}

type cFlowWalker struct {
	ownerID        string
	ownerStartLine int
	filePath       string
	src            []byte
	scope          *cFlowScope
	em             *tsemitter.NodeEmitter
	emittedLocals  map[string]struct{}
	emittedParams  map[string]struct{}
	mode           cFlowMode
	facts          *basetypes.FlowFactCache
}

func (h *CHandler) emitCDataflow(em *tsemitter.NodeEmitter, src []byte, mode cFlowMode, facts *basetypes.FlowFactCache, candidates map[string]bool) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	q := getQDataflow()
	walkCFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		if mode == cFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return
		}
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
			em:             em,
			emittedLocals:  map[string]struct{}{},
			emittedParams:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedCParams(fn)
		// Use precompiled queries instead of manual AST traversal
		prequery.EachMatch(q, body, src, func(m prequery.QueryResult) {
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
		// Find the param node that has been created by P0 emitCFunctionShapeSubGraph
		var paramID string
		for _, n := range w.em.Result.Nodes {
			if n.Kind == basetypes.KindParam && n.Name == name && string(n.ID) != "" {
				// Match by name+ownerID: check if the param_of edge points to the current owner
				for _, e := range w.em.Result.Edges {
					if e.Kind == basetypes.EdgeParamOf && e.From == n.ID && e.To == w.ownerID {
						paramID = n.ID
						break
					}
				}
				if paramID != "" {
					break
				}
			}
		}
		// If the node created by P0 is not found, create it here (cover the bottom line)
		if paramID == "" {
			paramID = basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, IsResolved: false}, w.em.Context)
			startLine := int(p.StartPoint().Row) + 1
			node := &basetypes.Node{
				ID: paramID, Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: startLine,
				EndLine: int(p.EndPoint().Row) + 1, Language: basetypes.LanguageC,
				StartCol: 0, EndCol: 0,
			}
			w.em.Result.AddNode(w.em.PrepareNode(node))
			edge := &basetypes.Edge{
				From: paramID, To: w.ownerID,
				Kind: basetypes.EdgeParamOf, SourceFile: w.filePath, Line: startLine,
			}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
			if typeNode := p.ChildByFieldName("type"); typeNode != nil {
				typeName := strings.TrimSpace(typeNode.Content(w.src))
				if typeName != "" {
					typeAsEdge := &basetypes.Edge{
						From:       paramID,
						To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: typeName, IsResolved: false}, w.em.Context),
						Kind:       basetypes.EdgeTypedAs,
						SourceFile: w.filePath,
						Line:       startLine,
						Origin:     basetypes.OriginASTInferred,
					}
					w.em.Result.AddEdge(w.em.PrepareEdge(typeAsEdge))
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
