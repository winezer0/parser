package langspec

import (
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/winezer0/parser/config"
	"github.com/winezer0/parser/forest"
	"github.com/winezer0/parser/tsmgr"
	"go.uber.org/zap"
)

func defaultGrammarSymbol(language string) string {
	var b strings.Builder
	b.WriteString("tree_sitter_")
	for _, r := range strings.ToLower(language) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func normalizeGrammarExtensions(exts []string) []string {
	out := make([]string, 0, len(exts))
	for _, e := range exts {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		out = append(out, e)
	}
	return out
}

func firstClaimedExtension(reg *tsmgr.Registry, exts []string) string {
	for _, e := range exts {
		if _, exists := reg.GetByExtension(e); exists {
			return e
		}
	}
	return ""
}

func RegisterCustomGrammars(reg *tsmgr.Registry, specs []config.GrammarSpec, log *zap.Logger) {
	if reg == nil {
		return
	}
	if log == nil {
		log = zap.NewNop()
	}
	for _, spec := range specs {
		lang := strings.TrimSpace(spec.Language)
		exts := normalizeGrammarExtensions(spec.Extensions)
		if lang == "" || strings.TrimSpace(spec.Library) == "" || len(exts) == 0 {
			log.Warn("custom grammar: skipped — language, library and extensions are all required",
				zap.String("language", spec.Language), zap.String("library", spec.Library))
			continue
		}
		if _, exists := reg.GetByLanguage(lang); exists {
			log.Warn("custom grammar: skipped — language already registered by a built-in extractor",
				zap.String("language", lang))
			continue
		}
		if conflict := firstClaimedExtension(reg, exts); conflict != "" {
			log.Warn("custom grammar: skipped — extension already claimed by a built-in extractor",
				zap.String("language", lang), zap.String("extension", conflict))
			continue
		}
		libPath := strings.TrimSpace(spec.Library)
		if !filepath.IsAbs(libPath) {
			if abs, err := filepath.Abs(libPath); err == nil {
				libPath = abs
			}
		}
		symbol := strings.TrimSpace(spec.Symbol)
		if symbol == "" {
			symbol = defaultGrammarSymbol(lang)
		}
		langPtr, err := loadGrammarLanguage(libPath, symbol)
		if err != nil {
			log.Warn("custom grammar: failed to load — skipped",
				zap.String("language", lang), zap.String("library", libPath),
				zap.String("symbol", symbol), zap.Error(err))
			continue
		}
		getLang := func() unsafe.Pointer { return langPtr }
		reg.Register(forest.New(lang, exts, getLang, nil))
		log.Info("custom grammar registered",
			zap.String("language", lang), zap.Strings("extensions", exts))
	}
}
