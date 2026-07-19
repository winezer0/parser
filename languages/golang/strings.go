package golang

import (
	"crypto/sha1"
	"encoding/hex"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// goStringContext 字符串上下文类型
type goStringContext string

const (
	stringCtxMetric   goStringContext = "metric"
	stringCtxErrorMsg goStringContext = "error_msg"
	stringCtxRoute    goStringContext = "route"
)

// goMetricMethods 指标方法名集合
var goMetricMethods = map[string]bool{
	"Increment": true, "Decrement": true, "Count": true,
	"Gauge": true, "Histogram": true, "Distribution": true,
	"Timing": true, "TimeInMilliseconds": true, "Event": true, "ServiceCheck": true,
}

// goErrorMessageCalls 错误消息调用映射
var goErrorMessageCalls = map[[2]string]bool{
	{"errors", "New"}: true, {"fmt", "Errorf"}: true,
	{"xerrors", "New"}: true, {"xerrors", "Errorf"}: true,
}

// goRouteMethods 路由方法名集合
var goRouteMethods = map[string]bool{
	"Handle": true, "HandleFunc": true,
	"Get": true, "Post": true, "Put": true, "Delete": true,
	"Patch": true, "Options": true, "Head": true, "Connect": true, "Trace": true,
	"GET": true, "POST": true, "PUT": true, "DELETE": true, "PATCH": true,
	"OPTIONS": true, "HEAD": true, "CONNECT": true, "TRACE": true,
}

// goStringEvent 延迟记录的字符串观察事件
type goStringEvent struct {
	context goStringContext
	method  string
	value   string
	line    int
}

// detectGoMetric 检测指标调用
func detectGoMetric(callExpr *sitter.Node, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if !goMetricMethods[method] {
		return "", false
	}
	return firstStringLiteralArg(callExpr, src)
}

// detectGoErrorMessage 检测错误消息调用
func detectGoErrorMessage(callExpr *sitter.Node, receiver, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if !goErrorMessageCalls[[2]string{receiver, method}] {
		return "", false
	}
	return firstStringLiteralArg(callExpr, src)
}

// detectGoRoute 检测路由注册调用
func detectGoRoute(callExpr *sitter.Node, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if !goRouteMethods[method] {
		return "", false
	}
	value, ok := firstStringLiteralArg(callExpr, src)
	if !ok {
		return "", false
	}
	if !looksLikeRoute(value) {
		return "", false
	}
	return value, true
}

// looksLikeRoute 检查字符串是否像路由路径
func looksLikeRoute(s string) bool {
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "/") {
		return true
	}
	for _, m := range []string{"GET ", "POST ", "PUT ", "DELETE ", "PATCH ", "OPTIONS ", "HEAD "} {
		if strings.HasPrefix(s, m) {
			return true
		}
	}
	return false
}

// firstStringLiteralArg 获取调用的第一个字符串字面量参数
func firstStringLiteralArg(callExpr *sitter.Node, src []byte) (string, bool) {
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

// emitGoStringEvents 发射字符串观察节点和边
func (h *GoHandler) emitGoStringEvents(events []goStringEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		strID := goStringNodeID(e.context, e.value, em.Context)
		if _, ok := seen[strID]; !ok {
			seen[strID] = struct{}{}
			n := &basetypes.Node{
				ID: strID, Kind: basetypes.KindString, Name: e.value,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: map[string]any{basetypes.MetaContext: string(e.context), basetypes.MetaValue: e.value},
			}
			em.Result.AddPreparedNode(em.PrepareNodeObj(n))
		}
		edge := &basetypes.Edge{
			From: callerID, To: strID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaContext: string(e.context), basetypes.MetaMethod: e.method},
		}
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
}

// goStringNodeID 返回字符串节点的规范 ID
func goStringNodeID(ctx goStringContext, value string, pc *basetypes.ParserContext) string {
	if len(value) > 200 {
		h := sha1.Sum([]byte(value))
		return basetypes.ToNodeIDWithContext(
			basetypes.ToNode{NodeKind: basetypes.KindString, Language: string(ctx), Name: "sha1:" + hex.EncodeToString(h[:])[:16], IsResolved: true},
			pc,
		)
	}
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindString, Language: string(ctx), Name: value, IsResolved: true},
		pc,
	)
}
