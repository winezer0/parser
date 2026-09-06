package basetypes

import "testing"

func TestImportCodeUnitHintNormalizesLanguagePaths(t *testing.T) {
	tests := []struct {
		name, language, importPath, importedName, bindingKind, kind, logicalPath string
	}{
		{name: "go package", language: LanguageGo, importPath: "example.com/acme/log", bindingKind: ImportBindingKindPackage, kind: CodeUnitKindPackage, logicalPath: "example.com/acme/log"},
		{name: "java namespace", language: LanguageJava, importPath: "alpha.beta.Service", importedName: "Service", bindingKind: ImportBindingKindNamed, kind: CodeUnitKindNamespace, logicalPath: "alpha/beta"},
		{name: "python absolute", language: LanguagePython, importPath: "alpha.beta", importedName: "run", bindingKind: ImportBindingKindNamed, kind: CodeUnitKindModule, logicalPath: "alpha/beta"},
		{name: "python parent", language: LanguagePython, importPath: "..alpha.beta", importedName: "run", bindingKind: ImportBindingKindNamed, kind: CodeUnitKindModule, logicalPath: "../alpha/beta"},
		{name: "rust module", language: LanguageRust, importPath: "crate::service", bindingKind: ImportBindingKindNamespace, kind: CodeUnitKindModule, logicalPath: "crate/service"},
		{name: "c header", language: LanguageCpp, importPath: "include/api.hpp", bindingKind: ImportBindingKindInclude, kind: CodeUnitKindHeader, logicalPath: "include/api.hpp"},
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
	if CodeUnitLanguageFamily(LanguageJava) != CodeUnitLanguageFamily(LanguageKotlin) ||
		CodeUnitLanguageFamily(LanguageJavaScript) != CodeUnitLanguageFamily(LanguageTypeScript) ||
		CodeUnitLanguageFamily(LanguageC) != CodeUnitLanguageFamily(LanguageCpp) {
		t.Fatal("interoperable languages must share code-unit families")
	}
}
