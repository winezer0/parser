package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitClassIndexSignature emits a class index signature field node
// index signature [key: string]: any allows dynamic property access, a potential type-safety escape point
// audit value: marks deserialization vulnerability entry points, prototype pollution risks
func (h *TSHandler) emitClassIndexSignature(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["idx.name"].Text
	def := m.Captures["idx.def"]
	if name == "" || def == nil {
		return
	}
	className := findEnclosingTSContainer(def.Node, src)
	meta := map[string]any{
		basetypes.MetaReceiver:   className,
		basetypes.MetaIsIndexSig: true,
	}
	if typeText := tsParamTypeRaw(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindField, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil}))
	if ownerID := tsIndexSignatureOwnerID(def.Node, className, em.Result); ownerID != "" {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	}
}

// tsIndexSignatureOwnerID binds the signature to the exact emitted container.
func tsIndexSignatureOwnerID(signature *sitter.Node, name string, result *basetypes.ExtractionResult) string {
	for ancestor := signature.Parent(); ancestor != nil; ancestor = ancestor.Parent() {
		if ancestor.Type() != "class_declaration" && ancestor.Type() != "interface_declaration" {
			continue
		}
		line := int(ancestor.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(ancestor.StartPoint().Column)
		for _, node := range result.Nodes {
			if node != nil && (node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface) && node.Name == name && node.StartLine == line && node.StartCol == col {
				return node.ID
			}
		}
		return ""
	}
	return ""
}
