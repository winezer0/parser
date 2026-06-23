package langspec

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/config"
	"github.com/winezer0/parser/tsmgr"
	"go.uber.org/zap"
)

type compiledChunkPattern struct {
	kind      basetypes.NodeKind
	re        *regexp.Regexp
	nameGroup int
}

type RegexChunkerExtractor struct {
	language string
	exts     []string
	patterns []compiledChunkPattern
}

func (e *RegexChunkerExtractor) Language() string { return e.language }

func (e *RegexChunkerExtractor) Extensions() []string { return e.exts }

func (e *RegexChunkerExtractor) Extract(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	result := &basetypes.ExtractionResult{}
	fileNode := &basetypes.Node{
		ID:        basetypes.NodeString(filePath),
		Kind:      basetypes.KindFile,
		Name:      filePath,
		FilePath:  filePath,
		StartLine: 1,
		EndLine:   bytes.Count(src, []byte("\n")) + 1,
		Language:  e.language,
	}
	result.Nodes = append(result.Nodes, fileNode)
	seen := map[string]bool{filePath: true}
	for _, p := range e.patterns {
		matches := p.re.FindAllSubmatchIndex(src, -1)
		for _, m := range matches {
			gi := 2 * p.nameGroup
			if gi+1 >= len(m) || m[gi] < 0 {
				continue
			}
			name := string(src[m[gi]:m[gi+1]])
			if name == "" {
				continue
			}
			startLine := bytes.Count(src[:m[gi]], []byte("\n")) + 1
			dedupKey := filePath + "::" + name
			if seen[string(dedupKey)] {
				continue
			}
			seen[string(dedupKey)] = true
			id := basetypes.BuildNodeID(filePath, startLine, 0, p.kind, name)
			node := &basetypes.Node{
				ID:        basetypes.NodeString(id),
				Kind:      p.kind,
				Name:      name,
				FilePath:  filePath,
				StartLine: startLine,
				Language:  e.language,
			}
			result.Nodes = append(result.Nodes, node)
			result.Edges = append(result.Edges, basetypes.MakeEdge(
				basetypes.NodeString(filePath),
				basetypes.ToNode{ID: basetypes.NodeString(id), IsResolved: true},
				basetypes.EdgeDefines,
				filePath,
				startLine,
			))
		}
	}
	return result, nil
}

func compileChunkPatterns(spec config.FallbackChunkerSpec, log *zap.Logger) ([]compiledChunkPattern, bool) {
	out := make([]compiledChunkPattern, 0, len(spec.Patterns))
	for _, p := range spec.Patterns {
		kind := basetypes.NodeKind(strings.TrimSpace(p.Kind))
		if !basetypes.ValidNodeKind(kind) {
			log.Warn("fallback chunker: dropping pattern with invalid kind",
				zap.String("language", spec.Language), zap.String("kind", p.Kind))
			continue
		}
		re, err := regexp.Compile(p.Regex)
		if err != nil {
			log.Warn("fallback chunker: skipped — pattern failed to compile",
				zap.String("language", spec.Language), zap.String("regex", p.Regex), zap.Error(err))
			return nil, false
		}
		group := p.NameGroup
		if group <= 0 {
			group = 1
		}
		out = append(out, compiledChunkPattern{kind: kind, re: re, nameGroup: group})
	}
	return out, true
}

func RegisterFallbackChunkers(reg *tsmgr.Registry, specs []config.FallbackChunkerSpec, log *zap.Logger) {
	if reg == nil {
		return
	}
	if log == nil {
		log = zap.NewNop()
	}
	for _, spec := range specs {
		lang := strings.TrimSpace(spec.Language)
		exts := normalizeGrammarExtensions(spec.Extensions)
		if lang == "" || len(exts) == 0 || len(spec.Patterns) == 0 {
			log.Warn("fallback chunker: skipped — language, extensions and patterns are all required",
				zap.String("language", spec.Language))
			continue
		}
		if _, exists := reg.GetByLanguage(lang); exists {
			log.Warn("fallback chunker: skipped — language already registered by a built-in extractor",
				zap.String("language", lang))
			continue
		}
		if conflict := firstClaimedExtension(reg, exts); conflict != "" {
			log.Warn("fallback chunker: skipped — extension already claimed by a built-in extractor",
				zap.String("language", lang), zap.String("extension", conflict))
			continue
		}
		patterns, ok := compileChunkPatterns(spec, log)
		if !ok || len(patterns) == 0 {
			log.Warn("fallback chunker: skipped — no usable pattern",
				zap.String("language", lang))
			continue
		}
		reg.Register(&RegexChunkerExtractor{language: lang, exts: exts, patterns: patterns})
		log.Info("fallback chunker registered",
			zap.String("language", lang), zap.Strings("extensions", exts),
			zap.Int("patterns", len(patterns)))
	}
}
