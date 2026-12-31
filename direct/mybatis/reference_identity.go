package mybatis

import "github.com/winezer0/parser/basetypes"

type referenceIdentity struct {
	kind            basetypes.NodeKind
	namespace, name string
}

// myBatisReferenceToNode preserves qualified namespaces while leaving unproved references unresolved.
func myBatisReferenceToNode(namespace, reference string, kind basetypes.NodeKind, pc *basetypes.ParserContext) basetypes.ToNode {
	namespace, name := myBatisSplitRefID(namespace, reference)
	target := basetypes.ToNode{NodeKind: kind, Name: name, PkgName: namespace, Language: "mybatis"}
	basetypes.ApplyParserContextToToNode(&target, pc)
	return target
}

// bindLocalReferences joins mapper references only to a unique exact namespace and symbol identity.
func (s *myBatisExtractionState) bindLocalReferences() {
	nodes := make(map[referenceIdentity]string)
	ambiguous := make(map[referenceIdentity]bool)
	for _, node := range s.result.Nodes {
		key := referenceIdentity{node.Kind, node.PkgName, node.Name}
		if previous := nodes[key]; previous != "" && previous != node.ID {
			ambiguous[key] = true
		}
		nodes[key] = node.ID
	}
	for _, edge := range s.result.Edges {
		if edge.Kind != basetypes.EdgeReferences {
			continue
		}
		target, unresolved := edge.UnresolvedTargetInfo()
		if !unresolved {
			continue
		}
		key := referenceIdentity{target.NodeKind, target.PkgName, target.Name}
		if id := nodes[key]; id != "" && !ambiguous[key] {
			edge.SetTargetID(id)
		}
	}
}
