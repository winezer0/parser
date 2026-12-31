package endpoints

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

type callableEndpointIndex struct {
	result            *basetypes.ExtractionResult
	lexicalQuery      basetypes.LexicalQuery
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

const (
	implicitReceiverThis = "this"
	implicitReceiverSelf = "self"
)

// RefineCallReceiverValues attaches source-selected values only to a unique structural call occurrence.
func RefineCallReceiverValues(result *basetypes.ExtractionResult, site basetypes.CallFact, values []string) bool {
	if result == nil || site.Caller == "" || site.CallLine <= 0 || site.CallCol <= 0 || len(values) == 0 {
		return false
	}
	var selected *basetypes.Edge
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != site.Caller || edge.Line != site.CallLine || edge.SourceCol != site.CallCol {
			continue
		}
		if !callOccurrenceMatches(edge, site) {
			continue
		}
		if !matchesReceiverCallee(result, edge, site) {
			continue
		}
		if selected != nil {
			return false
		}
		selected = edge
	}
	if selected == nil {
		return false
	}
	setCallReceiverValues(selected, site, values)
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturnsTo || edge.From != selected.To && edge.From != site.Callee ||
			edge.Line != site.CallLine || edge.SourceCol != site.CallCol || edge.Meta[basetypes.MetaCallerCallable] != site.Caller ||
			edge.SourceFile != selected.SourceFile || !callOccurrenceMatches(edge, site) {
			continue
		}
		setCallReceiverValues(edge, site, values)
	}
	return true
}

// matchesReceiverCallee permits the known local and virtual names for the same call occurrence.
func matchesReceiverCallee(result *basetypes.ExtractionResult, edge *basetypes.Edge, site basetypes.CallFact) bool {
	if site.Callee == "" || site.Callee == edge.To {
		return true
	}
	callee := site.CalleeNode
	if callee.ID != site.Callee {
		callee = result.EndpointIdentity(site.Callee)
	}
	name := callee.SymbolName()
	return name != "" && name == result.EdgeTargetIdentity(edge).SymbolName()
}

// setCallReceiverValues copies object identities and optional frozen content for an exact occurrence.
func setCallReceiverValues(edge *basetypes.Edge, site basetypes.CallFact, values []string) {
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta[basetypes.MetaCallReceiverValues] = uniqueCallReceiverValues(values)
	if site.ReceiverContentValues != nil {
		edge.Meta[basetypes.MetaCallReceiverContentValues] = uniqueCallReceiverValues(site.ReceiverContentValues)
	}
}

// uniqueCallReceiverValues preserves possible object identity without repeating the same value.
func uniqueCallReceiverValues(values []string) []string {
	seen := make(map[string]bool, len(values))
	unique := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}
	return unique
}

// RefineCallResultReceiverValues attaches receiver evidence to one exact call-result occurrence.
func RefineCallResultReceiverValues(result *basetypes.ExtractionResult, site basetypes.CallFact, target string, values []string) bool {
	if result == nil || site.Caller == "" || site.Callee == "" || target == "" || site.CallLine <= 0 || site.CallCol <= 0 || len(values) == 0 {
		return false
	}
	var selected *basetypes.Edge
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturnsTo || edge.From != site.Callee || edge.To != target ||
			edge.Line != site.CallLine || edge.SourceCol != site.CallCol || edge.Meta[basetypes.MetaCallerCallable] != site.Caller {
			continue
		}
		if !callOccurrenceMatches(edge, site) {
			continue
		}
		if selected != nil {
			return false
		}
		selected = edge
	}
	if selected == nil {
		return false
	}
	setCallReceiverValues(selected, site, values)
	return true
}

// callOccurrenceMatches narrows a source position to one nested invocation when identity is available.
func callOccurrenceMatches(edge *basetypes.Edge, fact basetypes.CallFact) bool {
	if fact.CallSiteID != "" && edge.Meta[basetypes.MetaCallSiteID] != fact.CallSiteID {
		return false
	}
	return fact.OccurrenceID == "" || edge.Meta[basetypes.MetaOccurrenceID] == fact.OccurrenceID
}

// MergeCoincidentCallReceivers retains all actual receivers for indistinguishable same-target calls.
func MergeCoincidentCallReceivers(result *basetypes.ExtractionResult, site basetypes.CallFact, values []string) bool {
	if result == nil || site.Caller == "" || site.Callee == "" || site.CallLine <= 0 || site.CallCol <= 0 || len(values) == 0 {
		return false
	}
	var matches []*basetypes.Edge
	merged := append([]string(nil), values...)
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != site.Caller || edge.To != site.Callee || edge.Line != site.CallLine || edge.SourceCol != site.CallCol {
			continue
		}
		matches = append(matches, edge)
		merged = append(merged, basetypes.CallReceiverValues(edge.Meta)...)
	}
	if len(matches) < 2 {
		return false
	}
	seen := map[string]bool{}
	unique := merged[:0]
	for _, value := range merged {
		if value != "" && !seen[value] {
			seen[value] = true
			unique = append(unique, value)
		}
	}
	for _, edge := range matches {
		if edge.Meta == nil {
			edge.Meta = map[string]any{}
		}
		edge.Meta[basetypes.MetaCallReceiverValues] = append([]string(nil), unique...)
	}
	return true
}

// RefineCallableCall applies an exact native callable fact to one structural occurrence.
// The caller must establish that the occurrence is unique before invoking this endpoint boundary.
func RefineCallableCall(edge *basetypes.Edge, fact basetypes.CallFact) bool {
	if edge == nil || edge.Kind != basetypes.EdgeCalls || fact.CallCol <= 0 || fact.Callee == "" ||
		edge.From != fact.Caller || edge.Line != fact.CallLine || edge.SourceCol != fact.CallCol ||
		fact.CalleeNode.NodeKind != basetypes.KindClosure || !fact.CalleeNode.IsResolved ||
		fact.CalleeNode.ToNodeID() != fact.Callee || (!edge.HasUnresolvedTarget() && edge.To != fact.Callee) {
		return false
	}
	if !callOccurrenceMatches(edge, fact) {
		return false
	}
	edge.SetTargetID(fact.Callee)
	edge.Origin = basetypes.OriginASTResolved
	edge.ResolutionState = basetypes.ResolutionResolved
	edge.ResolutionEvidence &^= basetypes.EvidenceSystemCatalog
	basetypes.ClearCandidateEvidence(edge)
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta[basetypes.MetaCallerCallable], edge.Meta[basetypes.MetaCalleeTarget] = fact.Caller, fact.Callee
	return true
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
		result:            em.Result,
		lexicalQuery:      em.Result.LexicalIndex,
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
		idx.recordLocalType(idx.result.EdgeSourceIdentity(edge), idx.result.EdgeTargetIdentity(edge))
	case basetypes.EdgeValueFlow, basetypes.EdgeReturnsTo:
		idx.recordLocalType(idx.result.EdgeTargetIdentity(edge), idx.result.EdgeSourceIdentity(edge))
	}
}

func (idx *callableEndpointIndex) recordLocalType(local, valueType basetypes.ToNode) {
	if !isCallableLocalKind(local.NodeKind) || local.Name == "" {
		return
	}
	typeName := callableTypeName(valueType)
	if typeName != "" {
		idx.localTypes[local.Name] = typeName
	}
}

func resolveCallableEdge(edge *basetypes.Edge, index *callableEndpointIndex) {
	if dynamicdispatch.IsEdge(edge) || lexicalCallableBlocked(edge, index.lexicalQuery) {
		return
	}
	if id := resolveCallableEndpoint(index.result.EdgeSourceIdentity(edge), edge, index); id != "" {
		edge.SetSourceID(id)
	}
	if target, ok := edge.UnresolvedTargetInfo(); ok {
		if id := resolveCallableEndpoint(target, edge, index); id != "" {
			edge.SetTargetID(id)
		}
	}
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
		recordCallableResultLine(result, edge, index, ambiguous)
	}
	for key := range ambiguous {
		delete(index, key)
	}
	return index
}

func recordCallableResultLine(result *basetypes.ExtractionResult, edge *basetypes.Edge, index map[callableLineKey]string, ambiguous map[callableLineKey]bool) {
	if edge == nil || !isCallableResultSourceEdge(edge.Kind) {
		return
	}
	tn := result.EdgeSourceIdentity(edge)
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
		if edge == nil || edge.Kind != basetypes.EdgeCalls || dynamicdispatch.IsEdge(edge) || lexicalCallableBlocked(edge, result.LexicalIndex) {
			continue
		}
		if target, ok := edge.UnresolvedTargetInfo(); ok {
			if id := resolveCallableCallTargetFromLine(target, edge, lineIndex, endpointIndex); id != "" {
				edge.SetTargetID(id)
			}
		}
	}
}

// lexicalCallableBlocked preserves unknown targets and local values that occupy a callable name.
func lexicalCallableBlocked(edge *basetypes.Edge, query basetypes.LexicalQuery) bool {
	if edge == nil {
		return false
	}
	state, _ := edge.Meta[basetypes.MetaLexicalState].(string)
	if state == string(basetypes.LexicalUnknown) || state == string(basetypes.LexicalUninitialized) {
		return true
	}
	if query == nil || edge.Kind != basetypes.EdgeCalls {
		return false
	}
	target, unresolved := edge.UnresolvedTargetInfo()
	if !unresolved {
		return false
	}
	name, _ := edge.Meta[basetypes.MetaLexicalName].(string)
	if target.NodeKind != basetypes.KindFunction || name == "" || name != target.Name {
		return false
	}
	lookup := query.Lookup(name, basetypes.LexicalPosition{Line: edge.Line, Column: edge.SourceCol})
	return lookup.Binding.Kind == basetypes.LexicalVariable || lookup.Binding.Kind == basetypes.LexicalParameter
}

func resolveCallableCallTargetFromLine(tn basetypes.ToNode, edge *basetypes.Edge, lineIndex map[callableLineKey]string, endpointIndex *callableEndpointIndex) string {
	if !isCallableEndpointKind(tn.NodeKind) {
		return ""
	}
	method := nonEmptyString(tn.Method, tn.Name)
	target := callableTargetFromToNode(tn, edge, endpointIndex)
	if target.receiverType != "" && endpointIndex.ambiguousMethod[methodEndpointKey{typeName: target.receiverType, method: target.method}] {
		return ""
	}
	key := callableLineKey{file: edge.SourceFile, line: edge.Line, method: method}
	if next := lineIndex[key]; next != "" && callableSymbolCompatible(tn, endpointIndex.result.EndpointIdentity(next), edge) {
		return next
	}
	return ""
}

func isCallableResultSourceEdge(kind basetypes.EdgeKind) bool {
	return kind == basetypes.EdgeValueFlow || kind == basetypes.EdgeReturnsTo
}

func resolveCallableEndpoint(tn basetypes.ToNode, edge *basetypes.Edge, index *callableEndpointIndex) string {
	if tn.ID == "" || tn.IsResolved || !isCallableEndpointKind(tn.NodeKind) {
		return ""
	}
	target := callableTargetFromToNode(tn, edge, index)
	if target.method != "" && target.receiverType != "" {
		key := methodEndpointKey{typeName: target.receiverType, method: target.method}
		if next := index.methods[key]; next != "" && !index.ambiguousMethod[key] && callableSymbolCompatible(tn, index.result.EndpointIdentity(next), edge) {
			return next
		}
	}
	return ""
}

type callableTarget struct {
	receiverType string
	method       string
}

func callableTargetFromToNode(tn basetypes.ToNode, edge *basetypes.Edge, index *callableEndpointIndex) callableTarget {
	method := nonEmptyString(tn.Method, tn.Name)
	receiver := normalizeCallableReceiver(nonEmptyString(tn.TypeName, symbolReceiverType(edge)))
	if receiver == "*" || receiver == implicitReceiverThis || receiver == implicitReceiverSelf {
		receiver = enclosingMethodReceiver(index.result, edge)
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
	if receiver == implicitReceiverThis || receiver == implicitReceiverSelf {
		return enclosingMethodReceiver(index.result, edge), method, true
	}
	if receiverType := index.localTypes[receiver]; receiverType != "" {
		return receiverType, method, true
	}
	if looksLikeTypeName(receiver) {
		return normalizeCallableReceiver(receiver), method, true
	}
	return "", method, true
}

func enclosingMethodReceiver(result *basetypes.ExtractionResult, edge *basetypes.Edge) string {
	if edge == nil {
		return ""
	}
	for _, tn := range []basetypes.ToNode{result.EdgeSourceIdentity(edge), result.EdgeTargetIdentity(edge)} {
		if tn.NodeKind == basetypes.KindMethod && tn.TypeName != "" {
			return normalizeCallableReceiver(tn.TypeName)
		}
	}
	return ""
}

func callableTypeName(tn basetypes.ToNode) string {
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
