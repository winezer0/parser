package csharp

import (
	"github.com/winezer0/parser/languages/csharp/syntax"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var csEnvRe = regexp.MustCompile(`Environment\.GetEnvironmentVariable\s*\(\s*"([^"]+)"`)

func (h *CSharpHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := buildFuncRanges(em.Result)
	functionBodies := buildCSharpFunctionBodyIndex(em.Root, funcRanges, em.Result, src)
	calls := make(map[int]*sitter.Node)
	syntax.Walk(em.Root, func(node *sitter.Node) bool {
		if node.Type() == "invocation_expression" {
			calls[int(node.StartByte())] = node
		}
		return true
	})
	seen := make(map[string]struct{})
	for _, match := range csEnvRe.FindAllStringSubmatchIndex(string(src), -1) {
		if len(match) < 4 || match[2] < 0 {
			continue
		}
		callNode := calls[match[0]]
		if callNode == nil {
			continue
		}
		key := string(src[match[2]:match[3]])
		args := callNode.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() != 1 || strings.Contains(key, "\\") {
			continue
		}
		arg := csArgumentExpression(args.NamedChild(0))
		if arg == nil || arg.Type() != "string_literal" || arg.Content(src) != "\""+key+"\"" {
			continue
		}
		line := int(callNode.StartPoint().Row) + 1
		callerID := csharpOwnerIDAt(callNode, functionBodies, funcRanges)
		if callerID == "" {
			continue
		}
		keyID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: "env", Name: key, IsResolved: true})
		if _, ok := seen[keyID]; !ok {
			seen[keyID] = struct{}{}
			contractID := graphrelations.BuildContractID("env", "read", key)
			node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
				ID: keyID, Kind: basetypes.KindConfigKey, Name: key, Language: basetypes.LanguageCSharp, Ecosys: "env",
				StartLine: line, EndLine: line,
				Meta: map[string]any{
					basetypes.MetaSource:     "env",
					basetypes.MetaKey:        key,
					basetypes.MetaContractID: contractID,
				},
			})
			em.Result.AddNode(node)
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNode{ID: keyID, IsResolved: true},
			Kind: basetypes.EdgeReadsConfig, Line: line,
			SourceNode: callNode, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(callNode.StartPoint().Column),
			Origin: basetypes.OriginASTInferred,
		}))
	}
}
