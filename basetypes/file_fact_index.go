package basetypes

import (
	"sort"
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// FileFactIndex stores read-only lookup tables for one extracted file.
// A staging index is available to optional stages; the published index is
// rebuilt after all stages so late nodes and edges are never omitted.
// Its candidates are slices because same-name symbols and receiver overloads
// must remain observable to later resolution logic.
type FileFactIndex struct {
	FuncRanges              *FuncRangeIndex
	Syntax                  *SyntaxFacts
	Flow                    *FlowFacts
	NodeByID                map[string]*Node
	FunctionsByID           map[string]*Node
	FunctionsByName         map[string][]*Node
	FunctionsByStartLine    map[int][]*Node
	FunctionNodes           []*Node
	FieldNodes              []*Node
	TypeNodes               []*Node
	ReceiversByFunction     map[string][]string
	ParamsByOwner           map[string][]*Node
	ParamsByOwnerAndName    map[string][]*Node
	FieldsByReceiverAndName map[string][]*Node
	TypesByName             map[string][]*Node
	EdgesByKindAndOwner     map[string][]*Edge
	CallsByLine             map[int][]*Edge
	NewlineOffsets          []int
}

// FreezeFlowFacts publishes a read-only flow snapshot on the file index.
func (i *FileFactIndex) FreezeFlowFacts(builder *FlowFactBuilder) {
	if i == nil {
		return
	}
	i.Flow = builder.Snapshot()
}

// FreezeImportFacts publishes the normalized import facts on the syntax view.
func (i *FileFactIndex) FreezeImportFacts(bindings []ImportBindingFact) {
	if i == nil || i.Syntax == nil {
		return
	}
	i.Syntax.FreezeImports(bindings)
}

const fileAnalysisIndexSeparator = "\x00"

// BuildFileFactIndex builds the immutable lookup tables for one result.
func BuildFileFactIndex(result *ExtractionResult) *FileFactIndex {
	return BuildFileFactIndexWithSource(result, nil)
}

// BuildFileFactIndexWithSource builds immutable lookup tables and source offsets for one result.
func BuildFileFactIndexWithSource(result *ExtractionResult, source []byte) *FileFactIndex {
	return BuildFileFactIndexWithSourceAndRoot(result, source, nil)
}

// BuildFileFactIndexWithSourceAndRoot builds all currently available syntax and
// structural facts for one file without retaining the source bytes.
func BuildFileFactIndexWithSourceAndRoot(result *ExtractionResult, source []byte, root *sitter.Node) *FileFactIndex {
	if result == nil {
		return nil
	}
	index := &FileFactIndex{
		FuncRanges:              BuildFuncRangeIndex(result),
		Syntax:                  BuildSyntaxFacts(result, source, root),
		NodeByID:                make(map[string]*Node),
		FunctionsByID:           make(map[string]*Node),
		FunctionsByName:         make(map[string][]*Node),
		FunctionsByStartLine:    make(map[int][]*Node),
		ReceiversByFunction:     make(map[string][]string),
		ParamsByOwner:           make(map[string][]*Node),
		ParamsByOwnerAndName:    make(map[string][]*Node),
		FieldsByReceiverAndName: make(map[string][]*Node),
		TypesByName:             make(map[string][]*Node),
		EdgesByKindAndOwner:     make(map[string][]*Edge),
		CallsByLine:             make(map[int][]*Edge),
		NewlineOffsets:          buildNewlineOffsets(source),
	}
	for _, node := range result.Nodes {
		index.addNode(node)
	}
	index.addParamOwners(result.Edges)
	index.addEdgeOwners(result.Edges)
	return index
}

// FinalizeFileFactIndex rebuilds the file index from the complete extraction
// result and publishes the collected flow facts in the same snapshot.
func FinalizeFileFactIndex(result *ExtractionResult, source []byte, root *sitter.Node, builder *FlowFactBuilder) *FileFactIndex {
	index := BuildFileFactIndexWithSourceAndRoot(result, source, root)
	index.FreezeFlowFacts(builder)
	return index
}

// addNode adds one node while preserving insertion order for ambiguous names.
func (i *FileFactIndex) addNode(node *Node) {
	if i == nil || node == nil {
		return
	}
	if node.ID != "" {
		i.NodeByID[node.ID] = node
	}
	if isFunctionNode(node) {
		i.FunctionsByID[node.ID] = node
		i.FunctionNodes = append(i.FunctionNodes, node)
		i.FunctionsByStartLine[node.StartLine] = append(i.FunctionsByStartLine[node.StartLine], node)
		if node.Name != "" {
			i.FunctionsByName[node.Name] = append(i.FunctionsByName[node.Name], node)
		}
		if receiver := nodeReceiver(node); receiver != "" {
			i.ReceiversByFunction[node.ID] = appendUniqueString(i.ReceiversByFunction[node.ID], receiver)
		}
	}
	if isFieldNode(node) {
		i.FieldNodes = append(i.FieldNodes, node)
	}
	if receiver := nodeReceiver(node); receiver != "" && isFieldNode(node) {
		key := fileAnalysisKey(receiver, node.Name)
		i.FieldsByReceiverAndName[key] = append(i.FieldsByReceiverAndName[key], node)
	}
	if node.Name != "" && isTypeNode(node) {
		i.TypeNodes = append(i.TypeNodes, node)
		i.TypesByName[node.Name] = append(i.TypesByName[node.Name], node)
	}
}

// addParamOwners indexes parameter nodes by their param_of owner edge.
func (i *FileFactIndex) addParamOwners(edges []*Edge) {
	if i == nil {
		return
	}
	for _, edge := range edges {
		if edge == nil || edge.Kind != EdgeParamOf {
			continue
		}
		param := i.NodeByID[edge.From]
		if param == nil || param.Kind != KindParam || param.Name == "" {
			continue
		}
		key := fileAnalysisKey(edge.To, param.Name)
		i.ParamsByOwnerAndName[key] = append(i.ParamsByOwnerAndName[key], param)
		i.ParamsByOwner[edge.To] = append(i.ParamsByOwner[edge.To], param)
	}
}

// addEdgeOwners indexes edges by kind and their owning target node.
func (i *FileFactIndex) addEdgeOwners(edges []*Edge) {
	if i == nil {
		return
	}
	for _, edge := range edges {
		if edge == nil || edge.Kind == "" || edge.To == "" {
			continue
		}
		key := fileAnalysisKey(string(edge.Kind), edge.To)
		i.EdgesByKindAndOwner[key] = append(i.EdgesByKindAndOwner[key], edge)
		if edge.Kind == EdgeCalls {
			i.CallsByLine[edge.Line] = append(i.CallsByLine[edge.Line], edge)
		}
	}
}

// Node returns a node by its stable ID.
func (i *FileFactIndex) Node(id string) *Node {
	if i == nil {
		return nil
	}
	return i.NodeByID[id]
}

// FunctionsNamed returns all same-name function and method candidates.
func (i *FileFactIndex) FunctionsNamed(name string) []*Node {
	if i == nil {
		return nil
	}
	return i.FunctionsByName[name]
}

// FunctionsAtStartLine returns function candidates beginning at one source line.
func (i *FileFactIndex) FunctionsAtStartLine(line int) []*Node {
	if i == nil {
		return nil
	}
	return i.FunctionsByStartLine[line]
}

// CallsAtLine returns call edges emitted at one source line.
func (i *FileFactIndex) CallsAtLine(line int) []*Edge {
	if i == nil {
		return nil
	}
	return i.CallsByLine[line]
}

// LineAtOffset converts a zero-based source byte offset to a one-based line number.
func (i *FileFactIndex) LineAtOffset(offset int) int {
	if i == nil || offset < 0 {
		return 0
	}
	line := sort.Search(len(i.NewlineOffsets), func(index int) bool {
		return i.NewlineOffsets[index] > offset
	})
	if line == 0 {
		return 1
	}
	return line
}

// Receiver returns the unique receiver for a function, or an empty string when ambiguous.
func (i *FileFactIndex) Receiver(functionID string) string {
	if i == nil || len(i.ReceiversByFunction[functionID]) != 1 {
		return ""
	}
	return i.ReceiversByFunction[functionID][0]
}

// Params returns all parameters with the given owner and source name.
func (i *FileFactIndex) Params(ownerID, name string) []*Node {
	if i == nil {
		return nil
	}
	return i.ParamsByOwnerAndName[fileAnalysisKey(ownerID, name)]
}

// ParamsForOwner returns all parameters belonging to one owner in source order.
func (i *FileFactIndex) ParamsForOwner(ownerID string) []*Node {
	if i == nil {
		return nil
	}
	return i.ParamsByOwner[ownerID]
}

// Fields returns all fields matching a receiver and source name.
func (i *FileFactIndex) Fields(receiver, name string) []*Node {
	if i == nil {
		return nil
	}
	return i.FieldsByReceiverAndName[fileAnalysisKey(receiver, name)]
}

// TypesNamed returns all type candidates with the given source name.
func (i *FileFactIndex) TypesNamed(name string) []*Node {
	if i == nil {
		return nil
	}
	return i.TypesByName[name]
}

// EdgesForOwner returns edges of one kind whose target is the owner node.
func (i *FileFactIndex) EdgesForOwner(kind EdgeKind, ownerID string) []*Edge {
	if i == nil {
		return nil
	}
	return i.EdgesByKindAndOwner[fileAnalysisKey(string(kind), ownerID)]
}

// buildNewlineOffsets builds source line-start offsets for framework scanners.
func buildNewlineOffsets(source []byte) []int {
	if len(source) == 0 {
		return nil
	}
	offsets := []int{0}
	for offset, value := range source {
		if value == '\n' && offset+1 < len(source) {
			offsets = append(offsets, offset+1)
		}
	}
	return offsets
}

// fileAnalysisKey creates a collision-resistant key for two source names.
func fileAnalysisKey(left, right string) string {
	return left + fileAnalysisIndexSeparator + right
}

// nodeReceiver returns the declared receiver or owner type of a member node.
func nodeReceiver(node *Node) string {
	if node == nil {
		return ""
	}
	if node.Meta == nil {
		return strings.TrimSpace(node.TypeName)
	}
	if receiver, ok := node.Meta[MetaReceiver].(string); ok && strings.TrimSpace(receiver) != "" {
		return strings.TrimSpace(receiver)
	}
	return strings.TrimSpace(node.TypeName)
}

// isFieldNode reports whether a node contributes a field lookup entry.
func isFieldNode(node *Node) bool {
	return node != nil && (node.Kind == KindField || node.Kind == KindConstant)
}

// isTypeNode reports whether a node contributes a type lookup entry.
func isTypeNode(node *Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case KindType, KindInterface:
		return true
	default:
		return false
	}
}

// appendUniqueString appends a receiver only once.
func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
