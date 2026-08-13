package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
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
}

// goConfigMethod returns the classification of the configuration access method
func goConfigMethod(receiver, method string) (source, op string, ok bool) {
	if receiver == "os" {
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

// goConfigSourceImported checks whether the file imports the configuration source package
func goConfigSourceImported(source string, imports map[string]string) bool {
	switch source {
	case "viper":
		for _, path := range imports {
			if strings.Contains(path, "spf13/viper") {
				return true
			}
		}
		return false
	default:
		return true
	}
}

// detectGoConfigKey detects the configuration key from the calling expression
func detectGoConfigKey(callExpr *sitter.Node, receiver, method string, src []byte) (source, op, key string, ok bool) {
	if callExpr == nil {
		return "", "", "", false
	}
	source, op, ok = goConfigMethod(receiver, method)
	if !ok {
		return "", "", "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return "", "", "", false
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() != "interpreted_string_literal" && c.Type() != "raw_string_literal" {
			continue
		}
		text := strings.Trim(c.Content(src), "\"`")
		if text == "" {
			return "", "", "", false
		}
		return source, op, text, true
	}
	return "", "", "", false
}

// emitGoConfigKeys convert deferred configuration records into KindConfigKey nodes and edges
func (h *GoHandler) emitGoConfigKeys(events []goConfigEvent, callerLookup func(line int) string, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		keyID := goConfigNodeID(e.source, e.key, em.Context)
		if _, ok := seen[keyID]; !ok {
			seen[keyID] = struct{}{}
			contractID := graphrelations.BuildContractID("env", e.op, e.key)
			node := &basetypes.Node{
				ID: keyID, Kind: basetypes.KindConfigKey, Name: e.key,
				FilePath: em.FilePath, Language: basetypes.LanguageGo, Ecosys: e.source,
				Meta: map[string]any{
					basetypes.MetaSource:     e.source,
					basetypes.MetaKey:        e.key,
					basetypes.MetaContractID: contractID,
				},
			}
			em.Result.AddNode(em.PrepareNode(node))
		}
		edgeKind := basetypes.EdgeReadsConfig
		if e.op == "write" {
			edgeKind = basetypes.EdgeWritesConfig
		}
		edge := &basetypes.Edge{
			From: callerID, To: keyID, Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaOp: e.op, basetypes.MetaMethod: e.method},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// goConfigNodeID returns the canonical ID of the configuration key node
func goConfigNodeID(source, key string, pc *basetypes.ParserContext) string {
	if source == "" {
		source = "internal"
	}
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: source, Name: key, IsResolved: true},
		pc,
	)
}

// ProcessConfigKeys configuration key reference detection
// Implement the ConfigProcessor interface
func (h *GoHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoConfigKeys(state.configEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}
