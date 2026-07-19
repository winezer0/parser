//go:build !slim

package tsmgr

import "github.com/winezer0/parser/forest"

// registerForestLanguages adds every forest-backed signature-only
// extractor to the registry, skipping any language whose name OR
// any declared extension is already claimed by a hand-written
// extractor. Bespoke depth always wins.
func registerForestLanguages(reg *Registry) {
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
