package java

import (
	"regexp"
	"strings"
)

// React Native JVM native-module 支持
// Java native module 是一个类，其 @ReactMethod 注解的方法可以从 JS 调用
// JS 模块名是 getName() 返回的字符串（或 @ReactModule(name=...) 覆盖）

var (
	javaClassDeclRe     = regexp.MustCompile(`\bclass\s+([A-Za-z_]\w*)`)
	javaGetNameReturnRe = regexp.MustCompile(`getName\s*\(\s*\)\s*\{[^{}]*return\s+"([^"]+)"`)
	javaReactModuleNmRe = regexp.MustCompile(`@ReactModule\s*\(\s*name\s*=\s*"([^"]+)"`)
)

// extractJavaRNModuleNames 将每个类名映射到其暴露给 React Native 的 JS 模块名
// 解析优先级（后者覆盖）：类名 → getName() 字符串返回 → @ReactModule(name=...)
func extractJavaRNModuleNames(src []byte) map[string]string {
	s := string(src)
	out := map[string]string{}
	prevEnd := 0
	for _, loc := range javaClassDeclRe.FindAllStringSubmatchIndex(s, -1) {
		className := s[loc[2]:loc[3]]
		module := className

		// 类体范围（平衡括号）用于 getName() 检查
		bodyOpen := strings.IndexByte(s[loc[1]:], '{')
		bodyEnd := len(s)
		if bodyOpen >= 0 {
			bodyOpen += loc[1]
			if e := javaMatchBrace(s, bodyOpen); e > bodyOpen {
				bodyEnd = e
				if m := javaGetNameReturnRe.FindStringSubmatch(s[bodyOpen:bodyEnd]); m != nil {
					module = m[1]
				}
			}
		}

		// @ReactModule(name=...) 位于类关键字之前的注解带中
		bandStart := min(prevEnd, loc[0])
		if m := javaReactModuleNmRe.FindStringSubmatch(s[bandStart:loc[0]]); m != nil {
			module = m[1]
		}

		out[className] = module
		prevEnd = max(prevEnd, bodyEnd)
	}
	return out
}

// javaMatchBrace 返回与 openIdx 处 '{' 匹配的 '}' 之后的索引
func javaMatchBrace(s string, openIdx int) int {
	if openIdx < 0 || openIdx >= len(s) || s[openIdx] != '{' {
		return -1
	}
	depth := 0
	for i := openIdx; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

// javaHasReactMethod 判断是否有 @ReactMethod 注解
func javaHasReactMethod(annos []javaAnnotation) bool {
	for _, a := range annos {
		if a.name == "ReactMethod" {
			return true
		}
	}
	return false
}

// javaReactPropRe 匹配 @ReactProp(name = "x")
var javaReactPropRe = regexp.MustCompile(`@ReactProp\s*\(\s*name\s*=\s*"([^"]+)"`)

// javaFabricManager 发现的原生视图管理器
type javaFabricManager struct {
	component string
	props     []string
	line      int
}

// extractJavaFabricManagers 查找带有 @ReactProp 方法的类（React Native 视图管理器）
func extractJavaFabricManagers(src []byte, rnModules map[string]string) []javaFabricManager {
	s := string(src)
	propLocs := javaReactPropRe.FindAllStringSubmatchIndex(s, -1)
	if len(propLocs) == 0 {
		return nil
	}
	type span struct {
		name       string
		start, end int
	}
	var spans []span
	for _, loc := range javaClassDeclRe.FindAllStringSubmatchIndex(s, -1) {
		className := s[loc[2]:loc[3]]
		end := len(s)
		if bodyOpen := strings.IndexByte(s[loc[1]:], '{'); bodyOpen >= 0 {
			bodyOpen += loc[1]
			if e := javaMatchBrace(s, bodyOpen); e > bodyOpen {
				end = e
			}
		}
		spans = append(spans, span{name: className, start: loc[0], end: end})
	}
	classForOff := func(off int) (string, bool) {
		for _, sp := range spans {
			if off >= sp.start && off < sp.end {
				return sp.name, true
			}
		}
		return "", false
	}
	propsByClass := map[string][]string{}
	lineByClass := map[string]int{}
	var order []string
	for _, loc := range propLocs {
		cls, ok := classForOff(loc[0])
		if !ok {
			continue
		}
		if _, seen := propsByClass[cls]; !seen {
			order = append(order, cls)
			lineByClass[cls] = lineAt(src, loc[0])
		}
		propsByClass[cls] = append(propsByClass[cls], s[loc[2]:loc[3]])
	}
	var out []javaFabricManager
	for _, cls := range order {
		comp := cls
		if m := rnModules[cls]; m != "" {
			comp = m
		}
		out = append(out, javaFabricManager{
			component: comp,
			props:     propsByClass[cls],
			line:      lineByClass[cls],
		})
	}
	return out
}
