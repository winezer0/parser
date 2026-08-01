package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitConstructorParamProp emits a constructor parameter property field node
// TypeScript constructor(public name: string) implicitly declares the parameter as a class field
// audit value: sensitive data implicit holding, taint propagation chain break detection
func (h *TSHandler) emitConstructorParamProp(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["param_prop.name"].Text
	def := m.Captures["param_prop.def"]
	if name == "" || def == nil {
		return
	}
	className := findEnclosingTSContainer(def.Node, src)
	meta := map[string]any{
		basetypes.MetaReceiver:           className,
		basetypes.MetaIsConstructorParam: true,
	}
	if v := tsExtractVisibility(def.Node, src); v != "" {
		meta[basetypes.MetaVisibility] = v
	}
	if typeText := extractTSParamType(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindField, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil}))
	typeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	em.Result.AddEdge(em.PrepareEdge(basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)))
}

// extractTSParamType extracts type text from a required_parameter node
func extractTSParamType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	return strings.TrimSpace(typeNode.Content(src))
}
