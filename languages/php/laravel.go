package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// laravelMiddleware stores middleware call information.
type laravelMiddleware struct {
	class         string
	only          map[string]struct{}
	except        map[string]struct{}
	onlySet       bool
	filterUnknown bool
}

// emitLaravelMiddleware scans the $this->middleware(X) call chain in a class constructor body.
func (h *PhpHandler) emitLaravelMiddleware(methodNodes map[string]*sitter.Node, src []byte, className string, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	ctor, ok := methodNodes["__construct"]
	if !ok {
		return
	}
	body := h.findChildByType(ctor, "compound_statement")
	if body == nil {
		return
	}
	var actions []string
	for name := range methodNodes {
		if name == "__construct" || len(name) == 0 {
			continue
		}
		if len(name) >= 2 && name[0] == '_' && name[1] == '_' {
			continue
		}
		actions = append(actions, name)
	}
	if len(actions) == 0 {
		return
	}
	processed := make(map[uintptr]struct{})
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "member_call_expression" {
			if _, dup := processed[n.Id()]; !dup {
				parent := n.Parent()
				if parent == nil || parent.Type() != "member_call_expression" || !parent.ChildByFieldName("object").Equal(n) {
					mw, chainCalls := parseLaravelMiddlewareCall(n, src)
					for _, c := range chainCalls {
						processed[c.Id()] = struct{}{}
					}
					if mw.class != "" && !mw.filterUnknown {
						for _, action := range actions {
							if mw.onlySet {
								if _, ok := mw.only[action]; !ok {
									continue
								}
							}
							if len(mw.except) > 0 {
								if _, ok := mw.except[action]; ok {
									continue
								}
							}
							actionNode, ok := methodNodes[action]
							if !ok {
								continue
							}
							actionBasenode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
								Kind: basetypes.KindMethod, Name: action, FilePath: filePath,
								StartLine: int(actionNode.StartPoint().Row) + 1,
								EndLine:   int(actionNode.EndPoint().Row) + 1,
							})
							toNode := basetypes.ToNode{TypeName: mw.class, Method: "handle", Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
							meta := map[string]any{
								basetypes.MetaDispatchMacro:     "middleware",
								basetypes.MetaLaravelMiddleware: mw.class,
							}
							basetypes.StampReceiverTypeEvidence(meta, result, mw.class, basetypes.ReceiverEvidenceExplicit)
							edge := em.Edge(tsemitter.EdgeSpec{From: actionBasenode.ID, To: toNode, Kind: basetypes.EdgeCalls, SourceNode: n, Meta: meta})
							result.AddEdge(edge)
						}
					}
				}
			}
		}
		for i := 0; i < int(n.ChildCount()); i++ {
			walk(n.Child(i))
		}
	}
	walk(body)
}

// parseLaravelMiddlewareCall parses the $this->middleware(X)->only([...]) call chain.
func parseLaravelMiddlewareCall(outer *sitter.Node, src []byte) (laravelMiddleware, []*sitter.Node) {
	var out laravelMiddleware
	var chain []*sitter.Node
	cur := outer
	for cur != nil && cur.Type() == "member_call_expression" {
		chain = append(chain, cur)
		name := phpMethodName(cur, src)
		if name == "middleware" {
			args := phpCallArgs(cur)
			if args != nil && args.NamedChildCount() > 0 {
				out.class = phpExtractClassRef(args.NamedChild(0), src)
			}
			return out, chain
		}
		if name == "only" || name == "except" {
			if name == "only" {
				out.onlySet = true
			}
			args := phpCallArgs(cur)
			if args != nil && args.NamedChildCount() > 0 {
				set, complete := phpExtractStringArray(args.NamedChild(0), src)
				out.filterUnknown = out.filterUnknown || !complete
				if name == "only" {
					out.only = set
				} else {
					out.except = set
				}
			} else {
				out.filterUnknown = true
			}
		}
		inner := cur.ChildByFieldName("object")
		if inner == nil {
			return laravelMiddleware{}, chain
		}
		cur = inner
	}
	return laravelMiddleware{}, chain
}

// emitLaravelBindings scans bind/singleton/instance calls in the register() method of a service provider.
func (h *PhpHandler) emitLaravelBindings(methodNodes map[string]*sitter.Node, src []byte, filePath string, classID string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	register, ok := methodNodes["register"]
	if !ok {
		return
	}
	body := h.findChildByType(register, "compound_statement")
	if body == nil {
		return
	}
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "member_call_expression" {
			method := phpMethodName(n, src)
			switch method {
			case "bind", "singleton", "instance":
				args := phpCallArgs(n)
				if args == nil || args.NamedChildCount() < 1 {
					break
				}
				first := phpExtractClassRef(args.NamedChild(0), src)
				if first == "" {
					break
				}
				var impl string
				if args.NamedChildCount() >= 2 {
					impl = phpExtractClassRef(args.NamedChild(1), src)
				}
				line := int(n.StartPoint().Row) + 1
				if impl != "" && impl != first {
					toNode := basetypes.ToNode{Name: impl, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
					meta := map[string]any{
						basetypes.MetaProvidesFor: first,
						basetypes.MetaBinding:     "useClass",
					}
					edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeProvides, Line: line, Meta: meta})
					result.AddEdge(edge)
				}

				toNode := basetypes.ToNode{Name: first, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
				meta := map[string]any{
					basetypes.MetaDIToken: first,
					basetypes.MetaBinding: method,
				}
				edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeProvides, Line: line, Meta: meta})
				result.AddEdge(edge)
			}
		}
		for i := 0; i < int(n.ChildCount()); i++ {
			walk(n.Child(i))
		}
	}
	walk(body)
}

// phpMethodName gets the method name from a member call expression.
func phpMethodName(call *sitter.Node, src []byte) string {
	nameNode := call.ChildByFieldName("name")
	if nameNode != nil {
		return nameNode.Content(src)
	}
	return ""
}

// phpCallArgs gets the argument node from a member call expression.
func phpCallArgs(call *sitter.Node) *sitter.Node {
	return call.ChildByFieldName("arguments")
}

// phpExtractClassRef extracts a class name from an argument node.
func phpExtractClassRef(arg *sitter.Node, src []byte) string {
	if arg == nil {
		return ""
	}
	switch arg.Type() {
	case "argument":
		if arg.NamedChildCount() > 0 {
			return phpExtractClassRef(arg.NamedChild(0), src)
		}
		return ""
	case "class_constant_access_expression", "scoped_call_expression":
		if arg.NamedChildCount() > 0 {
			return arg.NamedChild(0).Content(src)
		}
	case "name", "qualified_name":
		return arg.Content(src)
	case "object_creation_expression":
		return extractPHPNewClassName(arg, src)
	case "string":
		for i := 0; i < int(arg.NamedChildCount()); i++ {
			c := arg.NamedChild(i)
			if c != nil && c.Type() == "string_content" {
				return c.Content(src)
			}
		}
	}
	return ""
}

// phpExtractStringArray extracts the set of string values from an array expression.
func phpExtractStringArray(arg *sitter.Node, src []byte) (map[string]struct{}, bool) {
	out := make(map[string]struct{})
	if arg == nil {
		return out, false
	}
	if arg.Type() == "argument" {
		if arg.NamedChildCount() > 0 {
			return phpExtractStringArray(arg.NamedChild(0), src)
		}
		return out, false
	}
	if arg.Type() != "array_creation_expression" {
		return out, false
	}
	for i := 0; i < int(arg.NamedChildCount()); i++ {
		el := arg.NamedChild(i)
		if el == nil {
			continue
		}
		if el.Type() == "array_element_initializer" {
			if el.NamedChildCount() > 0 {
				el = el.NamedChild(0)
			}
		}
		if el == nil {
			return out, false
		}
		switch el.Type() {
		case "string":
			found := false
			for j := 0; j < int(el.NamedChildCount()); j++ {
				c := el.NamedChild(j)
				if c != nil && c.Type() == "string_content" {
					out[c.Content(src)] = struct{}{}
					found = true
				}
			}
			if !found {
				return out, false
			}
		default:
			return out, false
		}
	}
	return out, true
}
