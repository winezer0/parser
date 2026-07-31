package golang

import (
	"crypto/sha1"
	"encoding/hex"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goStringContext string context type
type goStringContext string

const (
	stringCtxMetric   goStringContext = "metric"
	stringCtxErrorMsg goStringContext = "error_msg"
	stringCtxRoute    goStringContext = "route"
)

// goMetricMethods indicator method name collection
var goMetricMethods = map[string]bool{
	"Increment": true, "Decrement": true, "Count": true,
	"Gauge": true, "Histogram": true, "Distribution": true,
	"Timing": true, "TimeInMilliseconds": true, "Event": true, "ServiceCheck": true,
}

// goErrorMessageCalls error message call mapping
var goErrorMessageCalls = map[[2]string]bool{
	{"errors", "New"}: true, {"fmt", "Errorf"}: true,
	{"xerrors", "New"}: true, {"xerrors", "Errorf"}: true,
}

// goRouteMethods routing method name collection
var goRouteMethods = map[string]bool{
	"Handle": true, "HandleFunc": true,
	"Get": true, "Post": true, "Put": true, "Delete": true,
	"Patch": true, "Options": true, "Head": true, "Connect": true, "Trace": true,
	"GET": true, "POST": true, "PUT": true, "DELETE": true, "PATCH": true,
	"OPTIONS": true, "HEAD": true, "CONNECT": true, "TRACE": true,
}

// goStringEvent Delayed logging of string observation events
type goStringEvent struct {
	context goStringContext
	method  string
	value   string
	line    int
}

// detectGoMetric detection indicator call
func detectGoMetric(callExpr *sitter.Node, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if !goMetricMethods[method] {
		return "", false
	}
	return firstStringLiteralArg(callExpr, src)
}

// detectGoErrorMessage detect error message call
func detectGoErrorMessage(callExpr *sitter.Node, receiver, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if !goErrorMessageCalls[[2]string{receiver, method}] {
		return "", false
	}
	return firstStringLiteralArg(callExpr, src)
}

// detectGoRoute detects route registration calls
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

// looksLikeRoute checks if a string looks like a route path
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

// firstStringLiteralArg gets the first string literal parameter of the call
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

// emitGoStringEvents emits strings to observe nodes and edges
func (h *GoHandler) emitGoStringEvents(events []goStringEvent, callerLookup func(line int) string, em *tsemitter.NodeEmitter) {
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
			em.Result.AddNode(em.PrepareNode(n))
		}
		edge := &basetypes.Edge{
			From: callerID, To: strID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaContext: string(e.context), basetypes.MetaMethod: e.method},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// goStringNodeID returns the canonical ID of a string node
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
