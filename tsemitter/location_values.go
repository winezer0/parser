package tsemitter

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	locationValueName      = "$access_value"
	locationAllocationName = "$allocation"
	locationReferenceName  = "$object_reference"
)

// LocationAccess supplies a language adapter's actual operation and receiver binding.
type LocationAccess struct {
	Node        *sitter.Node
	Location    valueflow.Location
	OwnerID     string
	Conditional bool
	Assumption  string
}

// LocationValues emits source-anchored value evidence using the shared bounded location state.
type LocationValues struct {
	emitter        *NodeEmitter
	State          *valueflow.State
	budgetReported bool
	objects        map[string]string
	loops          []*locationLoop
	missingReads   map[string]bool
}

// NewLocationValues creates one callable's value-emission adapter without owning AST traversal.
func NewLocationValues(emitter *NodeEmitter, state *valueflow.State) *LocationValues {
	if state == nil {
		state = valueflow.New()
		if emitter != nil && emitter.valueFlowState != nil {
			state = emitter.valueFlowState.Clone()
		}
	}
	var missingReads map[string]bool
	if emitter != nil {
		// Keep zero-value emitters usable; production constructors initialize this file-scoped set.
		if emitter.missingValueReads == nil {
			emitter.missingValueReads = make(map[string]bool)
		}
		missingReads = emitter.missingValueReads
	}
	return &LocationValues{emitter: emitter, State: state, objects: map[string]string{}, missingReads: missingReads}
}

// ObjectID follows an adapter's lexical reference binding to its allocation identity.
func (values *LocationValues) ObjectID(binding string) string {
	if object := values.objects[binding]; object != "" {
		return object
	}
	return binding
}

// BindObject records reference assignment or a source-anchored fresh allocation.
func (values *LocationValues) BindObject(target, source, owner string, expression *sitter.Node) {
	values.BindConditionalObject(target, source, owner, LocationAccess{Node: expression})
}

// BindConditionalObject preserves both actual object identities when a reference assignment may not execute.
func (values *LocationValues) BindConditionalObject(target, source, owner string, access LocationAccess) {
	expression := access.Node
	if target == "" || expression == nil {
		return
	}
	object := values.ObjectID(source)
	if object == "" {
		object = values.objectNode(target, owner, expression, locationAllocationName).ID
	}
	if access.Conditional {
		previous := access.Location.ObjectID
		if previous == "" {
			previous = target
		}
		values.State.JoinObjects(owner, values.ObjectID(previous), object)
	}
	values.objects[target] = object
	reference := values.objectNode(target, owner, expression, locationReferenceName)
	reference.Meta[basetypes.MetaMemoryLocation] = object
	reference.Meta[basetypes.MetaValueBindingTarget] = target
	reference.Meta[basetypes.MetaValueAccess] = basetypes.ValueAccessBind
	values.recordPossibleObjects(reference.Meta, owner, object)
	values.recordReferenceAlternatives(reference.Meta, access.Location)
	access.OwnerID = owner
	values.ReportBudget(access)
}

// BindPossibleObject retains an opaque result's possible alias without proving reference equality.
func (values *LocationValues) BindPossibleObject(target, source, owner string, access LocationAccess) {
	if target == "" || access.Node == nil {
		return
	}
	object := values.objectNode(target, owner, access.Node, locationAllocationName).ID
	values.State.JoinObjects(owner, object, values.ObjectID(source))
	values.BindConditionalObject(target, object, owner, access)
}

// BindCopyObject snapshots value storage and preserves a previous target on conditional assignment.
func (values *LocationValues) BindCopyObject(target, source, owner string, access LocationAccess) {
	if target == "" || access.Node == nil {
		return
	}
	sourceObject := values.ObjectID(source)
	values.BindConditionalObject(target, "", owner, access)
	if sourceObject != "" {
		values.State.CopyObjectWithWeakUpdate(sourceObject, values.ObjectID(target), owner, access.Conditional)
	}
	access.OwnerID = owner
	values.ReportBudget(access)
}

// objectNode records an allocation or reference binding as an actual source-anchored identity.
func (values *LocationValues) objectNode(target, owner string, expression *sitter.Node, name string) *basetypes.Node {
	line := basetypes.SourceLineFromTreeSitterRow(expression.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(expression.StartPoint().Column)
	node := values.emitter.Node(NodeSpec{Kind: basetypes.KindLocal, Name: name, OwnedByCurrentModule: true,
		QualName: values.derivationAnchor(target), StartLine: line, StartCol: col,
		EndLine: basetypes.SourceLineFromTreeSitterRow(expression.EndPoint().Row), EndCol: basetypes.SourceColumnFromTreeSitterColumn(expression.EndPoint().Column),
		FilePath: values.emitter.FilePath, Language: values.emitter.Language, Meta: map[string]any{basetypes.MetaCallerCallable: owner}})
	values.emitter.Result.AddNode(node)
	if existing := values.emitter.Result.NodeByID(node.ID); existing != nil {
		return existing
	}
	return node
}

// derivationAnchor uses the declared identity when a binding refers to an emitted node.
func (values *LocationValues) derivationAnchor(binding string) string {
	if node := values.emitter.Result.NodeByID(binding); node != nil {
		return "declaration:" + node.DerivationAnchor()
	}
	return "binding:" + binding
}

// ValueNode materializes an actual operation independently of declaration identities.
func (values *LocationValues) ValueNode(access LocationAccess, operation string) string {
	line := basetypes.SourceLineFromTreeSitterRow(access.Node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(access.Node.StartPoint().Column)
	binding := values.binding(access, operation, false)
	node := values.emitter.Node(NodeSpec{Kind: basetypes.KindLocal, Name: locationValueName, OwnedByCurrentModule: true,
		QualName: operation + ":" + values.derivationAnchor(access.OwnerID), StartLine: line, StartCol: col,
		FilePath: values.emitter.FilePath, Language: values.emitter.Language, Meta: binding.Metadata()})
	if values.HasActiveLoop() {
		node.Meta[basetypes.MetaLoopDepth] = len(values.loops)
	}
	values.emitter.Result.AddNode(node)
	values.recordPossibleObjects(node.Meta, access.OwnerID, access.Location.ObjectID)
	values.recordReferenceAlternatives(node.Meta, access.Location)
	return node.ID
}

// recordPossibleObjects retains bounded alias evidence on persisted operation nodes.
func (values *LocationValues) recordPossibleObjects(meta map[string]any, owner, object string) {
	if objects := values.State.PossibleObjects(owner, object); len(objects) > 1 {
		meta[basetypes.MetaValuePossibleObjects] = objects
	}
}

// recordReferenceAlternatives retains access-owned target evidence without changing global aliases.
func (values *LocationValues) recordReferenceAlternatives(meta map[string]any, location valueflow.Location) {
	if len(location.Alternatives) <= 1 {
		return
	}
	objects := make([]string, 0, len(location.Alternatives))
	for _, target := range location.Alternatives {
		objects = append(objects, target.ObjectID)
	}
	meta[basetypes.MetaValuePossibleObjects] = objects
}

// Read binds only reaching values, retaining candidate external-parameter reads.
func (values *LocationValues) Read(access LocationAccess) string {
	result := values.ValueNode(access, basetypes.ValueAccessRead)
	values.bindLocationReadReference(result, access)
	values.recordLoopRead(result, access)
	if access.Assumption != "" {
		values.refineReadEvidence(result, access.Assumption)
	}
	definitions := values.State.Read(access.Location)
	if len(definitions) == 0 && values.emitter.Result.EndpointIdentity(access.Location.ObjectID).NodeKind == basetypes.KindParam {
		definitions = []valueflow.Value{{ID: access.Location.ObjectID, Candidate: true}}
	}
	if len(definitions) == 0 {
		quality := &values.emitter.Result.Quality
		quality.SetOverallStatus(basetypes.StageStatusPartial)
		if !values.missingReads[result] {
			if values.missingReads == nil {
				values.missingReads = make(map[string]bool)
			}
			values.missingReads[result] = true
			quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueDefinitionMissing, FilePath: values.emitter.FilePath,
				Symbol: access.OwnerID, NodeID: result, Line: basetypes.SourceLineFromTreeSitterRow(access.Node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(access.Node.StartPoint().Column), Count: 1})
		}
	}
	for _, definition := range definitions {
		values.Emit(definition.ID, result, access, values.binding(access, basetypes.ValueAccessRead, definition.Candidate))
	}
	values.ReportBudget(access)
	return result
}

// Write records exact strong updates and uncertain weak updates, including constant kills.
func (values *LocationValues) Write(access LocationAccess, sources []string, weak bool) string {
	result := values.ValueNode(access, basetypes.ValueAccessWrite)
	values.recordLoopWrite(result, access)
	binding := values.binding(access, basetypes.ValueAccessWrite, weak)
	for _, source := range sources {
		values.Emit(source, result, access, binding)
	}
	values.State.Write(access.Location, []valueflow.Value{{ID: result, Candidate: binding.Candidate}}, binding.Candidate)
	values.ReportBudget(access)
	return result
}

// Emit preserves the common binding contract at the parser's single edge-emission boundary.
func (values *LocationValues) Emit(from, to string, access LocationAccess, binding basetypes.ValueBinding) {
	if from == "" || to == "" || from == to {
		return
	}
	target := values.emitter.Result.EndpointIdentity(to)
	if target.ID == "" {
		diagnostic := basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow, FilePath: values.emitter.FilePath, Symbol: access.OwnerID, NodeID: to, Count: 1}
		if access.Node != nil {
			diagnostic.Line = basetypes.SourceLineFromTreeSitterRow(access.Node.StartPoint().Row)
			diagnostic.Column = basetypes.SourceColumnFromTreeSitterColumn(access.Node.StartPoint().Column)
		}
		quality := &values.emitter.Result.Quality
		quality.SetOverallStatus(basetypes.StageStatusPartial)
		quality.AddDiagnostic(diagnostic)
		return
	}
	values.emitter.Result.AddEdge(values.emitter.Edge(EdgeSpec{From: from, To: target, Kind: basetypes.EdgeValueFlow,
		SourceNode: access.Node, SourceFile: values.emitter.FilePath, Origin: basetypes.OriginASTResolved, Meta: binding.Metadata()}))
}

// ReportBudget makes bounded local-state losses explicit in parser completeness.
func (values *LocationValues) ReportBudget(access LocationAccess) {
	if !values.State.Truncated() || values.budgetReported {
		return
	}
	values.budgetReported = true
	quality := &values.emitter.Result.Quality
	quality.Truncated = true
	quality.SetOverallStatus(basetypes.StageStatusPartial)
	quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget, FilePath: values.emitter.FilePath,
		Symbol: access.OwnerID, Line: basetypes.SourceLineFromTreeSitterRow(access.Node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(access.Node.StartPoint().Column), Count: 1})
}

// binding derives uncertainty from actual key, alias and control-flow evidence.
func (values *LocationValues) binding(access LocationAccess, operation string, weak bool) basetypes.ValueBinding {
	weak = weak || access.Conditional || access.Location.Candidate
	location := access.Location
	binding := basetypes.ValueBinding{ObjectID: location.ObjectID, OwnerID: access.OwnerID, Field: location.Field, Key: location.Key, Access: operation, Candidate: weak}
	if weak {
		binding.Assumption = basetypes.ValueAssumptionControlFlow
	}
	if location.AliasGroup != "" || len(location.Alternatives) > 1 || len(values.State.PossibleObjects(access.OwnerID, location.ObjectID)) > 1 {
		binding.Candidate, binding.Assumption = true, basetypes.ValueAssumptionMayAlias
	}
	if location.Field == "" && location.Key.Identity() == "" {
		binding.Candidate, binding.Assumption = true, basetypes.ValueAssumptionUnknownKey
	}
	if access.Assumption != "" {
		binding.Candidate, binding.Assumption = true, access.Assumption
	}
	return binding
}
