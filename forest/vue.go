package forest

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
	javascriptGrammar "github.com/winezer0/parser/tsitter/javascript"
)

// extractVueScript extracts JavaScript method signatures embedded in Vue script blocks.
func (e *Extractor) extractVueScript(root *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if root == nil {
		return
	}
	for _, script := range vueScriptNodes(root) {
		raw := vueRawText(script)
		if raw == nil {
			continue
		}
		scriptSrc := []byte(raw.Content(src))
		result, err := javascript.NewJavaScriptExtractor().Extract(em.FilePath, scriptSrc, em.Context)
		if err != nil {
			continue
		}
		emitVueComponent(em, scriptSrc, result, int(raw.StartPoint().Row))
	}
}

// vueScriptNodes returns the script elements in document order.
func vueScriptNodes(root *sitter.Node) []*sitter.Node {
	var scripts []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "script_element" {
			scripts = append(scripts, node)
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
	return scripts
}

// vueRawText returns the JavaScript text child of a Vue script element.
func vueRawText(script *sitter.Node) *sitter.Node {
	if script == nil {
		return nil
	}
	for i := 0; i < int(script.NamedChildCount()); i++ {
		child := script.NamedChild(i)
		if child != nil && child.Type() == "raw_text" {
			return child
		}
	}
	return nil
}

// emitVueComponent transfers relevant JavaScript symbols into the Vue file graph.
func emitVueComponent(em *tsemitter.NodeEmitter, src []byte, result *basetypes.ExtractionResult, lineOffset int) {
	if result == nil {
		return
	}
	if component := findVueComponent(src); component.name != "" {
		emitVueComponentType(em, component.name, lineOffset+component.startLine, lineOffset+component.endLine)
		emitVueComponentMethods(em, result, lineOffset, component.name)
		return
	}
	emitVueComponentMethods(em, result, lineOffset, "")
}

// emitVueComponentMethods transfers JavaScript object methods into the Vue graph.
func emitVueComponentMethods(em *tsemitter.NodeEmitter, result *basetypes.ExtractionResult, lineOffset int, componentName string) {
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindMethod {
			continue
		}
		if node.Name == "" || node.Name == "constructor" {
			continue
		}
		emitVueComponentMethod(em, node, lineOffset, componentName)
	}
}

// emitVueComponentType emits the default component type and its definition edge.
func emitVueComponentType(em *tsemitter.NodeEmitter, name string, startLine, endLine int) {
	node := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: startLine, StartCol: 0, EndLine: endLine, EndCol: 0})
	if !em.TryAddID(node.ID) {
		return
	}
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
}

// emitVueComponentMethod emits a method with its signature and component membership.
func emitVueComponentMethod(em *tsemitter.NodeEmitter, source *basetypes.Node, lineOffset int, componentName string) {
	if source == nil {
		return
	}
	startLine := lineOffset + source.StartLine
	endLine := lineOffset + source.EndLine
	meta := cloneVueMeta(source.Meta)
	if componentName != "" {
		meta[basetypes.MetaReceiver] = componentName
	}
	typeName := componentName
	node := em.Node(tsemitter.NodeSpec{
		Kind:      basetypes.KindMethod,
		Name:      source.Name,
		StartLine: startLine,
		StartCol:  source.StartCol,
		EndLine:   endLine,
		EndCol:    source.EndCol,
		TypeName:  typeName,
		Meta:      meta,
		ArgCount:  source.ArgCount,
	})
	if !em.TryAddID(node.ID) {
		return
	}
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	ownerID := em.FindNodeID(basetypes.KindType, componentName)
	if ownerID == "" {
		return
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: startLine}))
}

type vueComponentSpec struct {
	name      string
	startLine int
	endLine   int
}

// findVueComponent extracts the default component name and object range from JavaScript AST.
func findVueComponent(src []byte) vueComponentSpec {
	tree, err := prequery.ParseFile(src, javascriptGrammar.GetLanguage())
	if err != nil {
		return vueComponentSpec{}
	}
	defer tree.Close()
	var find func(*sitter.Node) vueComponentSpec
	find = func(node *sitter.Node) vueComponentSpec {
		if node == nil {
			return vueComponentSpec{}
		}
		if node.Type() == "export_statement" {
			if object := vueExportObject(node); object != nil {
				return vueComponentSpec{
					name:      vueComponentName(object, src),
					startLine: int(object.StartPoint().Row) + 1,
					endLine:   int(object.EndPoint().Row) + 1,
				}
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if component := find(node.NamedChild(i)); component.name != "" {
				return component
			}
		}
		return vueComponentSpec{}
	}
	return find(tree.RootNode())
}

// vueExportObject finds the object expression in an export default statement.
func vueExportObject(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "object" {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if object := vueExportObject(node.NamedChild(i)); object != nil {
			return object
		}
	}
	return nil
}

// vueComponentName reads the component name property from the exported object.
func vueComponentName(object *sitter.Node, src []byte) string {
	if object == nil {
		return ""
	}
	for i := 0; i < int(object.NamedChildCount()); i++ {
		pair := object.NamedChild(i)
		if pair == nil || pair.Type() != "pair" {
			continue
		}
		key := pair.ChildByFieldName("key")
		value := pair.ChildByFieldName("value")
		if key == nil || value == nil || strings.TrimSpace(key.Content(src)) != "name" {
			continue
		}
		return strings.Trim(strings.TrimSpace(value.Content(src)), "\"'")
	}
	return ""
}

// cloneVueMeta copies source metadata before adding the component receiver.
func cloneVueMeta(source map[string]any) map[string]any {
	meta := make(map[string]any, len(source)+1)
	for key, value := range source {
		meta[key] = value
	}
	return meta
}
