package c_lang

import (
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/languages/langutils/functions"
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
	facts          *basetypes.FlowFactBuilder
	fileIndex      *basetypes.FileFactIndex
}

func (h *CHandler) emitCDataflow(em *tsemitter.NodeEmitter, src []byte, mode cFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, fileIndex *basetypes.FileFactIndex, functionBodies *functions.FunctionBodyIndex) {
	filePath := em.FilePath
	if em.Root == nil {
		return
	}
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndexWithResolver(
			em.Root,
			buildFuncRanges(em.Result),
			cFindFunctionBody,
			"function_definition",
		)
	}
	q := getQDataflow()
	for _, ownerID := range functionBodies.Order {
		entry, ok := functionBodies.ByID[ownerID]
		if !ok || entry.Declaration == nil || entry.Body == nil {
			continue
		}
		if mode == cFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		walker := &cFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: entry.StartLine,
			filePath:       filePath,
			src:            src,
			scope:          newCFlowScope(),
			em:             em,
			emittedLocals:  map[string]struct{}{},
			emittedParams:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
			fileIndex:      fileIndex,
		}
		walker.seedCParams(entry.Declaration)
		// Use precompiled queries instead of manual AST traversal
		prequery.EachMatch(q, entry.Body, src, func(m prequery.QueryResult) {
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
	}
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
		// Find the param node that has been created by P0 emitCFunctionShapeSubGraph.
		var paramID string
		if w.fileIndex != nil {
			params := w.fileIndex.Params(w.ownerID, name)
			if len(params) > 0 && params[0] != nil {
				paramID = params[0].ID
			}
		}
		if paramID == "" {
			paramID = findCParamIDByEdges(w.em, name, w.ownerID)
		}
		// If the node created by P0 is not found, create it here (cover the bottom line)
		if paramID == "" {
			paramID = w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(p.StartPoint().Column), IsResolved: false})
			startLine := int(p.StartPoint().Row) + 1
			w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{
				ID: paramID, Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: startLine,
				EndLine: int(p.EndPoint().Row) + 1, Language: basetypes.LanguageC,
				StartCol: basetypes.SourceColumnFromTreeSitterColumn(p.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(p.EndPoint().Column),
			}))
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: paramID, To: basetypes.ToNodeFromID(w.ownerID),
				Kind: basetypes.EdgeParamOf, SourceFile: w.filePath, Line: startLine,
			}))
			if typeNode := p.ChildByFieldName("type"); typeNode != nil {
				ref := cDeclaredTypeRef(cParameterTypeText(p, w.src), typeNode.Content(w.src))
				declare.MustEmitDeclaredTypeEdge(w.em, declare.DeclaredTypeEdgeSpec{From: paramID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: w.filePath, SourceNode: typeNode, Line: startLine, Origin: basetypes.OriginASTInferred})
				emitCCompositeTypeReferences(paramID, ref, p, w.em, startLine)
			}
		}
		w.scope.bindings[name] = []string{paramID}
	}
}

// findCParamIDByEdges preserves the pre-index fallback for direct handler use.
func findCParamIDByEdges(em *tsemitter.NodeEmitter, name, ownerID string) string {
	if em == nil || em.Result == nil {
		return ""
	}
	for _, node := range em.Result.Nodes {
		if node == nil || node.Kind != basetypes.KindParam || node.Name != name || node.ID == "" {
			continue
		}
		for _, edge := range em.Result.Edges {
			if edge != nil && edge.Kind == basetypes.EdgeParamOf && edge.From == node.ID && edge.To == ownerID {
				return node.ID
			}
		}
	}
	return ""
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
