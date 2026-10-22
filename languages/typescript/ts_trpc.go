// Package typescript tRPC route detection (Provider + Consumer)
package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// tRPC router procedures: .query(), .mutation(), .subscription()
var trpcConsumerRe = regexp.MustCompile(`^trpc\.([A-Za-z_$][\w$]*)\.([A-Za-z_$][\w$]*)\.(useQuery|useMutation|useSubscription)$`)

// emitTRPCRoutes detects tRPC route contracts from indexed call expressions.
func (h *TSHandler) emitTRPCRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "createTRPCRouter") && !strings.Contains(text, "trpc.") {
		return
	}
	emitTRPCProviders(index, src, em)
	emitTRPCConsumers(index, src, em)
}

// emitTRPCProviders emits contracts for query, mutation, and subscription procedures.
func emitTRPCProviders(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	for _, call := range index.Nodes("call_expression") {
		router, proc, ok := trpcProcedureName(call, src)
		if !ok {
			continue
		}
		line := int(call.StartPoint().Row) + 1
		contractID := graphrelations.BuildContractID("trpc", "RPC", router+"."+proc)
		col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindEvent, Name: proc, QualName: router + "." + proc,
			Ecosys: basetypes.FrameworkTRPC, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: line, EndLine: line, StartCol: col, EndCol: col,
			Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindRoute, basetypes.MetaPath: router + "." + proc,
				basetypes.MetaHTTPMethod: "RPC", basetypes.MetaFramework: basetypes.FrameworkTRPC,
				basetypes.MetaContractID: contractID,
			},
		}))
	}
}

// emitTRPCConsumers emits contracts for client-side tRPC hooks.
func emitTRPCConsumers(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	for _, call := range index.Nodes("call_expression") {
		function := call.ChildByFieldName("function")
		if function == nil || function.Type() != "member_expression" {
			continue
		}
		m := trpcConsumerRe.FindStringSubmatch(function.Content(src))
		if m == nil {
			continue
		}
		router := m[1]
		proc := m[2]
		line := int(call.StartPoint().Row) + 1
		contractID := graphrelations.BuildContractID("trpc", "RPC", router+"."+proc)
		col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindEvent, Name: proc, QualName: router + "." + proc,
			Ecosys: basetypes.FrameworkTRPC, FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: line, EndLine: line, StartCol: col, EndCol: col,
			Meta: map[string]any{
				basetypes.MetaRole:      basetypes.ContractRoleConsumer,
				basetypes.MetaEventKind: basetypes.EventKindRoute, basetypes.MetaPath: router + "." + proc,
				basetypes.MetaHTTPMethod: "RPC", basetypes.MetaFramework: basetypes.FrameworkTRPC,
				basetypes.MetaContractID: contractID,
			},
		}))
	}
}

// trpcProcedureName identifies a provider procedure call from its AST function member.
func trpcProcedureName(call *sitter.Node, src []byte) (string, string, bool) {
	if call == nil {
		return "", "", false
	}
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != "member_expression" {
		return "", "", false
	}
	property := function.ChildByFieldName("property")
	if property == nil {
		return "", "", false
	}
	procedure := property.Content(src)
	if procedure != "query" && procedure != "mutation" && procedure != "subscription" {
		return "", "", false
	}
	arguments := call.ChildByFieldName("arguments")
	if arguments == nil || arguments.NamedChildCount() == 0 {
		return "", "", false
	}
	first := arguments.NamedChild(0)
	if first == nil {
		return "", "", false
	}
	switch first.Type() {
	case "object", "arrow_function", "function_expression":
	default:
		return "", "", false
	}
	pair := call.Parent()
	if pair == nil || pair.Type() != "pair" {
		return "", "", false
	}
	value := pair.ChildByFieldName("value")
	key := pair.ChildByFieldName("key")
	if value == nil || !value.Equal(call) || key == nil {
		return "", "", false
	}
	object := pair.Parent()
	if object == nil || object.Type() != "object" {
		return "", "", false
	}
	routerArgs := object.Parent()
	if routerArgs == nil || routerArgs.Type() != "arguments" {
		return "", "", false
	}
	routerCall := routerArgs.Parent()
	if routerCall == nil || routerCall.Type() != "call_expression" {
		return "", "", false
	}
	routerFn := routerCall.ChildByFieldName("function")
	if routerFn == nil || routerFn.Type() != "identifier" || routerFn.Content(src) != "createTRPCRouter" {
		return "", "", false
	}
	if key.Type() != "property_identifier" && key.Type() != "string" {
		return "", "", false
	}
	name := key.Content(src)
	if key.Type() == "string" {
		name = tsStaticStringArg(key, src)
	}
	if name == "" {
		return "", "", false
	}
	router := "router"
	if declaration := routerCall.Parent(); declaration != nil && declaration.Type() == "variable_declarator" {
		if binding := declaration.ChildByFieldName("name"); binding != nil && binding.Type() == "identifier" {
			router = binding.Content(src)
		}
	}
	return router, name, true
}
