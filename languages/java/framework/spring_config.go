package framework

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

var (
	javaValueKeyRe  = regexp.MustCompile(`@Value\s*\(\s*["']\$\{\s*([^:}\s]+)\s*(?::[^}]*)?\}`)
	javaConfPropsRe = regexp.MustCompile(`@ConfigurationProperties\s*\(\s*(?:prefix\s*=\s*)?["']([^"']+)["']`)
)

// EmitSpringConfigReads emits Spring configuration facts for their owning types.
func EmitSpringConfigReads(src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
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

	enclosingType := func(line int) string {
		best, bestStart := "", -1
		for _, t := range types {
			if line >= t.start && line <= t.end && t.start > bestStart {
				best, bestStart = t.id, t.start
			}
		}
		return best
	}
	nextType := func(line int) string {
		best, bestStart := "", int(^uint(0)>>1)
		for _, t := range types {
			if t.start >= line && t.start < bestStart {
				best, bestStart = t.id, t.start
			}
		}
		return best
	}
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
		emitSpringConfigKey(typeID, key, em)
	}

	if hasValue {
		for _, m := range javaValueKeyRe.FindAllSubmatchIndex(src, -1) {
			line := srcutils.LineAt(src, m[0])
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
			line := srcutils.LineAt(src, m[0])
			prefix := string(src[m[2]:m[3]])
			id := nextType(line)
			if id == "" {
				id = enclosingType(line)
			}
			stamp(id, prefix+".*")
		}
	}
}

// emitSpringConfigKey emits a configuration key owned by a source type.
func emitSpringConfigKey(typeID, key string, em *tsemitter.NodeEmitter) {
	result := em.Result
	contractID := graphrelations.BuildContractID("env", "read", key)
	for _, n := range result.Nodes {
		if n.ID == typeID {
			node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
				Kind: basetypes.KindConfigKey, Name: key, FilePath: n.FilePath,
				StartLine: n.StartLine, EndLine: n.EndLine, Language: basetypes.LanguageJava,
				Meta: map[string]any{
					basetypes.MetaSource: "spring", basetypes.MetaKey: key, basetypes.MetaContractID: contractID,
				},
			})
			result.AddNode(node)
			result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: typeID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeReadsConfig,
				SourceFile: n.FilePath, Line: n.StartLine, Origin: basetypes.OriginASTInferred,
			}))
			break
		}
	}
}
