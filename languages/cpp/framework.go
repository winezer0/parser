package cpp

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var qtEmitRe = regexp.MustCompile(`\bemit\s+([A-Za-z_]\w*)\s*\(`)

// emitCppFrameworkEdges scans C++ framework semantics (Qt signals/slots, emit, Q_OBJECT, etc.)  C++ Qt /emitQ_OBJECT
func (h *CppHandler) emitCppFrameworkEdges(src []byte, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	root := em.Root
	funcRanges := buildFuncRanges(result)
	h.markQtObjectClasses(root, src, result)
	h.emitQtSignalCalls(src, filePath, result, funcRanges)
}

// markQtObjectClasses scans class definitions, marks classes containing Q_OBJECT as Qt objects  Q_OBJECT  Qt
func (h *CppHandler) markQtObjectClasses(root *sitter.Node, src []byte, result *basetypes.ExtractionResult) {
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "class_specifier" || node.Type() == "struct_specifier" {
			content := node.Content(src)
			if strings.Contains(content, "Q_OBJECT") {
				for i := 0; i < int(node.NamedChildCount()); i++ {
					child := node.NamedChild(i)
					if child != nil && child.Type() == "type_identifier" {
						className := child.Content(src)
						for _, n := range result.Nodes {
							if n.Name == className && (n.Kind == basetypes.KindType) {
								if n.Meta == nil {
									n.Meta = map[string]any{}
								}
								n.Meta[basetypes.MetaQtObject] = true
							}
						}
					}
				}
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
}

// emitQtSignalCalls uses regex to detect signal calls initiated by the emit keyword  emit
func (h *CppHandler) emitQtSignalCalls(src []byte, filePath string, result *basetypes.ExtractionResult, funcRanges []funcRange) {
	for _, m := range qtEmitRe.FindAllSubmatchIndex(src, -1) {
		signalName := string(src[m[2]:m[3]])
		if signalName == "" {
			continue
		}
		line := 1
		for i := 0; i < m[0] && i < len(src); i++ {
			if src[i] == '\n' {
				line++
			}
		}
		callerID := findEnclosingFunc(funcRanges, line)
		if callerID == "" {
			continue
		}
		toNode := basetypes.ToNode{
			Name:       signalName,
			NodeKind:   basetypes.KindMethod,
			Language:   basetypes.LanguageCpp,
			IsResolved: false,
		}
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeEmits, filePath, line)
		edge.Via = basetypes.ViaQtSignal
		edge.Meta = map[string]any{basetypes.MetaSignalName: signalName}
		result.AddEdge(edge)
	}
}

// cppFrameworkSuppressionIdents returns the C++ framework suppression identifier set  C++
func cppFrameworkSuppressionIdents() map[string]map[string]bool {
	return map[string]map[string]bool{
		"qt": {
			"Q_OBJECT": true, "Q_SIGNAL": true, "Q_SLOT": true,
			"Q_PROPERTY": true, "Q_INVOKABLE": true, "Q_ENUM": true,
			"Q_FLAG": true, "Q_DECLARE_FLAGS": true, "Q_DECLARE_OPERATORS_FOR_FLAGS": true,
			"Q_GADGET": true, "Q_NAMESPACE": true, "Q_NAMESPACE_EXPORT": true,
			"signals": true, "slots": true, "emit": true, "Q_SIGNALS": true, "Q_SLOTS": true,
		},
	}
}
