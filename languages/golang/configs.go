package golang

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goViperReadMethods is a collection of viper reading method names
var goViperReadMethods = map[string]struct{}{
	"Get": {}, "GetBool": {}, "GetDuration": {}, "GetFloat32": {}, "GetFloat64": {},
	"GetInt": {}, "GetInt32": {}, "GetInt64": {}, "GetIntSlice": {},
	"GetSizeInBytes": {}, "GetString": {}, "GetStringMap": {},
	"GetStringMapString": {}, "GetStringMapStringSlice": {}, "GetStringSlice": {},
	"GetTime": {}, "GetUint": {}, "GetUint16": {}, "GetUint32": {}, "GetUint64": {},
	"IsSet": {},
}

// goConfigEvent Delayed recording of configuration access events
type goConfigEvent struct {
	source string
	op     string
	method string
	key    string
	line   int
	node   *sitter.Node
}

// goConfigMethod returns the classification of the configuration access method
func goConfigMethod(receiver, method string, imports map[string]string) (source, op string, ok bool) {
	if receiver == "os" || imports[receiver] == "os" {
		switch method {
		case "Getenv", "LookupEnv":
			return "env", "read", true
		case "Setenv", "Unsetenv":
			return "env", "write", true
		}
	}
	if _, hit := goViperReadMethods[method]; hit {
		return "viper", "read", true
	}
	switch method {
	case "Set", "SetDefault", "SetEnvPrefix":
		return "viper", "write", true
	case "BindEnv", "BindPFlag", "BindFlagValue":
		return "viper", "register", true
	}
	return "", "", false
}

// goConfigSourceImported checks whether receiver resolves to the configuration source package.
func goConfigSourceImported(source, receiver string, imports map[string]string) bool {
	switch source {
	case "viper":
		return strings.Contains(imports[receiver], "spf13/viper")
	default:
		return true
	}
}

// detectGoConfigKey detects the configuration key from the calling expression
func detectGoConfigKey(callExpr *sitter.Node, receiver, method string, imports map[string]string, src []byte) (source, op, key string, ok bool) {
	if callExpr == nil {
		return "", "", "", false
	}
	source, op, ok = goConfigMethod(receiver, method, imports)
	if !ok {
		return "", "", "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return "", "", "", false
	}
	if args.NamedChildCount() == 0 {
		return "", "", "", false
	}
	first := args.NamedChild(0)
	if first == nil || first.Type() != "interpreted_string_literal" && first.Type() != "raw_string_literal" {
		return "", "", "", false
	}
	key, err := strconv.Unquote(first.Content(src))
	if err != nil || key == "" {
		return "", "", "", false
	}
	return source, op, key, true
}

// emitGoConfigKeys convert deferred configuration records into KindConfigKey nodes and edges
func (h *GoHandler) emitGoConfigKeys(events []goConfigEvent, owners *functions.FunctionBodyIndex, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := goConfigOwner(e.node, owners, em.Result)
		if callerID == "" {
			continue
		}
		keyID := goConfigNodeID(e.source, e.key, em)
		if _, ok := seen[keyID]; !ok {
			seen[keyID] = struct{}{}
			contractID := graphrelations.BuildContractID("env", e.op, e.key)
			em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
				ID: keyID, Kind: basetypes.KindConfigKey, Name: e.key,
				FilePath: em.FilePath, Language: basetypes.LanguageGo, Ecosys: e.source,
				StartLine: e.line, EndLine: e.line,
				Meta: map[string]any{
					basetypes.MetaSource:     e.source,
					basetypes.MetaKey:        e.key,
					basetypes.MetaContractID: contractID,
				},
			}))
		}
		edgeKind := basetypes.EdgeReadsConfig
		if e.op == "write" {
			edgeKind = basetypes.EdgeWritesConfig
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNodeFromID(keyID), Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, SourceNode: e.node,
			SourceCol: basetypes.SourceColumnFromTreeSitterColumn(e.node.StartPoint().Column), Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaOp: e.op, basetypes.MetaMethod: e.method},
		}))
	}
}

// goConfigOwner selects the narrowest emitted function body containing a call.
func goConfigOwner(node *sitter.Node, owners *functions.FunctionBodyIndex, result *basetypes.ExtractionResult) string {
	if node == nil || owners == nil {
		return ""
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "func_literal" {
			line := int(parent.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(parent.StartPoint().Column)
			for _, candidate := range result.Nodes {
				if candidate.Kind == basetypes.KindClosure && candidate.StartLine == line && candidate.StartCol == col {
					return candidate.ID
				}
			}
			return ""
		}
		if parent.Type() == "function_declaration" || parent.Type() == "method_declaration" {
			break
		}
	}
	owner, width := "", uint32(^uint32(0))
	for _, id := range owners.Order {
		body := owners.ByID[id].Body
		if body == nil || body.StartByte() > node.StartByte() || body.EndByte() < node.EndByte() {
			continue
		}
		if span := body.EndByte() - body.StartByte(); span < width {
			owner, width = id, span
		}
	}
	return owner
}

// goConfigNodeID returns the canonical ID of the configuration key node
func goConfigNodeID(source, key string, em *tsemitter.NodeEmitter) string {
	if source == "" {
		source = "internal"
	}
	return em.ToNodeID(
		basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: source, Name: key, IsResolved: true},
	)
}

// ProcessConfigKeys configuration key reference detection
// Implement the ConfigProcessor interface
func (h *GoHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	owners, _ := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	h.emitGoConfigKeys(state.configEvents, owners, em)
}
