package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- NestJS DI detection logic ---

// dynamicModuleMethods NestJS dynamic module factory methods
var dynamicModuleMethods = map[string]struct{}{
	"forRoot":         {},
	"forRootAsync":    {},
	"forFeature":      {},
	"forFeatureAsync": {},
	"register":        {},
	"registerAsync":   {},
}

// nestDispatchDecorators NestJS dispatch decorator mapping
var nestDispatchDecorators = map[string]string{
	"UseGuards":       "canActivate",
	"UseInterceptors": "intercept",
	"UseFilters":      "catch",
	"UsePipes":        "transform",
}

// walkClassMembers traverses class members and detects NestJS DI
func (h *TSHandler) walkClassMembers(classNode *sitter.Node, src []byte, classID string, em *tsemitter.NodeEmitter, tenv typeEnv) {
	filePath := em.FilePath
	seenInject := make(map[string]struct{})
	className := ""
	if nameNode := classNode.ChildByFieldName("name"); nameNode != nil {
		className = nameNode.Content(src)
	}
	walkNodes(classNode, func(n *sitter.Node) {
		for owner := n; owner != nil; owner = owner.Parent() {
			if owner.Type() == "class_declaration" || owner.Type() == "class" {
				if !owner.Equal(classNode) {
					return
				}
				break
			}
		}
		switch n.Type() {
		case "decorator":
			methodNode := n.NextNamedSibling()
			if methodNode == nil || methodNode.Type() != "method_definition" {
				return
			}
			nameNode := methodNode.ChildByFieldName("name")
			if nameNode == nil {
				return
			}
			var ac *basetypes.ArityRange
			if params := methodNode.ChildByFieldName("parameters"); params != nil {
				v := int(params.NamedChildCount())
				ac = basetypes.ArityPtr(basetypes.ExactArity(v))
			}
			methodID :=

				em.ToNodeID(basetypes.ToNode{
					FilePath:   filePath,
					Name:       nameNode.Content(src),
					NodeKind:   basetypes.KindMethod,
					StartLine:  int(methodNode.StartPoint().Row) + 1,
					StartCol:   basetypes.SourceColumnFromTreeSitterColumn(methodNode.StartPoint().Column),
					PkgName:    em.PkgName,
					TypeName:   className,
					ArgCount:   ac,
					IsResolved: true,
				})

			h.emitDispatchFromDecorator(n, src, methodID, em)
		case "method_definition":
			nameNode := n.ChildByFieldName("name")
			if nameNode == nil {
				return
			}
			methodName := nameNode.Content(src)
			if methodName == "constructor" {
				h.dispatchConstructorMembers(n, src, classID, em, tenv, seenInject)
				return
			}
			// NestJS DynamicModule factory method detection
			if _, ok := dynamicModuleMethods[methodName]; !ok {
				return
			}
			if !methodIsStatic(n) {
				return
			}
			body := n.ChildByFieldName("body")
			if body == nil {
				return
			}
			cfg := findReturnedConfigObject(body)
			if cfg == nil {
				return
			}
			h.emitProvidersFromObject(cfg, src, classID, em, methodName)
		case "public_field_definition":
			h.dispatchClassField(n, src, classID, em, tenv, seenInject)
		}
	})
}

// dispatchConstructorMembers processes @Inject decorators on constructor parameters
func (h *TSHandler) dispatchConstructorMembers(method *sitter.Node, src []byte, classID string, em *tsemitter.NodeEmitter, tenv typeEnv, seenInject map[string]struct{}) {
	params := method.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		p := params.NamedChild(i)
		if p == nil {
			continue
		}
		// @Inject decorator processing
		for j := 0; j < int(p.ChildCount()); j++ {
			c := p.Child(j)
			if c != nil && c.Type() == "decorator" {
				h.emitInjectFromDecorator(c, src, classID, em, seenInject)
			}
		}
		// parameter property shorthand -> tenv["this.<name>"]
		if p.Type() != "required_parameter" && p.Type() != "optional_parameter" {
			continue
		}
		if !hasParameterPropertyModifier(p) {
			continue
		}
		paramName := tsParamName(p, src)
		if paramName == "" {
			continue
		}
		typeName := normalizeTypeName(tsParamTypeRaw(p, src))
		if typeName == "" {
			continue
		}
		tenv["this."+paramName] = typeName
	}
}

// dispatchClassField processes @Inject decorators on class fields
func (h *TSHandler) dispatchClassField(field *sitter.Node, src []byte, classID string, em *tsemitter.NodeEmitter, tenv typeEnv, seenInject map[string]struct{}) {
	for i := 0; i < int(field.ChildCount()); i++ {
		c := field.Child(i)
		if c != nil && c.Type() == "decorator" {
			h.emitInjectFromDecorator(c, src, classID, em, seenInject)
		}
	}
	name := classFieldName(field, src)
	if name == "" {
		return
	}
	if t := classFieldTypeAnnotation(field, src); t != "" {
		tenv["this."+name] = t
		return
	}
	if t := injectInitializerType(field, src, em.Result); t != "" {
		tenv["this."+name] = t
	}
}

// emitInjectFromDecorator emits @Inject consumer edges
func (h *TSHandler) emitInjectFromDecorator(dec *sitter.Node, src []byte, classID string, em *tsemitter.NodeEmitter, seenInject map[string]struct{}) {
	call := nestDecoratorCall(dec)
	if call == nil {
		return
	}
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Type() != "identifier" {
		return
	}
	decoratorName := fn.Content(src)
	binding, imported := tsImportBindingFor(em.Result, decoratorName)
	if !imported || binding.ImportPath != "@nestjs/common" || binding.ImportedName != "Inject" || !tsImportVisibleAtCall(call, decoratorName, src) {
		return
	}
	tok := injectDecoratorArg(dec, src, decoratorName)
	if tok == "" {
		return
	}
	if _, dup := seenInject[tok]; dup {
		return
	}
	seenInject[tok] = struct{}{}
	toNode := basetypes.ToNode{Name: tok, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeConsumes, Line: int(dec.StartPoint().Row) + 1, Vias: []string{basetypes.ViaInjectDecorator}, Meta: map[string]any{basetypes.MetaDIToken: tok}})
	em.Result.AddEdge(edge)
	// emit DI contract event (Consumer)
	h.emitDIContractEvent(tok, basetypes.ContractRoleConsumer, classID, int(dec.StartPoint().Row)+1, em)
}

// findReturnedConfigObject finds the returned configuration object
func findReturnedConfigObject(body *sitter.Node) *sitter.Node {
	var cfg *sitter.Node
	walkNodes(body, func(m *sitter.Node) {
		if cfg != nil || m.Type() != "return_statement" {
			return
		}
		for i := 0; i < int(m.NamedChildCount()); i++ {
			c := m.NamedChild(i)
			if c != nil && c.Type() == "object" {
				cfg = c
				return
			}
		}
	})
	return cfg
}

// emitProvidersFromObject emits provider edges from the configuration object
func (h *TSHandler) emitProvidersFromObject(config *sitter.Node, src []byte, classID string, em *tsemitter.NodeEmitter, originTag string) {
	providersNode := objectFieldValue(config, src, "providers")
	if providersNode == nil || providersNode.Type() != "array" {
		return
	}
	for i := 0; i < int(providersNode.NamedChildCount()); i++ {
		entry := providersNode.NamedChild(i)
		if entry == nil || entry.Type() != "object" {
			continue
		}
		abstract := objectFieldToken(entry, src, "provide")
		if abstract == "" {
			continue
		}
		if concrete := objectFieldIdentifier(entry, src, "useClass"); concrete != "" {
			toNode := basetypes.ToNode{Name: concrete, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeProvides, Line: int(entry.StartPoint().Row) + 1, Meta: map[string]any{basetypes.MetaProvidesFor: abstract, basetypes.MetaBinding: "useClass"}})
			em.Result.AddEdge(edge)
			h.emitDIContractEvent(abstract, basetypes.ContractRoleProvider, classID, int(entry.StartPoint().Row)+1, em)
			continue
		}
		for _, variant := range []string{"useValue", "useFactory", "useExisting"} {
			if objectFieldValue(entry, src, variant) == nil {
				continue
			}
			toNode := basetypes.ToNode{Name: abstract, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeProvides, Line: int(entry.StartPoint().Row) + 1, Meta: map[string]any{basetypes.MetaDIToken: abstract, basetypes.MetaBinding: variant}})
			em.Result.AddEdge(edge)
			h.emitDIContractEvent(abstract, basetypes.ContractRoleProvider, classID, int(entry.StartPoint().Row)+1, em)
			break
		}
	}
}

// emitDispatchFromDecorator emits dispatch decorator edges
func (h *TSHandler) emitDispatchFromDecorator(dec *sitter.Node, src []byte, methodID string, em *tsemitter.NodeEmitter) {
	callNode := nestDecoratorCall(dec)
	if callNode == nil {
		return
	}
	fn := callNode.ChildByFieldName("function")
	if fn == nil || fn.Type() != "identifier" {
		return
	}
	decoratorName := fn.Content(src)
	binding, imported := tsImportBindingFor(em.Result, decoratorName)
	if !imported || binding.ImportPath != "@nestjs/common" || !tsImportVisibleAtCall(callNode, decoratorName, src) {
		return
	}
	decoratorName = binding.ImportedName
	entryMethod, ok := nestDispatchDecorators[decoratorName]
	if !ok {
		return
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	argCount := nestDispatchArgCount(decoratorName)
	for j := 0; j < int(args.NamedChildCount()); j++ {
		arg := args.NamedChild(j)
		if arg == nil || arg.Type() != "identifier" {
			continue
		}
		argClass := arg.Content(src)
		toNode := basetypes.ToNode{TypeName: "*", Method: entryMethod, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false}
		toNode.ArgCount = argCount
		meta := map[string]any{basetypes.MetaDispatchDecorator: decoratorName}
		basetypes.StampReceiverTypeEvidence(meta, em.Result, argClass, basetypes.ReceiverEvidenceExplicit)
		edge := em.Edge(tsemitter.EdgeSpec{From: methodID, To: toNode, Kind: basetypes.EdgeCalls, SourceNode: dec, Meta: meta})
		em.Result.AddEdge(edge)
	}
}

// nestDispatchArgCount returns the number of entry method arguments for each NestJS dispatch decorator
func nestDispatchArgCount(decoratorName string) *basetypes.ArityRange {
	counts := map[string]int{
		"UseGuards":       1, // canActivate(context)
		"UseInterceptors": 2, // intercept(context, next)
		"UseFilters":      2, // catch(exception, host)
		"UsePipes":        2, // transform(value, metadata)
	}
	if n, ok := counts[decoratorName]; ok {
		v := n
		return basetypes.ArityPtr(basetypes.ExactArity(v))
	}
	return nil
}

// emitDIContractEvent emits a DI contract event node (for parser_bridge to generate ContractDI)
func (h *TSHandler) emitDIContractEvent(token, role, classID string, line int, em *tsemitter.NodeEmitter) {
	contractID := graphrelations.BuildContractID("di", role, token)
	eventTo := basetypes.ToNode{
		FilePath:   em.FilePath,
		NodeKind:   basetypes.KindEvent,
		Name:       token,
		StartLine:  line,
		PkgName:    "di",
		Language:   basetypes.LanguageTypeScript,
		IsResolved: true,
	}
	eventID := em.ToNodeID(eventTo)
	em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: role == basetypes.ContractRoleProvider,
		ID: eventID, Kind: basetypes.KindEvent, Name: token,
		FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
		StartLine: line, EndLine: line,
		Meta: map[string]any{
			basetypes.MetaEventKind: basetypes.EventKindDI, basetypes.MetaDIToken: token,
			basetypes.MetaRole: role, basetypes.MetaFramework: basetypes.FrameworkNestJS,
			basetypes.MetaContractID: contractID,
		},
	}))
	edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: eventTo, Kind: basetypes.EdgeEmits, Line: line})
	em.Result.AddEdge(edge)
}
