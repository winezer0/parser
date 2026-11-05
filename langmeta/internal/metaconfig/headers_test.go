package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestHeaderBindings rejects paths and identities that cannot prove an exact public include.
func TestHeaderBindings(t *testing.T) {
	for _, name := range []string{"valid", "duplicate", "missing path", "absolute", "parent", "backslash", "missing package", "missing namespace", "other language"} {
		t.Run(name, func(t *testing.T) {
			language := basetypes.LanguageCpp
			header := HeaderSpec{Path: "cpr/cpr.h", Package: "cpr", Namespace: "cpr"}
			catalog := SymbolCatalog{}
			switch name {
			case "duplicate":
				catalog.Headers = append(catalog.Headers, header)
			case "missing path":
				header.Path = ""
			case "absolute":
				header.Path = "/cpr.h"
			case "parent":
				header.Path = "../cpr.h"
			case "backslash":
				header.Path = `cpr\cpr.h`
			case "missing package":
				header.Package = ""
			case "missing namespace":
				header.Namespace = ""
			case "other language":
				language = basetypes.LanguageGo
			}
			catalog.Headers = append(catalog.Headers, header)
			got, err := catalog.HeaderBindings(language)
			if name == "valid" {
				require.NoError(t, err)
				require.Equal(t, []HeaderSpec{header}, got)
			} else {
				require.Error(t, err)
				require.Nil(t, got)
			}
		})
	}
}
