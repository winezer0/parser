package cpp

import (
	"regexp"
	"sort"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var qtEmitRe = regexp.MustCompile(`\bemit\s+([A-Za-z_]\w*)\s*\(`)

// emitCppFrameworkEdges scans C++ framework semantics (Qt signals/slots, emit, Q_OBJECT, etc.)  C++ Qt /emitQ_OBJECT
func (h *CppHandler) emitCppFrameworkEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	result := em.Result
	root := em.Root
	h.markQtObjectClasses(root, src, result)
	hc, _ := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if hc != nil {
		h.emitQtSignalCalls(src, em, hc.functionBodies)
	}
}

// markQtObjectClasses scans class definitions, marks classes containing Q_OBJECT as Qt objects  Q_OBJECT  Qt
func (h *CppHandler) markQtObjectClasses(root *sitter.Node, src []byte, result *basetypes.ExtractionResult) {
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "class_specifier" || node.Type() == "struct_specifier" {
			if cppHasQtObjectMarker(node, node, src) {
				for i := 0; i < int(node.NamedChildCount()); i++ {
					child := node.NamedChild(i)
					if child != nil && child.Type() == "type_identifier" {
						className := child.Content(src)
						typeNodes := result.Nodes
						if result.FileFactIndex != nil {
							typeNodes = result.FileFactIndex.TypesNamed(className)
						}
						for _, n := range typeNodes {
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

// cppHasQtObjectMarker accepts a marker only in the current class's code.
func cppHasQtObjectMarker(node, owner *sitter.Node, src []byte) bool {
	if node == nil || cppNonCodeSyntax(node) {
		return false
	}
	if !node.Equal(owner) && (node.Type() == "class_specifier" || node.Type() == "struct_specifier") {
		return false
	}
	if node.NamedChildCount() == 0 {
		return node.Content(src) == "Q_OBJECT"
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if cppHasQtObjectMarker(node.NamedChild(i), owner, src) {
			return true
		}
	}
	return false
}

// emitQtSignalCalls uses regex to detect signal calls initiated by the emit keyword  emit
func (h *CppHandler) emitQtSignalCalls(src []byte, em *tsemitter.NodeEmitter, bodies *functions.FunctionBodyIndex) {
	result := em.Result
	lineIndex := newCppLineIndex(src)
	for _, m := range qtEmitRe.FindAllSubmatchIndex(src, -1) {
		occurrence := cppSyntaxNodeAt(em.Root, uint32(m[0]), uint32(m[1]))
		if occurrence == nil || cppNonCodeSyntax(occurrence) {
			continue
		}
		signalName := string(src[m[2]:m[3]])
		if signalName == "" {
			continue
		}
		line := lineIndex.LineAt(m[0])
		callerID := cppFactOwnerIDAt(occurrence, bodies, result)
		if callerID == "" {
			continue
		}
		toNode := basetypes.ToNode{
			Name:       signalName,
			NodeKind:   basetypes.KindMethod,
			Language:   basetypes.LanguageCpp,
			IsResolved: false,
		}
		col := m[0] - lineIndex.starts[line-1] + 1
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeEmits, Line: line, SourceCol: col, SourceNode: occurrence, Vias: []string{basetypes.ViaQtSignal}, Meta: map[string]any{basetypes.MetaSignalName: signalName}})
		result.AddEdge(edge)
	}
}

type cppLineIndex struct {
	starts []int
}

// newCppLineIndex builds newline offsets once for a source file.
func newCppLineIndex(src []byte) cppLineIndex {
	starts := []int{0}
	for offset, value := range src {
		if value == '\n' {
			starts = append(starts, offset+1)
		}
	}
	return cppLineIndex{starts: starts}
}

// LineAt returns the one-based source line containing a byte offset.
func (i cppLineIndex) LineAt(offset int) int {
	if len(i.starts) == 0 || offset <= 0 {
		return 1
	}
	return sort.Search(len(i.starts), func(index int) bool { return i.starts[index] > offset })
}

// cppSyntaxNodeAt returns the narrowest named node containing a source span.
func cppSyntaxNodeAt(node *sitter.Node, start, end uint32) *sitter.Node {
	if node == nil || node.StartByte() > start || node.EndByte() < end {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if child := cppSyntaxNodeAt(node.NamedChild(i), start, end); child != nil {
			return child
		}
	}
	return node
}

// cppNonCodeSyntax rejects signals spelled inside a comment or literal.
func cppNonCodeSyntax(node *sitter.Node) bool {
	for current := node; current != nil; current = current.Parent() {
		switch current.Type() {
		case "comment", "string_literal", "raw_string_literal", "char_literal", "preproc_def", "preproc_function_def":
			return true
		}
	}
	return false
}
