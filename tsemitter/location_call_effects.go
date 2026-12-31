package tsemitter

import "github.com/winezer0/parser/basetypes"

// MutableCallArgument identifies an actual reference argument and its content location.
type MutableCallArgument struct {
	Access   LocationAccess
	Position int
	Receiver bool
	// SummarizePriorContents retains previous definitions through the emitted pre-call read.
	SummarizePriorContents bool
}

// OpaqueCallEffects retains bounded pre-call content reads and possible post-call reference writes.
func (values *LocationValues) OpaqueCallEffects(call basetypes.CallFact, arguments []MutableCallArgument, inputs []string) {
	if values == nil || values.emitter == nil || call.Caller == "" {
		return
	}
	inputs = opaqueCallContentInputs(values.emitter.Result, inputs)
	var priorRead string
	for _, argument := range arguments {
		if !validMutableCallArgument(call, argument) {
			continue
		}
		if len(values.State.Read(argument.Access.Location)) == 0 && !values.HasActiveLoop() {
			continue
		}
		read := values.Read(argument.Access)
		priorRead = read
		inputs = append(inputs, read)
		if argument.Receiver {
			continue
		}
		meta := call.ArgumentMetadata(basetypes.CallArgumentFact{Source: read, Position: argument.Position})
		meta[basetypes.MetaCandidate], meta[basetypes.MetaValueProof] = true, basetypes.ValueProofCandidate
		meta[basetypes.MetaValueAssumption] = basetypes.ValueAssumptionOpaqueOutput
		values.emitter.Result.AddEdge(values.emitter.Edge(EdgeSpec{From: read, To: call.CalleeNode,
			Kind: basetypes.EdgeArgOf, Line: call.CallLine, SourceCol: call.CallCol, Meta: meta}))
	}
	for _, argument := range arguments {
		if !validMutableCallArgument(call, argument) {
			continue
		}
		id := values.writeOpaqueCallArgument(call, argument, inputs)
		if len(arguments) == 1 && argument.SummarizePriorContents && priorRead != "" && id != "" {
			values.State.SummarizeCandidate(argument.Access.Location, id)
		}
	}
}

// opaqueCallContentInputs excludes callable identities from content dependencies.
// Callback execution is represented by its own invocation contract, while a
// function pointer passed to an opaque API is not itself mutable content.
func opaqueCallContentInputs(result *basetypes.ExtractionResult, inputs []string) []string {
	content := make([]string, 0, len(inputs))
	for _, input := range inputs {
		if input == "" || basetypes.IsCallableNodeKind(result.EndpointIdentity(input).NodeKind) {
			continue
		}
		content = append(content, input)
	}
	return content
}

// validMutableCallArgument requires an actual argument slot and owner-selected object location.
func validMutableCallArgument(call basetypes.CallFact, argument MutableCallArgument) bool {
	return (argument.Receiver || basetypes.IsKnownParameterIndex(argument.Position)) && argument.Access.Node != nil &&
		argument.Access.OwnerID == call.Caller && argument.Access.Location.OwnerID == call.Caller && argument.Access.Location.ObjectID != ""
}

// writeOpaqueCallArgument records uncertainty at the actual mutation and argument slot.
func (values *LocationValues) writeOpaqueCallArgument(call basetypes.CallFact, argument MutableCallArgument, inputs []string) string {
	access := argument.Access
	access.Assumption = basetypes.ValueAssumptionOpaqueOutput
	id := values.Write(access, inputs, true)
	node := values.emitter.Result.NodeByID(id)
	if node == nil {
		return ""
	}
	if argument.Receiver {
		node.Meta[basetypes.MetaOutputReceiver] = true
	} else {
		node.Meta[basetypes.MetaOutputArgument] = argument.Position
	}
	site := values.emitter.Edge(EdgeSpec{From: call.Caller, To: call.CalleeNode, Kind: basetypes.EdgeCalls,
		Line: call.CallLine, SourceCol: call.CallCol})
	node.Meta[basetypes.MetaCallSiteID] = site.Meta[basetypes.MetaCallSiteID]
	node.Meta[basetypes.MetaOccurrenceID] = site.Meta[basetypes.MetaOccurrenceID]
	if call.CallSiteID != "" {
		node.Meta[basetypes.MetaCallSiteID] = call.CallSiteID
	}
	if call.OccurrenceID != "" {
		node.Meta[basetypes.MetaOccurrenceID] = call.OccurrenceID
	}
	node.Meta[basetypes.MetaCallLine] = call.CallLine
	values.emitter.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow,
		FilePath: values.emitter.FilePath, Symbol: call.Caller, NodeID: id, Line: node.StartLine, Column: node.StartCol, Count: 1})
	return id
}
