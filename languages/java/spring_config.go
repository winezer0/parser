package java

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
)

var (
	// javaValueKeyRe 匹配 @Value("${key:default}") 注解中的属性键
	javaValueKeyRe = regexp.MustCompile(`@Value\s*\(\s*["']\$\{\s*([^:}\s]+)\s*(?::[^}]*)?\}`)
	// javaConfPropsRe 匹配 @ConfigurationProperties(prefix = "p") 中的前缀
	javaConfPropsRe = regexp.MustCompile(`@ConfigurationProperties\s*\(\s*(?:prefix\s*=\s*)?["']([^"']+)["']`)
)

// lineAt 计算字节偏移对应的行号
func lineAt(src []byte, offset int) int {
	line := 1
	for i := 0; i < offset && i < len(src); i++ {
		if src[i] == '\n' {
			line++
		}
	}
	return line
}

// mineSpringConfigReads 标注 Spring 配置读取
func (h *JavaHandler) mineSpringConfigReads(src []byte, result *basetypes.ExtractionResult) {
	hasValue := javaValueKeyRe.Match(src)
	hasProps := javaConfPropsRe.Match(src)
	if !hasValue && !hasProps {
		return
	}

	type typeRange struct {
		id    string
		start int
		end   int
	}
	var types []typeRange
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType || n.Kind == basetypes.KindInterface {
			types = append(types, typeRange{n.ID, n.StartLine, n.EndLine})
		}
	}
	if len(types) == 0 {
		return
	}
	nodeByID := map[string]*basetypes.Node{}
	for _, n := range result.Nodes {
		nodeByID[n.ID] = n
	}

	// enclosingType 返回包含给定行号的类型
	enclosingType := func(line int) string {
		best, bestStart := "", -1
		for _, t := range types {
			if line >= t.start && line <= t.end && t.start > bestStart {
				best, bestStart = t.id, t.start
			}
		}
		return best
	}
	// nextType 返回在给定行号之后最近的类型
	nextType := func(line int) string {
		best, bestStart := "", int(^uint(0)>>1)
		for _, t := range types {
			if t.start >= line && t.start < bestStart {
				best, bestStart = t.id, t.start
			}
		}
		return best
	}
	// stamp 将配置键标注到类型节点
	stamp := func(typeID, key string) {
		if typeID == "" || key == "" {
			return
		}
		n := nodeByID[typeID]
		if n == nil {
			return
		}
		if n.Meta == nil {
			n.Meta = map[string]any{}
		}
		existing, _ := n.Meta[basetypes.MetaSpringConfigKeys].([]string)
		for _, e := range existing {
			if e == key {
				return
			}
		}
		n.Meta[basetypes.MetaSpringConfigKeys] = append(existing, key)
	}

	if hasValue {
		for _, m := range javaValueKeyRe.FindAllSubmatchIndex(src, -1) {
			line := lineAt(src, m[0])
			key := string(src[m[2]:m[3]])
			id := enclosingType(line)
			if id == "" {
				id = nextType(line)
			}
			stamp(id, key)
		}
	}
	if hasProps {
		for _, m := range javaConfPropsRe.FindAllSubmatchIndex(src, -1) {
			line := lineAt(src, m[0])
			prefix := string(src[m[2]:m[3]])
			id := nextType(line)
			if id == "" {
				id = enclosingType(line)
			}
			stamp(id, prefix+".*")
		}
	}
}
