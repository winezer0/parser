package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// goLogMethods 日志方法名映射
var goLogMethods = map[string]string{
	"Debug": "log", "Info": "log", "Warn": "log", "Warning": "log",
	"Error": "log", "Fatal": "log", "Panic": "log", "Trace": "log",
}

// goObservabilityEvent 延迟记录日志调用事件
type goObservabilityEvent struct {
	method string
	name   string
	line   int
}

// detectGoLogEvent 检测日志调用事件
func detectGoLogEvent(callExpr *sitter.Node, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if _, ok := goLogMethods[method]; !ok {
		return "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return "", false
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
			return "", false
		}
		return text, true
	}
	return "", false
}

// emitGoObservabilityEvents 发射日志事件节点和 EdgeEmits 边
func emitGoObservabilityEvents(events []goObservabilityEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		eventID := goEventNodeID(e.name)
		if _, ok := seen[eventID]; !ok {
			seen[eventID] = struct{}{}
			em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
				ID: basetypes.NodeString(eventID), Kind: basetypes.KindEvent, Name: e.name,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: map[string]any{basetypes.MetaEventKind: "log", basetypes.MetaName: e.name},
			})
		}
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(callerID), To: basetypes.NodeString(eventID), Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method},
		})
	}
}

// goEventNodeID 返回事件节点的规范 ID
func goEventNodeID(name string) string {
	return string(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: name, Language: "log", IsResolved: false}.ToNodeID())
}
