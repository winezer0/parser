// Package typescript tRPC route detection (Provider + Consumer)
package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// tRPC router procedures: .query(), .mutation(), .subscription()
var trpcRouterRe = regexp.MustCompile(`createTRPCRouter\s*\(\s*{`)
var trpcConsumerRe = regexp.MustCompile(`^trpc\.([A-Za-z_$][\w$]*)\.([A-Za-z_$][\w$]*)\.(useQuery|useMutation|useSubscription)$`)

// emitTRPCRoutes detects tRPC route contracts from indexed call expressions.
func (h *TSHandler) emitTRPCRoutes(index *langutils.SyntaxNodeIndex, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "createTRPCRouter") && !strings.Contains(text, "trpc.") {
		return
	}
	emitTRPCProviders(index, text, src, em)
	emitTRPCConsumers(index, src, em)
}

// emitTRPCProviders emits contracts for query, mutation, and subscription procedures.
func emitTRPCProviders(index *langutils.SyntaxNodeIndex, text string, src []byte, em *tsemitter.NodeEmitter) {
	router := extractTRPCRouterName(text)
	if router == "" {
		router = "router"
	}
	seen := make(map[string]struct{})
	for _, call := range index.Nodes("call_expression") {
		proc, ok := trpcProcedureName(call, src)
		if !ok {
			continue
		}
		line := int(call.StartPoint().Row) + 1
		contractID := graphrelations.BuildContractID("trpc", "RPC", router+"."+proc)
		key := contractID
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		node := &basetypes.Node{
			ID: contractID, Kind: basetypes.KindEvent, Name: proc,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindRoute,
				basetypes.MetaPath:       router + "." + proc,
				basetypes.MetaHTTPMethod: "RPC",
				basetypes.MetaFramework:  basetypes.FrameworkTRPC,
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

// emitTRPCConsumers emits contracts for client-side tRPC hooks.
func emitTRPCConsumers(index *langutils.SyntaxNodeIndex, src []byte, em *tsemitter.NodeEmitter) {
	seen := make(map[string]struct{})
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
		key := contractID
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		node := &basetypes.Node{
			ID: contractID, Kind: basetypes.KindEvent, Name: proc,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindRoute,
				basetypes.MetaPath:       router + "." + proc,
				basetypes.MetaHTTPMethod: "RPC",
				basetypes.MetaFramework:  basetypes.FrameworkTRPC,
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

// trpcProcedureName identifies a provider procedure call from its AST function member.
func trpcProcedureName(call *sitter.Node, src []byte) (string, bool) {
	if call == nil {
		return "", false
	}
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != "member_expression" {
		return "", false
	}
	property := function.ChildByFieldName("property")
	if property == nil {
		return "", false
	}
	procedure := property.Content(src)
	if procedure != "query" && procedure != "mutation" && procedure != "subscription" {
		return "", false
	}
	arguments := call.ChildByFieldName("arguments")
	if arguments == nil || arguments.NamedChildCount() == 0 {
		return "", false
	}
	first := arguments.NamedChild(0)
	if first == nil {
		return "", false
	}
	switch first.Type() {
	case "object", "arrow_function", "function_expression":
		return procedure, true
	default:
		return "", false
	}
}

func extractTRPCRouterName(text string) string {
	m := trpcRouterRe.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	idx := strings.Index(text, "createTRPCRouter")
	if idx < 0 {
		return ""
	}
	before := text[:idx]
	// look for const/let/var routerName =
	words := strings.Fields(before)
	for i := len(words) - 1; i >= 0; i-- {
		if words[i] == "=" && i > 0 {
			return strings.TrimSpace(words[i-1])
		}
	}
	return ""
}
