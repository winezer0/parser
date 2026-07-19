package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// goViperReadMethods 是 viper 读取方法名集合
var goViperReadMethods = map[string]struct{}{
	"Get": {}, "GetBool": {}, "GetDuration": {}, "GetFloat32": {}, "GetFloat64": {},
	"GetInt": {}, "GetInt32": {}, "GetInt64": {}, "GetIntSlice": {},
	"GetSizeInBytes": {}, "GetString": {}, "GetStringMap": {},
	"GetStringMapString": {}, "GetStringMapStringSlice": {}, "GetStringSlice": {},
	"GetTime": {}, "GetUint": {}, "GetUint16": {}, "GetUint32": {}, "GetUint64": {},
	"IsSet": {},
}

// goConfigEvent 延迟记录配置访问事件
type goConfigEvent struct {
	source string
	op     string
	method string
	key    string
	line   int
}

// goConfigMethod 返回配置访问方法的分类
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

// goConfigSourceImported 检查文件是否导入了配置源包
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

// detectGoConfigKey 从调用表达式中检测配置键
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

// emitGoConfigKeys 将延迟的配置记录转换为 KindConfigKey 节点和边
func (h *GoHandler) emitGoConfigKeys(events []goConfigEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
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
			contractID := basetypes.BuildContractID("env", e.op, e.key)
			node := &basetypes.Node{
				ID: keyID, Kind: basetypes.KindConfigKey, Name: e.key,
				FilePath: em.FilePath, Language: basetypes.LanguageGo, Ecosys: e.source,
				Meta: map[string]any{
					basetypes.MetaSource:     e.source,
					basetypes.MetaKey:        e.key,
					basetypes.MetaContractID: contractID,
				},
			}
			em.Result.AddPreparedNode(em.PrepareNodeObj(node))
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
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
}

// goConfigNodeID 返回配置键节点的规范 ID
func goConfigNodeID(source, key string, pc *basetypes.ParserContext) string {
	if source == "" {
		source = "internal"
	}
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: source, Name: key, IsResolved: true},
		pc,
	)
}

// ProcessConfigKeys 配置键引用检测
// 实现 ConfigProcessor 接口
func (h *GoHandler) ProcessConfigKeys(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoConfigKeys(state.configEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}
