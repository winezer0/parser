package thirdparty

import (
	"embed"

	"github.com/winezer0/parser/langmeta/internal/catalog"
)

//go:embed data_*.yaml
var dataFiles embed.FS

func init() {
	loaded, err := catalog.LoadPackageRules(dataFiles, "data_*.yaml")
	if err != nil {
		panic(err)
	}
	packageRules = loaded
}
