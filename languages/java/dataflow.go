package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type javaFieldInfo struct {
	id        string
	fieldType string
}

type javaFieldInfoIndex map[string]javaFieldInfo

type javaFlowScope struct {
	bindings map[string][]string
	types    map[string]string
}

type javaFlowMode uint8

const (
	javaFlowFull javaFlowMode = iota
	javaFlowBase
	javaFlowReturnsTo
)

func newJavaFlowScope() *javaFlowScope {
	return &javaFlowScope{
		bindings: map[string][]string{},
		types:    map[string]string{},
	}
}

type javaFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *javaFlowScope
	em             *tsemitter.NodeEmitter
	fieldIndex     javaFieldInfoIndex
	emittedLocals  map[string]struct{}
	seenNodes      map[uintptr]struct{}
	mode           javaFlowMode
	facts          *basetypes.FlowFactCache
}

func (h *JavaHandler) emitJavaDataflow(filePath string, src []byte, em *tsemitter.NodeEmitter, mode javaFlowMode, facts *basetypes.FlowFactCache, candidates map[string]bool) {
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	fieldIndex := h.buildJavaFieldInfoIndex(em.Result)
	visit := func(fn *sitter.Node, ownerID string, startLine int) {
		if mode == javaFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return
		}
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		receiver := h.resolveJavaOwnerReceiver(em.Result, ownerID)
		walker := &javaFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newJavaFlowScope(),
			em:             em,
			fieldIndex:     fieldIndex,
			emittedLocals:  map[string]struct{}{},
			seenNodes:      map[uintptr]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(fn)
		walker.walk(body)
	}
	for _, r := range funcRanges {
		walkJavaFunctions(root, r, visit)
	}
}

func walkJavaFunctions(node *sitter.Node, r funcRange, visit func(fn *sitter.Node, ownerID string, startLine int)) {
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		line := int(n.StartPoint().Row) + 1
		if (n.Type() == "method_declaration" || n.Type() == "constructor_declaration") && line >= r.StartLine && line <= r.EndLine {
			visit(n, r.ID, r.StartLine)
			return
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(node)
}

func (w *javaFlowWalker) seedParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		for i := 0; i < int(fn.NamedChildCount()); i++ {
			c := fn.NamedChild(i)
			if c != nil && c.Type() == "formal_parameters" {
				params = c
				break
			}
		}
	}
	if params == nil {
		return
	}
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		decl := params.NamedChild(i)
		if decl == nil {
			continue
		}
		t := decl.Type()
		if t != "formal_parameter" && t != "spread_parameter" {
			continue
		}
		name := javaParamName(decl, w.src)
		if name == "" || name == "_" {
			pos++
			continue
		}
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: w.filePath, StartLine: int(decl.StartPoint().Row) + 1, StartCol: int(decl.StartPoint().Column), Language: basetypes.LanguageJava, IsResolved: true}, w.em.Context)
		pos++
		w.scope.bindings[name] = []string{paramID}
		typeName := javaParamTypeName(decl, w.src)
		if typeName != "" {
			w.scope.types[name] = typeName
		}
	}
}

func javaParamName(decl *sitter.Node, src []byte) string {
	if n := decl.ChildByFieldName("name"); n != nil {
		return n.Content(src)
	}
	for j := 0; j < int(decl.NamedChildCount()); j++ {
		c := decl.NamedChild(j)
		if c == nil {
			continue
		}
		if c.Type() == "identifier" {
			return c.Content(src)
		}
		if c.Type() == "variable_declarator" {
			if vn := c.ChildByFieldName("name"); vn != nil {
				return vn.Content(src)
			}
		}
	}
	return ""
}

func javaParamTypeName(decl *sitter.Node, src []byte) string {
	if ty := decl.ChildByFieldName("type"); ty != nil {
		n := normalizeJavaTypeName(ty.Content(src))
		if n != "" {
			return n
		}
	}
	return ""
}

func (w *javaFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	id := node.Id()
	if _, seen := w.seenNodes[id]; seen {
		return
	}
	w.seenNodes[id] = struct{}{}

	switch node.Type() {
	case "local_variable_declaration":
		w.handleLocalVarDecl(node)
	case "assignment_expression":
		w.handleAssignment(node)
	case "method_invocation":
		w.handleCall(node)
	case "return_statement":
		w.handleReturnStatement(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}

func (h *JavaHandler) resolveJavaOwnerReceiver(result *basetypes.ExtractionResult, ownerID string) string {
	for _, n := range result.Nodes {
		if n.ID == ownerID {
			if r, ok := n.Meta[basetypes.MetaReceiver].(string); ok {
				return r
			}
			return ""
		}
	}
	return ""
}

func (h *JavaHandler) buildJavaFieldInfoIndex(result *basetypes.ExtractionResult) javaFieldInfoIndex {
	idx := make(javaFieldInfoIndex)
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField || n.Kind == basetypes.KindConstant {
			receiver, _ := n.Meta[basetypes.MetaReceiver].(string)
			if receiver == "" || n.Name == "" {
				continue
			}
			ft := ""
			if t, ok := n.Meta[basetypes.MetaFieldType].(string); ok {
				ft = t
			}
			idx[receiver+"::"+n.Name] = javaFieldInfo{id: n.ID, fieldType: ft}
		}
	}
	return idx
}
