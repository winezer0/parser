package endpoints

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

type localBindingKey struct {
	kind      basetypes.NodeKind
	name      string
	filePath  string
	startLine int
	startCol  int
	posIndex  int
}

type localBindingIndex struct {
	exact     map[localBindingKey]string
	line      map[localBindingKey]string
	ambiguous map[localBindingKey]bool
}

// ResolveFileLocalBindings binds local variable and parameter endpoints to declarations in the file.
func ResolveFileLocalBindings(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	rewrites := normalizeLocalBindingNodes(em)
	index := buildLocalBindingIndex(em)
	rewrite := func(id string) string {
		return resolveLocalBindingEndpoint(id, em.Result.EndpointIdentity(id), rewrites, index)
	}
	for _, node := range em.Result.Nodes {
		if node != nil {
			basetypes.RewriteValueBindingReferences(node.Meta, rewrite)
		}
	}
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		edge.SetSourceID(resolveLocalBindingEndpoint(edge.From, em.Result.EdgeSourceIdentity(edge), rewrites, index))
		edge.SetTargetID(resolveLocalBindingEndpoint(edge.To, em.Result.EdgeTargetIdentity(edge), rewrites, index))
		basetypes.RewriteValueBindingReferences(edge.Meta, rewrite)
	}
}

func normalizeLocalBindingNodes(em *tsemitter.NodeEmitter) map[string]string {
	rewrites := make(map[string]string)
	for _, node := range em.Result.Nodes {
		if !isCurrentFileLocalBinding(node, em.FilePath) {
			continue
		}
		tn := em.Result.EndpointIdentity(node.ID)
		if tn.IsResolved {
			continue
		}
		newID := resolvedLocalBindingID(node, tn, em)
		if newID == "" || newID == node.ID {
			continue
		}
		rewrites[node.ID] = newID
		node.ID = newID
	}
	return rewrites
}

func buildLocalBindingIndex(em *tsemitter.NodeEmitter) *localBindingIndex {
	index := newLocalBindingIndex()
	for _, node := range em.Result.Nodes {
		if !isCurrentFileLocalBinding(node, em.FilePath) {
			continue
		}
		tn := em.Result.EndpointIdentity(node.ID)
		index.add(localBindingKeyOf(tn, node), node.ID)
	}
	return index
}

// resolveLocalBindingEndpoint preserves materialized nodes and looks up provisional binding facts.
func resolveLocalBindingEndpoint(id string, tn basetypes.ToNode, rewrites map[string]string, index *localBindingIndex) string {
	if id == "" {
		return id
	}
	if next, ok := rewrites[id]; ok {
		return next
	}
	if tn.IsResolved || !isLocalBindingKind(tn.NodeKind) {
		return id
	}
	if next := index.resolve(localBindingKeyOf(tn, nil)); next != "" {
		return next
	}
	return id
}

func newLocalBindingIndex() *localBindingIndex {
	return &localBindingIndex{
		exact:     make(map[localBindingKey]string),
		line:      make(map[localBindingKey]string),
		ambiguous: make(map[localBindingKey]bool),
	}
}

func (idx *localBindingIndex) add(key localBindingKey, id string) {
	idx.exact[key] = id
	lineKey := key.withoutColumn()
	if prev, ok := idx.line[lineKey]; ok && prev != id {
		idx.ambiguous[lineKey] = true
		return
	}
	idx.line[lineKey] = id
}

func (idx *localBindingIndex) resolve(key localBindingKey) string {
	if id, ok := idx.exact[key]; ok {
		return id
	}
	lineKey := key.withoutColumn()
	if idx.ambiguous[lineKey] {
		return ""
	}
	return idx.line[lineKey]
}

func (key localBindingKey) withoutColumn() localBindingKey {
	key.startCol = 0
	return key
}

func resolvedLocalBindingID(node *basetypes.Node, parsed basetypes.ToNode, em *tsemitter.NodeEmitter) string {
	tn := parsed
	tn.ID = ""
	tn.IsResolved = true
	tn.NodeKind = node.Kind
	tn.Name = node.Name
	tn.FilePath = nonEmpty(node.FilePath, tn.FilePath)
	tn.StartLine = nonZero(node.StartLine, tn.StartLine)
	tn.StartCol = nonZero(node.StartCol, tn.StartCol)
	tn.PkgName = nonEmpty(node.PkgName, tn.PkgName)
	tn.TypeName = nonEmpty(node.TypeName, tn.TypeName)
	tn.QualName = nonEmpty(node.QualName, tn.QualName)
	tn.Language = nonEmpty(node.Language, tn.Language)
	tn.RepoPrefix = nonEmpty(node.RepoPrefix, tn.RepoPrefix)
	tn.WorkspaceID = nonEmpty(node.WorkspaceID, tn.WorkspaceID)
	tn.ProjectID = nonEmpty(node.ProjectID, tn.ProjectID)
	tn.ArgCount = node.ArgCount
	return em.ToNodeID(tn)
}

func isCurrentFileLocalBinding(node *basetypes.Node, filePath string) bool {
	if node == nil || !isLocalBindingKind(node.Kind) {
		return false
	}
	return node.FilePath == "" || node.FilePath == filePath
}

func isLocalBindingKind(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindParam || kind == basetypes.KindLocal
}

func localBindingKeyOf(tn basetypes.ToNode, node *basetypes.Node) localBindingKey {
	key := localBindingKey{
		kind:      tn.NodeKind,
		name:      tn.Name,
		filePath:  tn.FilePath,
		startLine: tn.StartLine,
		startCol:  tn.StartCol,
		posIndex:  tn.PosIndex,
	}
	if node == nil {
		return key
	}
	key.kind = node.Kind
	key.name = node.Name
	key.filePath = nonEmpty(node.FilePath, key.filePath)
	key.startLine = nonZero(node.StartLine, key.startLine)
	key.startCol = nonZero(node.StartCol, key.startCol)
	return key
}

func nonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func nonZero(value, fallback int) int {
	if value != 0 {
		return value
	}
	return fallback
}
