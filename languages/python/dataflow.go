package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type pyFlowScope struct {
	bindings map[string][]string
}

type pyFlowMode uint8

const (
	pyFlowFull pyFlowMode = iota
	pyFlowBase
)

func newPyFlowScope() *pyFlowScope {
	return &pyFlowScope{bindings: map[string][]string{}}
}

type pyFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *pyFlowScope
	em             *tsemitter.NodeEmitter
	emittedLocals  map[string]struct{}
	mode           pyFlowMode
	facts          *basetypes.FlowFactBuilder
	locations      *tsemitter.LocationValues
	controlDepth   int
}

func (h *PyHandler) emitPyDataflow(em *tsemitter.NodeEmitter, src []byte, mode pyFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies *functions.FunctionBodyIndex) {
	filePath := em.FilePath
	result := em.Result
	root := em.Root
	if root == nil {
		return
	}
	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndex(root, funcRangeIndex, "function_definition")
	}
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if mode == pyFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		receiver := pyCallerReceiverType(ownerID, result)
		walker := &pyFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: entry.StartLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newPyFlowScope(),
			em:             em,
			emittedLocals:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(fn)
		walker.walk(body)
	}
	walkPyNodes(root, func(node *sitter.Node) bool {
		if node.Type() != "lambda" {
			return true
		}
		body := node.ChildByFieldName("body")
		if body == nil {
			return true
		}
		ownerID := pyClosureIDAt(node, result)
		if ownerID == "" || mode == pyFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return true
		}
		walker := &pyFlowWalker{
			ownerID: ownerID, ownerStartLine: int(node.StartPoint().Row) + 1,
			ownerReceiver: pyCallerReceiverType(ownerID, result), filePath: filePath,
			src: src, scope: newPyFlowScope(), em: em, emittedLocals: map[string]struct{}{},
			mode: mode, facts: facts,
		}
		walker.seedParams(node)
		walker.walk(body)
		walker.emitPyReturnSources(body, int(body.StartPoint().Row)+1)
		return true
	})
	walkPyNodes(root, func(node *sitter.Node) bool {
		if node.Type() != "generator_expression" {
			return true
		}
		ownerID := pyClosureIDAt(node, result)
		if ownerID == "" || mode == pyFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return true
		}
		walker := &pyFlowWalker{
			ownerID: ownerID, ownerStartLine: int(node.StartPoint().Row) + 1,
			filePath: filePath, src: src, scope: newPyFlowScope(), em: em,
			emittedLocals: map[string]struct{}{}, mode: mode, facts: facts,
		}
		walker.seedGeneratorCapturedParams(node)
		walker.walk(node.ChildByFieldName("body"))
		seenFirst := false
		for i := 0; i < int(node.NamedChildCount()); i++ {
			clause := node.NamedChild(i)
			if clause == nil || clause.Type() != "for_in_clause" {
				walker.walk(clause)
				continue
			}
			if seenFirst {
				walker.walk(clause.ChildByFieldName("right"))
			}
			seenFirst = true
		}
		return true
	})
}

// seedGeneratorCapturedParams uses declared enclosing parameters when unshadowed.
func (w *pyFlowWalker) seedGeneratorCapturedParams(generator *sitter.Node) {
	blocked := map[string]bool{}
	for ancestor := generator; ancestor != nil; ancestor = ancestor.Parent() {
		if ancestor.Type() == "generator_expression" {
			for i := 0; i < int(ancestor.NamedChildCount()); i++ {
				clause := ancestor.NamedChild(i)
				if clause == nil || clause.Type() != "for_in_clause" {
					continue
				}
				walkPyNodes(clause.ChildByFieldName("left"), func(target *sitter.Node) bool {
					if target.Type() == "identifier" {
						blocked[target.Content(w.src)] = true
					}
					return true
				})
			}
			continue
		}
		if ancestor.Type() == "class_definition" {
			return
		}
		if ancestor.Type() != "function_definition" && ancestor.Type() != "lambda" {
			continue
		}
		locals := map[string]string{}
		assigned := map[string]bool{}
		if ancestor.Type() == "function_definition" {
			locals, assigned = w.pyStableEnclosingLocals(ancestor, generator)
			for name, id := range locals {
				if !blocked[name] && len(w.scope.bindings[name]) == 0 {
					w.scope.bindings[name] = []string{id}
				}
			}
		}
		parentScope := &pyFlowWalker{filePath: w.filePath, src: w.src, em: w.em, scope: newPyFlowScope()}
		parentScope.seedParams(ancestor)
		for name, ids := range parentScope.scope.bindings {
			if !blocked[name] && !assigned[name] && len(w.scope.bindings[name]) == 0 {
				w.scope.bindings[name] = ids
			}
		}
		for name := range assigned {
			blocked[name] = true
		}
	}
}

// pyStableEnclosingLocals returns only one direct assignment before the generator.
func (w *pyFlowWalker) pyStableEnclosingLocals(fn, generator *sitter.Node) (map[string]string, map[string]bool) {
	stable := map[string]string{}
	assigned := map[string]bool{}
	count := map[string]int{}
	body := fn.ChildByFieldName("body")
	if body == nil {
		return stable, assigned
	}
	var visit func(*sitter.Node, bool)
	visit = func(node *sitter.Node, direct bool) {
		if node == nil || node.Type() == "function_definition" || node.Type() == "lambda" || node.Type() == "generator_expression" {
			return
		}
		if node.Type() == "assignment" {
			left := node.ChildByFieldName("left")
			if left != nil && left.Type() == "identifier" {
				name := left.Content(w.src)
				assigned[name] = true
				count[name]++
				if direct && node.EndByte() <= generator.StartByte() {
					stable[name] = w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: int(left.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column), FilePath: w.filePath, IsResolved: true})
				}
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			visit(node.NamedChild(i), direct && node.Type() == "expression_statement")
		}
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		visit(body.NamedChild(i), true)
	}
	for name := range stable {
		if count[name] != 1 {
			delete(stable, name)
		}
	}
	return stable, assigned
}

func (w *pyFlowWalker) seedParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		p := params.NamedChild(i)
		if p == nil {
			continue
		}
		name := extractPyParamName(p, w.src)
		if name == "" || pyImplicitReceiver(fn, p, w.src) {
			continue
		}
		paramID := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(p.StartPoint().Column), Language: basetypes.LanguagePython, IsResolved: true})
		w.scope.bindings[strings.TrimLeft(name, "*")] = []string{paramID}
	}
}

func (w *pyFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	if node.Type() == "lambda" {
		// Defaults execute in the defining callable, before the lambda body.
		w.walk(node.ChildByFieldName("parameters"))
		return
	}
	if node.Type() == "generator_expression" {
		seenFirst := false
		for i := 0; i < int(node.NamedChildCount()); i++ {
			clause := node.NamedChild(i)
			if clause == nil || clause.Type() != "for_in_clause" {
				continue
			}
			if !seenFirst {
				w.walk(clause.ChildByFieldName("right"))
			}
			seenFirst = true
		}
		return
	}
	if node.Type() == "function_definition" || node.Type() == "class_definition" {
		return
	}
	if node.Type() == "as_pattern" && node.Parent() != nil && node.Parent().Type() == "with_item" {
		w.handleWithPattern(node)
		return
	}
	switch node.Type() {
	case "if_statement", "for_statement", "while_statement", "try_statement", "match_statement":
		w.controlDepth++
		for i := 0; i < int(node.NamedChildCount()); i++ {
			w.walk(node.NamedChild(i))
		}
		w.controlDepth--
		return
	case "assignment":
		w.handleAssignment(node)
	case "call":
		w.handleCall(node)
	case "return_statement":
		w.handleReturn(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}
