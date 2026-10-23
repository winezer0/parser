package endpoints

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

type callableEndpointIndex struct {
	functions         map[string]string
	ambiguousFunction map[string]bool
	methods           map[methodEndpointKey]string
	ambiguousMethod   map[methodEndpointKey]bool
	localTypes        map[string]string
}

type methodEndpointKey struct {
	typeName string
	method   string
}

// ResolveFileCallableEndpoints Resolve determinable call/return value endpoints within the current file into real function or method nodes.
// Parameters: em is the current file emitter; the return value is empty, directly update the call, return, parameters and value stream endpoint in place.
func ResolveFileCallableEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	index := buildCallableEndpointIndex(em)
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		resolveCallableEdge(edge, index)
	}
	lineIndex := buildCallableResultLineIndex(em.Result)
	resolveCallableCallTargetsFromResultSources(em.Result, lineIndex, index)
}

func buildCallableEndpointIndex(em *tsemitter.NodeEmitter) *callableEndpointIndex {
	index := &callableEndpointIndex{
		functions:         map[string]string{},
		ambiguousFunction: map[string]bool{},
		methods:           map[methodEndpointKey]string{},
		ambiguousMethod:   map[methodEndpointKey]bool{},
		localTypes:        map[string]string{},
	}
	for _, node := range em.Result.Nodes {
		index.addCallableNode(node, em.FilePath)
	}
	index.collectLocalTypes(em.Result)
	return index
}

func (idx *callableEndpointIndex) addCallableNode(node *basetypes.Node, filePath string) {
	if node == nil || node.ID == "" || node.FilePath != filePath || node.Name == "" {
		return
	}
	switch node.Kind {
	case basetypes.KindFunction:
		idx.addFunction(node.Name, node.ID)
	case basetypes.KindMethod:
		idx.addMethod(normalizeCallableReceiver(node.TypeName), node.Name, node.ID)
	}
}

func (idx *callableEndpointIndex) addFunction(name, id string) {
	if prev, ok := idx.functions[name]; ok && prev != id {
		idx.ambiguousFunction[name] = true
		return
	}
	idx.functions[name] = id
}

func (idx *callableEndpointIndex) addMethod(receiver, method, id string) {
	if receiver == "" || method == "" {
		return
	}
	key := methodEndpointKey{typeName: receiver, method: method}
	if prev, ok := idx.methods[key]; ok && prev != id {
		idx.ambiguousMethod[key] = true
		return
	}
	idx.methods[key] = id
}

func (idx *callableEndpointIndex) collectLocalTypes(result *basetypes.ExtractionResult) {
	for _, node := range result.Nodes {
		if node != nil && isCallableLocalNode(node) && node.TypeName != "" {
			idx.localTypes[node.Name] = normalizeCallableReceiver(node.TypeName)
		}
	}
	for _, edge := range result.Edges {
		idx.collectLocalTypeFromEdge(edge)
	}
}

func (idx *callableEndpointIndex) collectLocalTypeFromEdge(edge *basetypes.Edge) {
	if edge == nil {
		return
	}
	switch edge.Kind {
	case basetypes.EdgeTypedAs:
		idx.recordLocalType(edge.From, edge.To)
	case basetypes.EdgeValueFlow, basetypes.EdgeReturnsTo:
		idx.recordLocalType(edge.To, edge.From)
	}
}

func (idx *callableEndpointIndex) recordLocalType(localID, typeID string) {
	local := basetypes.ToNodeFromID(localID)
	if !isCallableLocalKind(local.NodeKind) || local.Name == "" {
		return
	}
	typeName := callableTypeName(typeID)
	if typeName != "" {
		idx.localTypes[local.Name] = typeName
	}
}

func resolveCallableEdge(edge *basetypes.Edge, index *callableEndpointIndex) {
	if dynamicdispatch.IsEdge(edge) || lexicalCallableBlocked(edge) {
		return
	}
	edge.From = resolveCallableEndpoint(edge.From, edge, index)
	edge.To = resolveCallableEndpoint(edge.To, edge, index)
}

type callableLineKey struct {
	file   string
	line   int
	method string
}

func buildCallableResultLineIndex(result *basetypes.ExtractionResult) map[callableLineKey]string {
	if result == nil {
		return nil
	}
	index := map[callableLineKey]string{}
	ambiguous := map[callableLineKey]bool{}
	for _, edge := range result.Edges {
		recordCallableResultLine(edge, index, ambiguous)
	}
	for key := range ambiguous {
		delete(index, key)
	}
	return index
}

func recordCallableResultLine(edge *basetypes.Edge, index map[callableLineKey]string, ambiguous map[callableLineKey]bool) {
	if edge == nil || !isCallableResultSourceEdge(edge.Kind) {
		return
	}
	tn := basetypes.ToNodeFromID(edge.From)
	if !tn.IsResolved || !isCallableEndpointKind(tn.NodeKind) || tn.Name == "" {
		return
	}
	key := callableLineKey{file: edge.SourceFile, line: edge.Line, method: tn.Name}
	if prev, ok := index[key]; ok && prev != edge.From {
		ambiguous[key] = true
		return
	}
	index[key] = edge.From
}

func resolveCallableCallTargetsFromResultSources(result *basetypes.ExtractionResult, lineIndex map[callableLineKey]string, endpointIndex *callableEndpointIndex) {
	if result == nil || len(lineIndex) == 0 || endpointIndex == nil {
		return
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || dynamicdispatch.IsEdge(edge) || lexicalCallableBlocked(edge) {
			continue
		}
		edge.To = resolveCallableCallTargetFromLine(edge.To, edge, lineIndex, endpointIndex)
	}
}

// Unknown lexical evidence must survive file-local name promotion.
func lexicalCallableBlocked(edge *basetypes.Edge) bool {
	if edge == nil {
		return false
	}
	state, _ := edge.Meta[basetypes.MetaLexicalState].(string)
	return state == string(basetypes.LexicalUnknown) || state == string(basetypes.LexicalUninitialized)
}

func resolveCallableCallTargetFromLine(id string, edge *basetypes.Edge, lineIndex map[callableLineKey]string, endpointIndex *callableEndpointIndex) string {
	if id == "" || !basetypes.IsUnresolvedTarget(id) {
		return id
	}
	tn := basetypes.ToNodeFromID(id)
	if !isCallableEndpointKind(tn.NodeKind) {
		return id
	}
	method := nonEmptyString(tn.Method, tn.Name)
	target := callableTargetFromToNode(tn, edge, endpointIndex)
	if target.receiverType != "" && endpointIndex.ambiguousMethod[methodEndpointKey{typeName: target.receiverType, method: target.method}] {
		return id
	}
	key := callableLineKey{file: edge.SourceFile, line: edge.Line, method: method}
	if next := lineIndex[key]; next != "" {
		return next
	}
	return id
}

func isCallableResultSourceEdge(kind basetypes.EdgeKind) bool {
	return kind == basetypes.EdgeValueFlow || kind == basetypes.EdgeReturnsTo
}

func resolveCallableEndpoint(id string, edge *basetypes.Edge, index *callableEndpointIndex) string {
	if id == "" || index == nil || !basetypes.IsUnresolvedTarget(id) {
		return id
	}
	tn := basetypes.ToNodeFromID(id)
	if !isCallableEndpointKind(tn.NodeKind) {
		return id
	}
	target := callableTargetFromToNode(tn, edge, index)
	if target.method != "" && target.receiverType != "" {
		key := methodEndpointKey{typeName: target.receiverType, method: target.method}
		if !index.ambiguousMethod[key] && index.methods[key] != "" {
			return index.methods[key]
		}
	}
	return id
}

type callableTarget struct {
	receiverType string
	method       string
}

func callableTargetFromToNode(tn basetypes.ToNode, edge *basetypes.Edge, index *callableEndpointIndex) callableTarget {
	method := nonEmptyString(tn.Method, tn.Name)
	receiver := normalizeCallableReceiver(nonEmptyString(tn.TypeName, symbolReceiverType(edge)))
	if receiver == "*" || receiver == "this" || receiver == "self" {
		receiver = enclosingMethodReceiver(edge)
	}
	if receiver == "" {
		receiver, method, _ = receiverFromDottedName(method, edge, index)
	}
	return callableTarget{receiverType: receiver, method: method}
}

func receiverFromDottedName(name string, edge *basetypes.Edge, index *callableEndpointIndex) (string, string, bool) {
	receiver, method, ok := callsutils.SplitReceiverCallName(name)
	if !ok {
		return "", name, false
	}
	if receiver == "this" || receiver == "self" {
		return enclosingMethodReceiver(edge), method, true
	}
	if receiverType := index.localTypes[receiver]; receiverType != "" {
		return receiverType, method, true
	}
	if looksLikeTypeName(receiver) {
		return normalizeCallableReceiver(receiver), method, true
	}
	return "", method, true
}

func enclosingMethodReceiver(edge *basetypes.Edge) string {
	for _, id := range []string{edgeFrom(edge), edgeTo(edge)} {
		tn := basetypes.ToNodeFromID(id)
		if tn.NodeKind == basetypes.KindMethod && tn.TypeName != "" {
			return normalizeCallableReceiver(tn.TypeName)
		}
	}
	return ""
}

func edgeFrom(edge *basetypes.Edge) string {
	if edge == nil {
		return ""
	}
	return edge.From
}

func edgeTo(edge *basetypes.Edge) string {
	if edge == nil {
		return ""
	}
	return edge.To
}

func callableTypeName(id string) string {
	tn := basetypes.ToNodeFromID(id)
	switch tn.NodeKind {
	case basetypes.KindType, basetypes.KindFunction:
		return normalizeCallableReceiver(nonEmptyString(tn.TypeName, tn.Name))
	}
	return ""
}

func normalizeCallableReceiver(receiver string) string {
	receiver = normalizeFieldReceiver(receiver)
	receiver = strings.TrimPrefix(receiver, "new ")
	receiver = strings.TrimSuffix(receiver, "()")
	return receiver
}

func looksLikeTypeName(name string) bool {
	if name == "" {
		return false
	}
	first := []rune(name)[0]
	return first >= 'A' && first <= 'Z'
}

func isCallableEndpointKind(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindFunction || kind == basetypes.KindMethod
}

func isCallableLocalNode(node *basetypes.Node) bool {
	return node != nil && isCallableLocalKind(node.Kind) && node.Name != ""
}

func isCallableLocalKind(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindLocal || kind == basetypes.KindParam || kind == basetypes.KindVariable
}
