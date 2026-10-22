package endpoints

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

type fieldEndpointKey struct {
	name     string
	typeName string
}

type fieldEndpointIndex struct {
	byType    map[fieldEndpointKey]string
	byName    map[string]string
	typeByID  map[string]string
	ambiguous map[string]bool
}

// ResolveFileFieldEndpoints resolves the determined field read and write endpoints in the current file into real field nodes.
// Parameters: em is the current file emitter; the return value is empty, and the edge endpoints are directly updated in place.
func ResolveFileFieldEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	index := buildFieldEndpointIndex(em)
	resolveFieldEdges(em, index)
	if materializeParserOwnedFieldEdges(em, index) {
		index = buildFieldEndpointIndex(em)
		resolveFieldEdges(em, index)
	}
	resolveSameLineFieldValueSources(em, index)
}

func resolveFieldEdges(em *tsemitter.NodeEmitter, index *fieldEndpointIndex) {
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		edge.From = resolveFieldEndpoint(edge.From, edge, index)
		edge.To = resolveFieldEndpoint(edge.To, edge, index)
		annotateResolvedFieldReceiver(edge, index, edge.From)
		annotateResolvedFieldReceiver(edge, index, edge.To)
	}
}

func buildFieldEndpointIndex(em *tsemitter.NodeEmitter) *fieldEndpointIndex {
	index := &fieldEndpointIndex{
		byType:    map[fieldEndpointKey]string{},
		byName:    map[string]string{},
		typeByID:  map[string]string{},
		ambiguous: map[string]bool{},
	}
	memberTypes := fieldMemberTypes(em.Result)
	for _, node := range em.Result.Nodes {
		if node == nil || node.Kind != basetypes.KindField {
			continue
		}
		index.add(node.Name, nonEmptyString(node.TypeName, memberTypes[node.ID]), node.ID)
	}
	return index
}

func fieldMemberTypes(result *basetypes.ExtractionResult) map[string]string {
	typeNames := map[string]string{}
	for _, node := range result.Nodes {
		if node != nil && (node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface) {
			typeNames[node.ID] = node.Name
		}
	}
	out := map[string]string{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeMemberOf {
			continue
		}
		if typeName := typeNames[edge.To]; typeName != "" {
			out[edge.From] = typeName
		}
	}
	return out
}

func (idx *fieldEndpointIndex) add(name, typeName, id string) {
	key := fieldEndpointKey{name: name, typeName: normalizeFieldReceiver(typeName)}
	idx.byType[key] = id
	idx.typeByID[id] = typeName
	if prev, ok := idx.byName[name]; ok && prev != id {
		idx.ambiguous[name] = true
		return
	}
	idx.byName[name] = id
}

func annotateResolvedFieldReceiver(edge *basetypes.Edge, index *fieldEndpointIndex, id string) {
	if edge == nil || index == nil || id == "" {
		return
	}
	receiver := index.typeByID[id]
	if receiver == "" {
		return
	}
	if edge.Meta == nil {
		edge.Meta = map[string]any{}
	}
	if _, ok := edge.Meta[basetypes.MetaReceiverType]; !ok {
		edge.Meta[basetypes.MetaReceiverType] = receiver
	}
}

func resolveFieldEndpoint(id string, edge *basetypes.Edge, index *fieldEndpointIndex) string {
	if id == "" || index == nil || !basetypes.IsUnresolvedTarget(id) {
		return id
	}
	if edge != nil && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverCallSite] != nil {
		return id
	}
	if edge != nil && id == edge.To && hasUnknownDynamicFieldKey(edge) {
		return id
	}
	tn := basetypes.ToNodeFromID(id)
	if tn.NodeKind != basetypes.KindField || tn.Name == "" {
		return id
	}
	if edge != nil && edge.Meta != nil && edge.Meta[basetypes.MetaReceiverEvidence] == basetypes.ReceiverEvidenceNone {
		return id
	}
	receiver := fieldReceiver(edge, tn)
	if receiver == "this" || receiver == "self" || receiver == "$this" {
		receiver = enclosingMethodReceiver(edge)
	}
	if receiver != "" && receiver != "*" {
		key := fieldEndpointKey{name: tn.Name, typeName: normalizeFieldReceiver(receiver)}
		if next := index.byType[key]; next != "" {
			return next
		}
		// An explicit receiver that does not match a declared type must not
		// fall back to a same-name field owned by an unrelated type.
		return id
	}
	if !index.ambiguous[tn.Name] {
		if next := index.byName[tn.Name]; next != "" {
			return next
		}
	}
	return id
}

func fieldReceiver(edge *basetypes.Edge, tn basetypes.ToNode) string {
	if tn.TypeName != "" {
		return tn.TypeName
	}
	if edge != nil && edge.Meta != nil {
		if receiver, ok := edge.Meta[basetypes.MetaReceiverType].(string); ok {
			return receiver
		}
	}
	return ""
}

func materializeParserOwnedFieldEdges(em *tsemitter.NodeEmitter, index *fieldEndpointIndex) bool {
	if !isParserOwnedFieldLanguage(em.Language) {
		return false
	}
	created := false
	for _, edge := range em.Result.Edges {
		if !isParserOwnedFieldEdge(em.Language, edge) {
			continue
		}
		tn := basetypes.ToNodeFromID(edge.To)
		if tn.NodeKind != basetypes.KindField || tn.Name == "" {
			continue
		}
		receiver := parserOwnedFieldReceiver(edge, tn)
		if receiver == "" {
			continue
		}
		key := fieldEndpointKey{name: tn.Name, typeName: normalizeFieldReceiver(receiver)}
		if index.byType[key] != "" {
			continue
		}
		edge.To = addParserOwnedFieldNode(em, tn.Name, receiver, edge.Line)
		created = true
	}
	return created
}

func isParserOwnedFieldLanguage(language string) bool {
	switch language {
	case basetypes.LanguageGo, basetypes.LanguageJavaScript, basetypes.LanguageTypeScript, basetypes.LanguagePython:
		return true
	}
	return false
}

func isParserOwnedFieldEdge(language string, edge *basetypes.Edge) bool {
	if edge == nil || !basetypes.IsUnresolvedTarget(edge.To) || hasUnknownDynamicFieldKey(edge) {
		return false
	}
	if language == basetypes.LanguageGo {
		return edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites
	}
	return edge.Kind == basetypes.EdgeWrites
}

// hasUnknownDynamicFieldKey prevents an expression key from becoming a named field.
func hasUnknownDynamicFieldKey(edge *basetypes.Edge) bool {
	if edge == nil || edge.Meta == nil {
		return false
	}
	kind := edge.Meta[basetypes.MetaDynamicKeyKind]
	return kind == string(basetypes.DynamicKeyUnknown) || kind == basetypes.DynamicKeyUnknown
}

func parserOwnedFieldReceiver(edge *basetypes.Edge, tn basetypes.ToNode) string {
	receiver := fieldReceiver(edge, tn)
	if receiver != "this" && receiver != "self" && receiver != "" {
		if basetypes.ToNodeFromID(edge.From).NodeKind == basetypes.KindMethod {
			return normalizeFieldReceiver(receiver)
		}
		return ""
	}
	from := basetypes.ToNodeFromID(edge.From)
	if from.NodeKind != basetypes.KindMethod {
		return ""
	}
	return normalizeFieldReceiver(from.TypeName)
}

func addParserOwnedFieldNode(em *tsemitter.NodeEmitter, name, receiver string, line int) string {
	toNode := basetypes.ToNode{
		NodeKind:   basetypes.KindField,
		Name:       name,
		FilePath:   em.FilePath,
		StartLine:  line,
		PkgName:    em.PkgName,
		TypeName:   receiver,
		Language:   em.Language,
		IsResolved: true,
	}
	id := em.ToNodeID(toNode)
	if em.HasNode(id) {
		return id
	}
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindField, Name: name, FilePath: em.FilePath,
		StartLine: line, EndLine: line, PkgName: em.PkgName,
		TypeName: receiver, Language: em.Language,
		Meta: map[string]any{
			basetypes.MetaReceiverType: receiver,
			basetypes.MetaSource:       "local",
		},
	})
	em.Result.AddNode(node)
	return id
}

func normalizeFieldReceiver(receiver string) string {
	receiver = strings.TrimSpace(receiver)
	receiver = strings.TrimLeft(receiver, "*&")
	if idx := strings.Index(receiver, "["); idx >= 0 {
		receiver = receiver[:idx]
	}
	if idx := strings.LastIndex(receiver, "."); idx >= 0 {
		receiver = receiver[idx+1:]
	}
	return receiver
}

func resolveSameLineFieldValueSources(em *tsemitter.NodeEmitter, fieldIndex *fieldEndpointIndex) {
	lineIndex := buildSameLineFieldIndex(em)
	for _, edge := range em.Result.Edges {
		if edge == nil || !isFieldValueSourceEdge(edge.Kind) {
			continue
		}
		edge.From = resolveSameLineFieldEndpoint(edge.From, edge, lineIndex)
		if edge.Kind == basetypes.EdgeValueFlow {
			edge.To = resolveSameLineFieldTarget(edge.To, edge, lineIndex)
		}
		annotateResolvedFieldReceiver(edge, fieldIndex, edge.From)
		annotateResolvedFieldReceiver(edge, fieldIndex, edge.To)
	}
}

func buildSameLineFieldIndex(em *tsemitter.NodeEmitter) map[string]string {
	index := map[string]string{}
	ambiguous := map[string]bool{}
	for _, edge := range em.Result.Edges {
		if edge == nil || !isSameLineFieldAnchor(edge.Kind) {
			continue
		}
		tn := basetypes.ToNodeFromID(edge.To)
		if !tn.IsResolved || tn.NodeKind != basetypes.KindField || tn.Name == "" {
			continue
		}
		key := fieldLineKey(edge.SourceFile, edge.Line, tn.Name)
		if prev, ok := index[key]; ok && prev != edge.To {
			ambiguous[key] = true
			continue
		}
		index[key] = edge.To
	}
	for key := range ambiguous {
		delete(index, key)
	}
	return index
}

func isSameLineFieldAnchor(kind basetypes.EdgeKind) bool {
	return kind == basetypes.EdgeReads || kind == basetypes.EdgeWrites
}

func resolveSameLineFieldEndpoint(id string, edge *basetypes.Edge, index map[string]string) string {
	if id == "" || !basetypes.IsUnresolvedTarget(id) {
		return id
	}
	tn := basetypes.ToNodeFromID(id)
	if tn.Name == "" || (tn.NodeKind != basetypes.KindFunction && tn.NodeKind != basetypes.KindVariable) {
		return id
	}
	if next := index[fieldLineKey(edge.SourceFile, edge.Line, tn.Name)]; next != "" {
		return next
	}
	return id
}

func resolveSameLineFieldTarget(id string, edge *basetypes.Edge, index map[string]string) string {
	if id == "" || !basetypes.IsUnresolvedTarget(id) {
		return id
	}
	tn := basetypes.ToNodeFromID(id)
	if tn.Name == "" || tn.NodeKind != basetypes.KindField {
		return id
	}
	if next := index[fieldLineKey(edge.SourceFile, edge.Line, tn.Name)]; next != "" {
		return next
	}
	return id
}

func isFieldValueSourceEdge(kind basetypes.EdgeKind) bool {
	return kind == basetypes.EdgeValueFlow || kind == basetypes.EdgeArgOf
}

func fieldLineKey(filePath string, line int, name string) string {
	return strings.Join([]string{filePath, intKey(line), name}, "\x00")
}
