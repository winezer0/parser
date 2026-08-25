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
	funcRanges              *FuncRangeIndex
	syntax                  *SyntaxFacts
	flow                    *FlowFacts
	nodeByID                map[string]*Node
	functionsByID           map[string]*Node
	functionsByName         map[string][]*Node
	functionsByStartLine    map[int][]*Node
	functionNodes           []*Node
	fieldNodes              []*Node
	typeNodes               []*Node
	receiversByFunction     map[string][]string
	paramsByOwner           map[string][]*Node
	paramsByOwnerAndName    map[string][]*Node
	fieldsByReceiverAndName map[string][]*Node
	typesByName             map[string][]*Node
	edgesByKindAndOwner     map[string][]*Edge
	callsByLine             map[int][]*Edge
	newlineOffsets          []int
}

// FileFactIndexBuilder owns the mutable staging lifecycle for one file.
// Its view is exposed to stages only until Freeze is called.
type FileFactIndexBuilder struct {
	index  *FileFactIndex
	frozen bool
}

// NewFileFactIndexBuilder creates a file-local staging builder.
func NewFileFactIndexBuilder(result *ExtractionResult, source []byte, root *sitter.Node) *FileFactIndexBuilder {
	return &FileFactIndexBuilder{index: BuildFileFactIndexWithSourceAndRoot(result, source, root)}
}

// View returns the current staging view for the current file.
func (b *FileFactIndexBuilder) View() *FileFactIndex {
	if b == nil {
		return nil
	}
	return b.index
}

// Rebuild replaces all structural facts from the complete file result while
// reusing the syntax facts built for this parse.
func (b *FileFactIndexBuilder) Rebuild(result *ExtractionResult, source []byte) {
	if b == nil || b.frozen || b.index == nil {
		return
	}
	b.index.rebuildStructural(result, source)
	b.index.syntax.refreshDeclarations(result)
}

// Freeze publishes the file-atomic read-only snapshot.
func (b *FileFactIndexBuilder) Freeze(flowBuilder *FlowFactBuilder, imports []ImportBindingFact) *FileFactIndex {
	if b == nil || b.index == nil {
		return nil
	}
	if !b.frozen {
		b.index.flow = flowBuilder.Snapshot()
		if b.index.syntax != nil {
			b.index.syntax.freezeImports(imports)
		}
		b.frozen = true
	}
	return b.index
}

// SyntaxFacts returns the immutable syntax fact view.
func (i *FileFactIndex) SyntaxFacts() *SyntaxFacts {
	if i == nil {
		return nil
	}
	return i.syntax
}

// FlowFacts returns the immutable flow fact snapshot.
func (i *FileFactIndex) FlowFacts() *FlowFacts {
	if i == nil {
		return nil
	}
	return i.flow
}

// FuncRanges returns the immutable function range index.
func (i *FileFactIndex) FuncRanges() *FuncRangeIndex {
	if i == nil {
		return nil
	}
	return i.funcRanges
}

func copyNodes(values []*Node) []*Node { return append([]*Node(nil), values...) }
func copyEdges(values []*Edge) []*Edge { return append([]*Edge(nil), values...) }

// Functions returns all function and method nodes in source order.
func (i *FileFactIndex) Functions() []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.functionNodes)
}

// FieldsAll returns all field nodes in source order.
func (i *FileFactIndex) FieldsAll() []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.fieldNodes)
}

// TypesAll returns all type nodes in source order.
func (i *FileFactIndex) TypesAll() []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.typeNodes)
}

// FieldsByReceiver returns a copy of the receiver-field candidate map.
func (i *FileFactIndex) FieldsByReceiver() map[string][]*Node {
	if i == nil {
		return nil
	}
	return copyNodeMap(i.fieldsByReceiverAndName)
}

// ParamsByOwners returns a copy of the owner-parameter candidate map.
func (i *FileFactIndex) ParamsByOwners() map[string][]*Node {
	if i == nil {
		return nil
	}
	return copyNodeMap(i.paramsByOwner)
}

// TypeNames returns all type names present in this file.
func (i *FileFactIndex) TypeNames() []string {
	if i == nil {
		return nil
	}
	names := make([]string, 0, len(i.typesByName))
	for name := range i.typesByName {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func copyNodeMap(values map[string][]*Node) map[string][]*Node {
	if values == nil {
		return nil
	}
	result := make(map[string][]*Node, len(values))
	for key, nodes := range values {
		result[key] = copyNodes(nodes)
	}
	return result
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
		syntax:                  BuildSyntaxFacts(result, source, root),
		nodeByID:                make(map[string]*Node),
		functionsByID:           make(map[string]*Node),
		functionsByName:         make(map[string][]*Node),
		functionsByStartLine:    make(map[int][]*Node),
		receiversByFunction:     make(map[string][]string),
		paramsByOwner:           make(map[string][]*Node),
		paramsByOwnerAndName:    make(map[string][]*Node),
		fieldsByReceiverAndName: make(map[string][]*Node),
		typesByName:             make(map[string][]*Node),
		edgesByKindAndOwner:     make(map[string][]*Edge),
		callsByLine:             make(map[int][]*Edge),
	}
	index.rebuildStructural(result, source)
	return index
}

func (i *FileFactIndex) rebuildStructural(result *ExtractionResult, source []byte) {
	if i == nil || result == nil {
		return
	}
	if i.nodeByID == nil {
		i.nodeByID = make(map[string]*Node)
	}
	if i.functionsByID == nil {
		i.functionsByID = make(map[string]*Node)
	}
	if i.functionsByName == nil {
		i.functionsByName = make(map[string][]*Node)
	}
	if i.functionsByStartLine == nil {
		i.functionsByStartLine = make(map[int][]*Node)
	}
	if i.receiversByFunction == nil {
		i.receiversByFunction = make(map[string][]string)
	}
	if i.paramsByOwner == nil {
		i.paramsByOwner = make(map[string][]*Node)
	}
	if i.paramsByOwnerAndName == nil {
		i.paramsByOwnerAndName = make(map[string][]*Node)
	}
	if i.fieldsByReceiverAndName == nil {
		i.fieldsByReceiverAndName = make(map[string][]*Node)
	}
	if i.typesByName == nil {
		i.typesByName = make(map[string][]*Node)
	}
	if i.edgesByKindAndOwner == nil {
		i.edgesByKindAndOwner = make(map[string][]*Edge)
	}
	if i.callsByLine == nil {
		i.callsByLine = make(map[int][]*Edge)
	}
	clear(i.nodeByID)
	clear(i.functionsByID)
	clear(i.functionsByName)
	clear(i.functionsByStartLine)
	clear(i.receiversByFunction)
	clear(i.paramsByOwner)
	clear(i.paramsByOwnerAndName)
	clear(i.fieldsByReceiverAndName)
	clear(i.typesByName)
	clear(i.edgesByKindAndOwner)
	clear(i.callsByLine)
	clearNodeSlice(i.functionNodes)
	clearNodeSlice(i.fieldNodes)
	clearNodeSlice(i.typeNodes)
	i.functionNodes = i.functionNodes[:0]
	i.fieldNodes = i.fieldNodes[:0]
	i.typeNodes = i.typeNodes[:0]
	i.funcRanges = BuildFuncRangeIndex(result)
	i.newlineOffsets = buildNewlineOffsets(source)
	for _, node := range result.Nodes {
		i.addNode(node)
	}
	i.addParamOwners(result.Edges)
	i.addEdgeOwners(result.Edges)
}

func clearNodeSlice(nodes []*Node) {
	for index := range nodes {
		nodes[index] = nil
	}
}

// addNode adds one node while preserving insertion order for ambiguous names.
func (i *FileFactIndex) addNode(node *Node) {
	if i == nil || node == nil {
		return
	}
	if node.ID != "" {
		i.nodeByID[node.ID] = node
	}
	if isFunctionNode(node) {
		i.functionsByID[node.ID] = node
		i.functionNodes = append(i.functionNodes, node)
		i.functionsByStartLine[node.StartLine] = append(i.functionsByStartLine[node.StartLine], node)
		if node.Name != "" {
			i.functionsByName[node.Name] = append(i.functionsByName[node.Name], node)
		}
		if receiver := nodeReceiver(node); receiver != "" {
			i.receiversByFunction[node.ID] = appendUniqueString(i.receiversByFunction[node.ID], receiver)
		}
	}
	if isFieldNode(node) {
		i.fieldNodes = append(i.fieldNodes, node)
	}
	if receiver := nodeReceiver(node); receiver != "" && isFieldNode(node) {
		key := fileAnalysisKey(receiver, node.Name)
		i.fieldsByReceiverAndName[key] = append(i.fieldsByReceiverAndName[key], node)
	}
	if node.Name != "" && isTypeNode(node) {
		i.typeNodes = append(i.typeNodes, node)
		i.typesByName[node.Name] = append(i.typesByName[node.Name], node)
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
		param := i.nodeByID[edge.From]
		if param == nil || param.Kind != KindParam || param.Name == "" {
			continue
		}
		key := fileAnalysisKey(edge.To, param.Name)
		i.paramsByOwnerAndName[key] = append(i.paramsByOwnerAndName[key], param)
		i.paramsByOwner[edge.To] = append(i.paramsByOwner[edge.To], param)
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
		i.edgesByKindAndOwner[key] = append(i.edgesByKindAndOwner[key], edge)
		if edge.Kind == EdgeCalls {
			i.callsByLine[edge.Line] = append(i.callsByLine[edge.Line], edge)
		}
	}
}

// Node returns a node by its stable ID.
func (i *FileFactIndex) Node(id string) *Node {
	if i == nil {
		return nil
	}
	return i.nodeByID[id]
}

// FunctionsNamed returns all same-name function and method candidates.
func (i *FileFactIndex) FunctionsNamed(name string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.functionsByName[name])
}

// FunctionsAtStartLine returns function candidates beginning at one source line.
func (i *FileFactIndex) FunctionsAtStartLine(line int) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.functionsByStartLine[line])
}

// CallsAtLine returns call edges emitted at one source line.
func (i *FileFactIndex) CallsAtLine(line int) []*Edge {
	if i == nil {
		return nil
	}
	return copyEdges(i.callsByLine[line])
}

// LineAtOffset converts a zero-based source byte offset to a one-based line number.
func (i *FileFactIndex) LineAtOffset(offset int) int {
	if i == nil || offset < 0 {
		return 0
	}
	line := sort.Search(len(i.newlineOffsets), func(index int) bool {
		return i.newlineOffsets[index] > offset
	})
	if line == 0 {
		return 1
	}
	return line
}

// Receiver returns the unique receiver for a function, or an empty string when ambiguous.
func (i *FileFactIndex) Receiver(functionID string) string {
	if i == nil || len(i.receiversByFunction[functionID]) != 1 {
		return ""
	}
	return i.receiversByFunction[functionID][0]
}

// Params returns all parameters with the given owner and source name.
func (i *FileFactIndex) Params(ownerID, name string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.paramsByOwnerAndName[fileAnalysisKey(ownerID, name)])
}

// ParamsForOwner returns all parameters belonging to one owner in source order.
func (i *FileFactIndex) ParamsForOwner(ownerID string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.paramsByOwner[ownerID])
}

// Fields returns all fields matching a receiver and source name.
func (i *FileFactIndex) Fields(receiver, name string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.fieldsByReceiverAndName[fileAnalysisKey(receiver, name)])
}

// TypesNamed returns all type candidates with the given source name.
func (i *FileFactIndex) TypesNamed(name string) []*Node {
	if i == nil {
		return nil
	}
	return copyNodes(i.typesByName[name])
}

// EdgesForOwner returns edges of one kind whose target is the owner node.
func (i *FileFactIndex) EdgesForOwner(kind EdgeKind, ownerID string) []*Edge {
	if i == nil {
		return nil
	}
	return copyEdges(i.edgesByKindAndOwner[fileAnalysisKey(string(kind), ownerID)])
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
