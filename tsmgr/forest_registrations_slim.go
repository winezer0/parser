//go:build !full

package tsmgr

import (
	"github.com/alexaandru/go-sitter-forest/graphql"
	"github.com/alexaandru/go-sitter-forest/prisma"
	"github.com/alexaandru/go-sitter-forest/svelte"
	"github.com/alexaandru/go-sitter-forest/vue"
	"github.com/winezer0/parser/forest"
)

// forestLanguages enumerates every forest-backed signature-only
// extractor. Languages already covered by hand-written extractors
// are silently skipped at registration time by registerSlimForestLanguages
// (name OR extension collision → skip), so this table is allowed to
// list overlapping rows; bespoke depth wins.
var forestLanguages = []forestLang{
	// Slim forest languages - most commonly used
	{"vue", []string{".vue"}, vue.GetLanguage, vue.GetQuery},
	{"svelte", []string{".svelte"}, svelte.GetLanguage, svelte.GetQuery},
	{"graphql", []string{".graphql", ".gql"}, graphql.GetLanguage, graphql.GetQuery},
	{"prisma", []string{".prisma"}, prisma.GetLanguage, prisma.GetQuery},
}

// registerSlimForestLanguages adds every forest-backed signature-only
// extractor to the registry, skipping any language whose name OR
// any declared extension is already claimed by a hand-written
// extractor. Bespoke depth always wins.
func registerSlimForestLanguages(reg *Registry) {
	for _, fl := range forestLanguages {
		if _, exists := reg.GetByLanguage(fl.name); exists {
			continue
		}
		conflict := false
		for _, ext := range fl.exts {
			if _, exists := reg.GetByExtension(ext); exists {
				conflict = true
				break
			}
		}
		if conflict {
			continue
		}
		reg.Register(forest.New(fl.name, fl.exts, fl.getLang, fl.getQry))
	}
}
