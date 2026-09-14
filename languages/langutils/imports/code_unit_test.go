package imports

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestImportCodeUnitHintNormalizesLanguagePaths(t *testing.T) {
	tests := []struct {
		name, language, importPath, importedName, bindingKind, kind, logicalPath string
	}{
		{name: "go package", language: basetypes.LanguageGo, importPath: "example.com/acme/log", bindingKind: basetypes.ImportBindingKindPackage, kind: basetypes.CodeUnitKindPackage, logicalPath: "example.com/acme/log"},
		{name: "java namespace", language: basetypes.LanguageJava, importPath: "alpha.beta.Service", importedName: "Service", bindingKind: basetypes.ImportBindingKindNamed, kind: basetypes.CodeUnitKindNamespace, logicalPath: "alpha/beta"},
		{name: "python absolute", language: basetypes.LanguagePython, importPath: "alpha.beta", importedName: "run", bindingKind: basetypes.ImportBindingKindNamed, kind: basetypes.CodeUnitKindModule, logicalPath: "alpha/beta"},
		{name: "python parent", language: basetypes.LanguagePython, importPath: "..alpha.beta", importedName: "run", bindingKind: basetypes.ImportBindingKindNamed, kind: basetypes.CodeUnitKindModule, logicalPath: "../alpha/beta"},
		{name: "rust module", language: basetypes.LanguageRust, importPath: "crate::service", bindingKind: basetypes.ImportBindingKindNamespace, kind: basetypes.CodeUnitKindModule, logicalPath: "crate/service"},
		{name: "c header", language: basetypes.LanguageCpp, importPath: "include/api.hpp", bindingKind: basetypes.ImportBindingKindInclude, kind: basetypes.CodeUnitKindHeader, logicalPath: "include/api.hpp"},
		{name: "php include file", language: basetypes.LanguagePHP, importPath: "cmd_exec/InterfaceImpl.php", bindingKind: basetypes.ImportBindingKindInclude, kind: basetypes.CodeUnitKindNamespace, logicalPath: "cmd_exec/InterfaceImpl.php"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hint := ImportCodeUnitHint(test.language, test.importPath, test.importedName, test.bindingKind)
			if hint.UnitKind != test.kind || hint.LogicalPath != test.logicalPath {
				t.Fatalf("hint = %+v, want kind=%q path=%q", hint, test.kind, test.logicalPath)
			}
		})
	}
}

func TestCodeUnitLanguageFamily(t *testing.T) {
	if CodeUnitLanguageFamily(basetypes.LanguageJava) != CodeUnitLanguageFamily(basetypes.LanguageKotlin) ||
		CodeUnitLanguageFamily(basetypes.LanguageJavaScript) != CodeUnitLanguageFamily(basetypes.LanguageTypeScript) ||
		CodeUnitLanguageFamily(basetypes.LanguageC) != CodeUnitLanguageFamily(basetypes.LanguageCpp) {
		t.Fatal("interoperable languages must share code-unit families")
	}
}
