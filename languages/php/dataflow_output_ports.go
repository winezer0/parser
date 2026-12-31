package php

import (
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const phpPossibleOutputName = "$php_possible_output"

// phpLocalOutputPorts creates separate candidate output ports for directly called local functions.
func phpLocalOutputPorts(input phpDataflowInput, expressions *phpExpressionContext) (map[string]string, map[phpOutputCallSite][]string) {
	ports := map[string]string{}
	candidateCalls := map[phpOutputCallSite][]string{}
	bindingBudget := &phpOutputBindingBudget{}
	if input.mode != phpFlowFull || input.functionBodies == nil {
		return ports, candidateCalls
	}
	methods := map[string][]string{}
	var allMethods []string
	var allCallables []string
	for _, owner := range input.functionBodies.Order {
		decl := input.em.Result.EndpointIdentity(owner)
		allCallables = append(allCallables, owner)
		if decl.NodeKind == basetypes.KindMethod && decl.Name != "" {
			key := strings.ToLower(decl.Name)
			methods[key] = append(methods[key], owner)
			allMethods = append(allMethods, owner)
		}
	}
	allCallables = append(allCallables, phpOrderedClosureIDs(input.closureBodies)...)
	if phpHasOutputCapture(input.em.Root, input.src) {
		phpCollectOutputPorts(input, expressions, input.em.Root, ports, methods, allMethods, allCallables, candidateCalls, bindingBudget)
	}
	for _, owner := range input.functionBodies.Order {
		if len(input.candidates) > 0 && !input.candidates[owner] {
			continue
		}
		body := input.functionBodies.ByID[owner].Body
		if phpHasOutputCapture(body, input.src) {
			phpCollectOutputPorts(input, expressions, body, ports, methods, allMethods, allCallables, candidateCalls, bindingBudget)
		}
	}
	for _, owner := range phpOrderedClosureIDs(input.closureBodies) {
		if len(input.candidates) > 0 && !input.candidates[owner] {
			continue
		}
		closure := input.closureBodies[owner]
		if closure == nil {
			continue
		}
		body := closure.ChildByFieldName("body")
		if phpHasOutputCapture(body, input.src) {
			phpCollectOutputPorts(input, expressions, body, ports, methods, allMethods, allCallables, candidateCalls, bindingBudget)
		}
	}
	processed := map[string]bool{}
	for {
		var pending []string
		for owner := range ports {
			if !processed[owner] {
				pending = append(pending, owner)
			}
		}
		if len(pending) == 0 {
			break
		}
		sort.Strings(pending)
		for _, owner := range pending {
			processed[owner] = true
			body := input.functionBodies.ByID[owner].Body
			if closure := input.closureBodies[owner]; body == nil && closure != nil {
				body = closure.ChildByFieldName("body")
			}
			phpCollectOutputPorts(input, expressions, body, ports, methods, allMethods, allCallables, candidateCalls, bindingBudget)
		}
	}
	for _, owner := range input.functionBodies.Order {
		body := input.functionBodies.ByID[owner].Body
		if ports[owner] == "" && phpHasPossibleOutput(body) {
			phpAddOutputPort(input, owner, body, ports)
		}
	}
	return ports, candidateCalls
}

type phpOutputCallSite struct {
	line, column, endLine, endColumn uint32
	kind                             string
}
type phpOutputBindingBudget struct {
	used     int
	reported bool
}

func phpOutputSite(node *tsitter.Node) phpOutputCallSite {
	return phpOutputCallSite{line: node.StartPoint().Row, column: node.StartPoint().Column,
		endLine: node.EndPoint().Row, endColumn: node.EndPoint().Column, kind: node.Type()}
}

// phpCollectOutputPorts retains exact local functions and conservative same-file method candidates.
func phpCollectOutputPorts(input phpDataflowInput, expressions *phpExpressionContext, node *tsitter.Node, ports map[string]string, methods map[string][]string, allMethods, allCallables []string, candidateCalls map[phpOutputCallSite][]string, budget *phpOutputBindingBudget) {
	if node == nil {
		return
	}
	if node.Type() == "anonymous_class" {
		phpCollectOutputPorts(input, expressions, phpCreationArguments(node), ports, methods, allMethods, allCallables, candidateCalls, budget)
		return
	}
	if phpNestedDataflowScope(node) {
		return
	}
	if node.Type() == "function_call_expression" {
		call := phpCallFromNode(node, input.src)
		target, _ := expressions.callTarget(call)
		if target.IsResolved && target.ID != "" && ports[target.ID] == "" {
			phpAddOutputPort(input, target.ID, node, ports)
		}
		function := node.ChildByFieldName("function")
		dynamic := call.isDynamic || function != nil && function.Type() != "name" && function.Type() != "qualified_name" && function.Type() != "relative_name"
		if dynamic && !target.IsResolved {
			phpCollectOutputCandidates(input, node, allCallables, ports, candidateCalls, budget)
		}
	}
	if node.Type() == "member_call_expression" || node.Type() == "nullsafe_member_call_expression" || node.Type() == "scoped_call_expression" {
		call := phpCallFromNode(node, input.src)
		name := node.ChildByFieldName("name")
		dynamic := call.isDynamic || name != nil && name.Type() != "name"
		if dynamic || call.name != "" {
			owners := methods[strings.ToLower(call.name)]
			if dynamic {
				owners = allMethods
			}
			phpCollectOutputCandidates(input, node, owners, ports, candidateCalls, budget)
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		phpCollectOutputPorts(input, expressions, node.NamedChild(i), ports, methods, allMethods, allCallables, candidateCalls, budget)
	}
}

func phpCollectOutputCandidates(input phpDataflowInput, node *tsitter.Node, owners []string, ports map[string]string, candidateCalls map[phpOutputCallSite][]string, budget *phpOutputBindingBudget) {
	site := phpOutputSite(node)
	if _, seen := candidateCalls[site]; seen {
		return
	}
	candidateCalls[site] = nil
	for _, owner := range owners {
		if !budget.available(input, node) {
			break
		}
		if ports[owner] == "" {
			phpAddOutputPort(input, owner, node, ports)
			if ports[owner] == "" && input.em.Result.Quality.Truncated {
				break
			}
		}
		if ports[owner] != "" {
			candidateCalls[site] = append(candidateCalls[site], owner)
			budget.used++
		}
	}
}

func (budget *phpOutputBindingBudget) available(input phpDataflowInput, site *tsitter.Node) bool {
	if budget.used < valueflow.DefaultLimits().MaxStates {
		return true
	}
	if !budget.reported {
		phpReportOutputPortBudget(input, site)
		budget.reported = true
	}
	return false
}

// phpAddOutputPort refuses unbound or over-budget callables instead of guessing an identity.
func phpAddOutputPort(input phpDataflowInput, owner string, site *tsitter.Node, ports map[string]string) {
	entry, known := input.functionBodies.ByID[owner]
	declaration := entry.Declaration
	if !known {
		declaration = input.closureBodies[owner]
	}
	if declaration == nil {
		return
	}
	if len(ports) >= valueflow.DefaultLimits().MaxStates {
		phpReportOutputPortBudget(input, site)
		return
	}
	meta := map[string]any{basetypes.MetaCallerCallable: owner, basetypes.MetaCandidate: true,
		basetypes.MetaValueProof: basetypes.ValueProofCandidate, basetypes.MetaValueAssumption: basetypes.ValueAssumptionOpaqueOutput,
		basetypes.MetaPossibleOutputPort: true}
	port := input.em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: phpPossibleOutputName,
		QualName: owner + "." + phpPossibleOutputName, OwnedByCurrentModule: true,
		StartLine: basetypes.SourceLineFromTreeSitterRow(declaration.StartPoint().Row),
		StartCol:  basetypes.SourceColumnFromTreeSitterColumn(declaration.StartPoint().Column), Meta: meta})
	input.em.Result.AddNode(port)
	ports[owner] = port.ID
}

func phpReportOutputPortBudget(input phpDataflowInput, site *tsitter.Node) {
	input.em.Result.Quality.Truncated = true
	input.em.Result.Quality.SetOverallStatus(basetypes.StageStatusPartial)
	input.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget,
		FilePath: input.filePath, Line: basetypes.SourceLineFromTreeSitterRow(site.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(site.StartPoint().Column), Count: 1})
}

// phpRecordOutputPort preserves output separately from the callable's ordinary return value.
func (w *phpFlowWalker) phpRecordOutputPort(node *tsitter.Node, inputs []string) {
	port := w.outputPorts[w.ownerID]
	if port == "" {
		return
	}
	inputs = dedupePhpStrings(inputs)
	if limit := valueflow.DefaultLimits().MaxStates; len(inputs) > limit {
		inputs = inputs[:limit]
		w.reportPhpOutputBudget(node)
	}
	for _, source := range inputs {
		if source == port {
			continue
		}
		meta := map[string]any{basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaCandidate: true,
			basetypes.MetaValueProof: basetypes.ValueProofCandidate, basetypes.MetaValueAssumption: basetypes.ValueAssumptionOpaqueOutput}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: source, To: w.em.Result.EndpointIdentity(port),
			Kind: basetypes.EdgeValueFlow, SourceFile: w.filePath, SourceNode: node, Meta: meta, Origin: basetypes.OriginASTInferred}))
	}
}
