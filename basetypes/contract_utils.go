package basetypes

import (
	"fmt"
	"regexp"
	"strings"
)

// paramPatterns 匹配常见路径参数风格并规范化为 {param}
// 支持: :param, <type:param>, {param}
var paramPatterns = regexp.MustCompile(`:(\w+)|<(\w+(?::\w+)?)>|\{(\w+)\}`)

// tplBasePrefix 匹配 JS/TS 模板字面量占位符前缀
var tplBasePrefix = regexp.MustCompile(`^/?\$\{[^}]+\}`)

// tplInlineParam 匹配路径段中的行内模板占位符
var tplInlineParam = regexp.MustCompile(`\$\{([^}]+)\}|\$([a-zA-Z_][a-zA-Z0-9_]*)`)

// NormalizeRoutePath 将各种框架的路径参数统一规范化为 {p1}, {p2}... 形式
// 参数 rawPath: 原始路由路径，如 "/users/:id" 或 "/users/<int:id>" 或 "/users/{id}"
// 返回值 canonical: 规范路径，如 "/users/{p1}"
// 返回值 paramNames: 原始参数名列表（保持声明顺序）
func NormalizeRoutePath(rawPath string) (canonical string, paramNames []string) {
	path := strings.Trim(rawPath, " \t\"'`")

	// 去 scheme + authority
	if idx := strings.Index(path, "://"); idx >= 0 {
		rest := path[idx+3:]
		if slash := strings.Index(rest, "/"); slash >= 0 {
			path = rest[slash:]
		} else {
			path = "/"
		}
	}

	// 去模板字面量前缀（如 ${API_URL}）
	path = tplBasePrefix.ReplaceAllString(path, "")

	// 行内模板占位符 → {name}
	path = tplInlineParam.ReplaceAllStringFunc(path, func(m string) string {
		sub := tplInlineParam.FindStringSubmatch(m)
		name := sub[1]
		if name == "" {
			name = sub[2]
		}
		return "{" + name + "}"
	})

	// 规范化参数占位符为 {p1}, {p2}...
	var counter int
	path = paramPatterns.ReplaceAllStringFunc(path, func(m string) string {
		counter++
		sub := paramPatterns.FindStringSubmatch(m)
		var name string
		for i := 1; i < len(sub); i++ {
			if sub[i] != "" {
				name = sub[i]
				break
			}
		}
		// 去类型限定符前缀（<int:id> 中的 int:）
		if idx := strings.Index(name, ":"); idx >= 0 {
			name = name[idx+1:]
		}
		paramNames = append(paramNames, name)
		return fmt.Sprintf("{p%d}", counter)
	})

	// 确保前导 /
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// 去尾 /（保留根路径）
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}

	return path, paramNames
}

// BuildContractID 构建契约规范化ID
// 格式: <type>::<method>::<canonicalPath>
// 例: BuildContractID("http", "GET", "/api/users/{p1}") → "http::GET::/api/users/{p1}"
func BuildContractID(typ, method, canonicalPath string) string {
	if method == "" {
		return fmt.Sprintf("%s::%s", typ, canonicalPath)
	}
	return fmt.Sprintf("%s::%s::%s", typ, method, canonicalPath)
}
