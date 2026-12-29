package java

import (
	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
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
	frames   []map[string]javaPriorBinding
}

type javaPriorBinding struct {
	ids      []string
	typeName string
	hadIDs   bool
	hadType  bool
}

type javaFlowBinding struct {
	id       string
	typeName string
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

// push starts a lexical frame without discarding assignments to outer bindings.
func (s *javaFlowScope) push() {
	s.frames = append(s.frames, make(map[string]javaPriorBinding))
}

// pop restores only names declared by the departing lexical frame.
func (s *javaFlowScope) pop() {
	frame := s.frames[len(s.frames)-1]
	s.frames = s.frames[:len(s.frames)-1]
	for name, prior := range frame {
		if prior.hadIDs {
			s.bindings[name] = prior.ids
		} else {
			delete(s.bindings, name)
		}
		if prior.hadType {
			s.types[name] = prior.typeName
		} else {
			delete(s.types, name)
		}
	}
}

// declare shadows a name for the current lexical frame.
func (s *javaFlowScope) declare(name, id, typeName string) {
	if len(s.frames) > 0 {
		frame := s.frames[len(s.frames)-1]
		if _, saved := frame[name]; !saved {
			ids, hadIDs := s.bindings[name]
			priorType, hadType := s.types[name]
			frame[name] = javaPriorBinding{ids: append([]string(nil), ids...), typeName: priorType, hadIDs: hadIDs, hadType: hadType}
		}
	}
	s.bindings[name] = []string{id}
	if typeName != "" {
		s.types[name] = typeName
	} else {
		delete(s.types, name)
	}
}

type javaFlowWalker struct {
	locations      *tsemitter.LocationValues
	arrayObjects   map[string]bool
	receiverValues map[uintptr][]string
	resultObjects  map[uintptr]string
	controlDepth   int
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

type javaFlowRun struct {
	mode       javaFlowMode
	facts      *basetypes.FlowFactBuilder
	candidates map[string]bool
	methods    javaFunctionBodyIndex
	closures   []javaClosureBody
}

type javaFlowTask struct {
	id          string
	startLine   int
	declaration *sitter.Node
	body        *sitter.Node
	receiverID  string
	captures    map[string]javaFlowBinding
}

// emitJavaDataflow runs each method and closure under its own callable identity.
func (h *JavaHandler) emitJavaDataflow(src []byte, em *tsemitter.NodeEmitter, run javaFlowRun) {
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	if run.methods == nil {
		run.methods = buildJavaFunctionBodyIndex(root, em.Result)
	}
	fieldIndex := h.buildJavaFieldInfoIndex(em.Result)
	tasks := make([]javaFlowTask, 0, len(run.methods)+len(run.closures))
	for _, r := range funcRanges.Ranges() {
		if entry, ok := run.methods[r.ID]; ok {
			tasks = append(tasks, javaFlowTask{id: r.ID, startLine: r.StartLine, declaration: entry.declaration, body: entry.body, receiverID: r.ID})
		}
	}
	for _, closure := range run.closures {
		tasks = append(tasks, javaFlowTask{id: closure.id, startLine: int(closure.declaration.StartPoint().Row) + 1, declaration: closure.declaration, body: closure.body, receiverID: closure.outerID, captures: closure.captures})
	}
	for _, task := range tasks {
		if task.body == nil || (run.mode == javaFlowFull && len(run.candidates) > 0 && !javaCandidateSelected(run.candidates, task.id)) {
			continue
		}
		walker := &javaFlowWalker{
			ownerID:        task.id,
			ownerStartLine: task.startLine,
			ownerReceiver:  h.resolveJavaOwnerReceiver(em.Result, task.receiverID),
			filePath:       em.FilePath,
			src:            src,
			scope:          newJavaFlowScope(),
			em:             em,
			fieldIndex:     fieldIndex,
			emittedLocals:  map[string]struct{}{},
			seenNodes:      map[uintptr]struct{}{},
			mode:           run.mode,
			facts:          run.facts,
		}
		if task.declaration.Type() == "lambda_expression" {
			walker.seedEnclosingParams(task.declaration)
			walker.seedCaptures(task.captures)
		}
		walker.seedParams(task.declaration)
		if task.declaration.Type() == "lambda_expression" && task.body.Type() != "block" {
			walker.handleJavaReturnExpr(task.body)
		}
		walker.walk(task.body)
	}
}

// seedCaptures seeds propagation using already selected capture identities.
func (w *javaFlowWalker) seedCaptures(captures map[string]javaFlowBinding) {
	for name, capture := range captures {
		w.scope.bindings[name] = []string{capture.id}
		if capture.typeName != "" {
			w.scope.types[name] = capture.typeName
		}
	}
}

// seedEnclosingParams makes captured parameters available without traversing outer bodies.
func (w *javaFlowWalker) seedEnclosingParams(declaration *sitter.Node) {
	var ancestors []*sitter.Node
	for parent := declaration.Parent(); parent != nil; parent = parent.Parent() {
		if javasyntax.IsFunctionDeclaration(parent) || parent.Type() == "lambda_expression" {
			ancestors = append(ancestors, parent)
		}
	}
	for i := len(ancestors) - 1; i >= 0; i-- {
		w.seedParams(ancestors[i])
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
	for _, decl := range javaCallableParameterDeclarations(fn) {
		name := javasyntax.ParameterName(decl, w.src)
		if name == "" || name == "_" {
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

		w.scope.bindings[name] = []string{paramID}
		if typeNode := decl.ChildByFieldName("type"); typeNode != nil && typeNode.Type() == "array_type" {
			w.javaRecordArrayObject(paramID)
		}
		typeName := javaParamTypeName(decl, w.src)
		if typeName != "" {
			w.scope.types[name] = typeName
		}
	}
}

func javaParamTypeName(decl *sitter.Node, src []byte) string {
	return javasyntax.NormalizeTypeName(javasyntax.ParameterDeclaredType(decl, src))
}

func (w *javaFlowWalker) walk(node *sitter.Node) {
	if node != nil && javaConditionalLocation(node) {
		w.controlDepth++
		defer func() { w.controlDepth-- }()
	}
	if node == nil {
		return
	}
	if javasyntax.IsFunctionDeclaration(node) || node.Type() == "lambda_expression" {
		return
	}
	id := node.Id()
	if _, seen := w.seenNodes[id]; seen {
		return
	}
	w.seenNodes[id] = struct{}{}
	if node.Type() == "try_with_resources_statement" {
		w.walkJavaTryResources(node)
		return
	}
	if node.Type() == "enhanced_for_statement" {
		w.walkJavaEnhancedFor(node)
		return
	}
	switch node.Type() {
	case "block", "switch_block", "for_statement", "catch_clause":
		w.scope.push()
		defer w.scope.pop()
	}

	switch node.Type() {
	case "local_variable_declaration":
		w.handleLocalVarDecl(node)
	case "resource", "catch_formal_parameter":
		w.handleJavaScopedLocalDecl(node)
	case "assignment_expression":
		w.handleAssignment(node)
	case "method_invocation":
		// Java evaluates receiver and arguments before invoking the outer call.
		for i := 0; i < int(node.NamedChildCount()); i++ {
			w.walk(node.NamedChild(i))
		}
		w.handleCall(node)
		return
	case "return_statement":
		w.handleReturnStatement(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}

// walkJavaEnhancedFor makes the element binding visible only inside the loop body.
func (w *javaFlowWalker) walkJavaEnhancedFor(node *sitter.Node) {
	w.walk(node.ChildByFieldName("value"))
	w.scope.push()
	defer w.scope.pop()
	nameNode := node.ChildByFieldName("name")
	typeNode := node.ChildByFieldName("type")
	if nameNode != nil && typeNode != nil {
		name := nameNode.Content(w.src)
		if name != "" && name != "_" {
			typeName := javasyntax.NormalizeTypeName(typeNode.Content(w.src))
			line := int(nameNode.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column)
			id := w.javaEnsureLocalNode(name, line, col, typeName)
			w.scope.declare(name, id, typeName)
		}
	}
	w.walk(node.ChildByFieldName("body"))
}

// walkJavaTryResources keeps resources out of catch, finally, and following code.
func (w *javaFlowWalker) walkJavaTryResources(node *sitter.Node) {
	resources := node.ChildByFieldName("resources")
	body := node.ChildByFieldName("body")
	w.scope.push()
	w.walk(resources)
	w.walk(body)
	w.scope.pop()
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && (resources == nil || !child.Equal(resources)) && (body == nil || !child.Equal(body)) {
			w.walk(child)
		}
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
		for _, n := range javaIndexedFields(result) {
			if n == nil {
				continue
			}
			receiver := nodeReceiverName(n)
			if receiver == "" || n.Name == "" {
				continue
			}
			idx[receiver+"::"+n.Name] = javaFieldInfo{id: n.ID, fieldType: javaFieldType(n)}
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
