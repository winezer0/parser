package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callable"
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
	facts          *basetypes.FlowFactBuilder
}

func (h *JavaHandler) emitJavaDataflow(filePath string, src []byte, em *tsemitter.NodeEmitter, mode javaFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies javaFunctionBodyIndex) {
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	if functionBodies == nil {
		functionBodies = buildJavaFunctionBodyIndex(root, funcRanges, em.Result, src)
	}
	fieldIndex := h.buildJavaFieldInfoIndex(em.Result)
	for _, r := range funcRanges.Ranges() {
		entry, ok := functionBodies[r.ID]
		if !ok {
			continue
		}
		ownerID := r.ID
		startLine := r.StartLine
		if mode == javaFlowFull && len(candidates) > 0 && !javaCandidateSelected(candidates, ownerID) {
			continue
		}
		body := entry.body
		if body == nil {
			continue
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
		walker.seedParams(entry.declaration)
		walker.walk(body)
	}
}

func javaCandidateSelected(candidates map[string]bool, ownerID string) bool {
	if candidates[ownerID] {
		return true
	}
	identity := callable.CallableIdentityFromID(ownerID)
	return identity != "" && candidates[identity]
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
		paramID :=

			w.em.ToNodeID(basetypes.ToNode{
				NodeKind:   basetypes.KindParam,
				Name:       name,
				FilePath:   w.filePath,
				StartLine:  int(decl.StartPoint().Row) + 1,
				StartCol:   basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column),
				Language:   basetypes.LanguageJava,
				IsResolved: true,
			})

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
	if result != nil && result.FileFactIndex != nil {
		return result.FileFactIndex.Receiver(ownerID)
	}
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
	if result != nil && result.FileFactIndex != nil {
		for _, nodes := range result.FileFactIndex.FieldsByReceiver() {
			for _, n := range nodes {
				if n == nil {
					continue
				}
				receiver := nodeReceiverName(n)
				if receiver == "" || n.Name == "" {
					continue
				}
				idx[receiver+"::"+n.Name] = javaFieldInfo{id: n.ID, fieldType: javaFieldType(n)}
			}
		}
		return idx
	}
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

// nodeReceiverName returns the receiver metadata used by Java field indexes.
func nodeReceiverName(node *basetypes.Node) string {
	if node == nil || node.Meta == nil {
		return node.TypeName
	}
	if receiver, ok := node.Meta[basetypes.MetaReceiver].(string); ok && receiver != "" {
		return receiver
	}
	return node.TypeName
}

// javaFieldType returns the optional declared Java field type.
func javaFieldType(node *basetypes.Node) string {
	if node == nil || node.Meta == nil {
		return ""
	}
	fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
	return fieldType
}
