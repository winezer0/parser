package tsmgr

import (
	"github.com/winezer0/parser/forest"
)

// forestLang is one row in the registration table. Keeping it as a
// local type avoids cluttering the parser package with a forest-only
// concept.
// This type is shared between forest_registrations.go (slim mode) and
// forest_registrations_full.go (full mode).
type forestLang struct {
	name    string
	exts    []string
	getLang forest.GetLanguageFn
	getQry  forest.GetQueryFn
}
