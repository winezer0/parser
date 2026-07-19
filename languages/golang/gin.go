package golang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// goGinRouteMethods Gin 路由方法名
var goGinRouteMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "DELETE": true,
	"PATCH": true, "OPTIONS": true, "HEAD": true, "CONNECT": true,
	"Any": true, "Handle": true, "HandleFunc": true,
}

// goGinEvent 延迟记录的 Gin 路由事件
type goGinEvent struct {
	method string
	path   string
	line   int
}

// ginDispatchRe 匹配 Gin 中间件链分发器：handlers[i](c) 模式
var ginDispatchRe = regexp.MustCompile(`\bhandlers\s*\[[^\]]+\]\s*\(`)

// ginRegisterRe 匹配 Gin 路由/中间件注册动词
var ginRegisterRe = regexp.MustCompile(`\.(GET|POST|PUT|DELETE|PATCH|HEAD|OPTIONS|Any|Match|Handle|Use)\s*\(`)

// detectGoGinRoute 检测 Gin 路由注册
func detectGoGinRoute(callExpr *sitter.Node, receiver, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if receiver != "" && !strings.Contains(receiver, "gin") && !strings.Contains(receiver, "router") {
		return "", false
	}
	if !goGinRouteMethods[method] {
		return "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() == 0 {
		return "", false
	}
	firstArg := args.NamedChild(0)
	if firstArg == nil {
		return "", false
	}
	if firstArg.Type() != "interpreted_string_literal" && firstArg.Type() != "raw_string_literal" {
		return "", false
	}
	path := strings.Trim(firstArg.Content(src), "\"`")
	if path == "" || !strings.HasPrefix(path, "/") {
		return "", false
	}
	return path, true
}

// emitGoGinRoutes 发射 Gin 路由事件节点
// 每个 HTTP 方法+路径组合生成独立节点，节点 ID 使用标准 ToNode 编码格式
// 路径自动规范化为 {p1}, {p2}... 形式，并附带 contract_id
func (h *GoHandler) emitGoGinRoutes(events []goGinEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		// 路径规范化：:id / <int:id> / {id} → {p1}...，保留原始参数名
		canonical, paramNames := basetypes.NormalizeRoutePath(e.path)
		contractID := basetypes.BuildContractID("http", e.method, canonical)

		// 使用 ToNode 标准化编码构造节点 ID，Method 字段携带 HTTP 方法
		routeToNode := basetypes.ToNode{
			NodeKind:   basetypes.KindEvent,
			Name:       canonical,
			Method:     e.method,
			FilePath:   em.FilePath,
			IsResolved: true,
		}
		routeID := basetypes.ToNodeIDWithContext(routeToNode, em.Context)
		if _, ok := seen[routeID]; !ok {
			seen[routeID] = struct{}{}
			meta := map[string]any{
				basetypes.MetaEventKind:  "route",
				basetypes.MetaPath:       canonical,
				basetypes.MetaHTTPMethod: e.method,
				basetypes.MetaFramework:  "gin",
				basetypes.MetaContractID: contractID,
			}
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			node := &basetypes.Node{
				ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: meta,
			}
			em.Result.AddNode(em.PrepareNode(node))
		}
		edge := &basetypes.Edge{
			From: callerID, To: routeID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{
				basetypes.MetaMethod:     e.method,
				basetypes.MetaFramework:  "gin",
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// mineGinMiddleware 扫描源码标记 Gin 中间件链分发器和路由注册
func (h *GoHandler) mineGinMiddleware(src []byte, em *basetypes.NodeEmitter) {
	hasDispatch := ginDispatchRe.Match(src)
	hasRegister := ginRegisterRe.Match(src)
	if !hasDispatch && !hasRegister {
		return
	}
	funcRanges := langutils.BuildFuncRanges(em.Result)
	nodeByID := map[string]*basetypes.Node{}
	for _, n := range em.Result.Nodes {
		if n.Kind == basetypes.KindMethod || n.Kind == basetypes.KindFunction {
			nodeByID[n.ID] = n
		}
	}
	if hasDispatch {
		for _, m := range ginDispatchRe.FindAllIndex(src, -1) {
			n := nodeByID[langutils.FindEnclosingFunc(funcRanges, langutils.LineAt(src, m[0]))]
			if n == nil {
				continue
			}
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaGinDispatcher] = true
		}
	}
	if hasRegister {
		for _, m := range ginRegisterRe.FindAllIndex(src, -1) {
			args := goBalancedCallArgs(src, m[1]-1)
			names := ginHandlerIdents(args)
			if len(names) == 0 {
				continue
			}
			n := nodeByID[langutils.FindEnclosingFunc(funcRanges, langutils.LineAt(src, m[0]))]
			if n == nil {
				continue
			}
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			existing, _ := n.Meta[basetypes.MetaGinHandlers].([]string)
			n.Meta[basetypes.MetaGinHandlers] = ginDedupAppend(existing, names)
		}
	}
}

// goBalancedCallArgs 返回从 openParenIdx 处 '(' 到匹配 ')' 之间的源码
func goBalancedCallArgs(src []byte, openParenIdx int) string {
	if openParenIdx < 0 || openParenIdx >= len(src) || src[openParenIdx] != '(' {
		return ""
	}
	depth := 0
	i := openParenIdx
	for i < len(src) {
		switch src[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return string(src[openParenIdx+1 : i])
			}
		case '"', '\'', '`':
			q := src[i]
			i++
			for i < len(src) && src[i] != q {
				if src[i] == '\\' && q != '`' {
					i++
				}
				i++
			}
		}
		i++
	}
	return ""
}

// ginHandlerIdents 从注册调用参数中提取处理器标识符
func ginHandlerIdents(args string) []string {
	var out []string
	for _, part := range ginSplitTopLevelCommas(args) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if part[0] == '"' || part[0] == '`' || strings.HasPrefix(part, "func") {
			continue
		}
		if i := strings.IndexByte(part, '('); i >= 0 {
			part = part[:i]
		}
		if i := strings.LastIndexByte(part, '.'); i >= 0 {
			part = part[i+1:]
		}
		part = strings.TrimSpace(part)
		if part != "" && ginIsIdent(part) {
			out = append(out, part)
		}
	}
	return out
}

// ginSplitTopLevelCommas 按顶层逗号分割参数字符串
func ginSplitTopLevelCommas(s string) []string {
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// ginIsIdent 判断字符串是否为合法 Go 标识符
func ginIsIdent(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (i > 0 && b >= '0' && b <= '9') {
			continue
		}
		return false
	}
	return len(s) > 0
}

// ginDedupAppend 去重追加字符串切片
func ginDedupAppend(existing, add []string) []string {
	seen := map[string]bool{}
	for _, s := range existing {
		seen[s] = true
	}
	for _, s := range add {
		if !seen[s] {
			seen[s] = true
			existing = append(existing, s)
		}
	}
	return existing
}
