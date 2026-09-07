package basetypes

import "testing"

func TestBuildCanonicalQualName(t *testing.T) {
	tests := []struct {
		name, language, packageName, typeName, symbolName string
		kind                                              NodeKind
		want                                              string
	}{
		{name: "go function", language: LanguageGo, packageName: "os/exec", symbolName: "Command", kind: KindFunction, want: "os/exec.Command"},
		{name: "java method", language: LanguageJava, packageName: "java.lang", typeName: "Runtime", symbolName: "exec", kind: KindMethod, want: "java.lang.Runtime.exec"},
		{name: "rust method", language: LanguageRust, packageName: "std::process", typeName: "Command", symbolName: "new", kind: KindMethod, want: "std::process.Command.new"},
		{name: "cpp function", language: LanguageCpp, packageName: "std::filesystem", symbolName: "exists", kind: KindFunction, want: "std::filesystem.exists"},
		{name: "javascript function", language: LanguageJavaScript, packageName: "child_process", symbolName: "execSync", kind: KindFunction, want: "child_process.execSync"},
		{name: "module uses import path", language: LanguageGo, packageName: "net/http", symbolName: "http", kind: KindModule, want: "net/http"},
		{name: "unqualified symbol", language: LanguageC, symbolName: "malloc", kind: KindFunction, want: "malloc"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := BuildCanonicalQualName(test.language, test.packageName, test.typeName, test.symbolName, test.kind)
			if got != test.want {
				t.Fatalf("BuildCanonicalQualName() = %q, want %q", got, test.want)
			}
		})
	}
}
