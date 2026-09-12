package system

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestResolveUsesVisibilityEvidence(t *testing.T) {
	tests := []struct {
		name    string
		request ResolveRequest
		wantPkg string
		want    ResolveStatus
	}{
		{name: "builtin", request: ResolveRequest{Language: basetypes.LanguageGo, Name: "len", Kind: basetypes.KindFunction}, want: ResolveResolved},
		{name: "shadowed builtin", request: ResolveRequest{Language: basetypes.LanguageGo, Name: "len", Kind: basetypes.KindFunction, Shadowed: true}, want: ResolveShadowed},
		{name: "missing runtime", request: ResolveRequest{Language: basetypes.LanguageJavaScript, Name: "fetch", Kind: basetypes.KindFunction}, want: ResolveRuntimeMismatch},
		{name: "browser runtime", request: ResolveRequest{Language: basetypes.LanguageJavaScript, Name: "fetch", Kind: basetypes.KindFunction, Runtime: basetypes.RuntimeBrowser}, wantPkg: "web", want: ResolveResolved},
		{name: "combined runtime", request: ResolveRequest{Language: basetypes.LanguageTypeScript, Name: "fetch", Kind: basetypes.KindFunction, Runtime: basetypes.RuntimeBrowserNode}, wantPkg: "web", want: ResolveResolved},
		{name: "missing import", request: ResolveRequest{Language: basetypes.LanguageJava, Name: "List", Kind: basetypes.KindType}, want: ResolveNotFound},
		{name: "exact import", request: ResolveRequest{Language: basetypes.LanguageJava, Name: "List", Kind: basetypes.KindType, Imports: []basetypes.ImportBindingFact{{ImportPath: "java.util", ImportedName: "List"}}}, wantPkg: "java.util", want: ResolveResolved},
		{name: "import alias", request: ResolveRequest{Language: basetypes.LanguagePython, Name: "L", Kind: basetypes.KindType, Imports: []basetypes.ImportBindingFact{{ImportPath: "typing", ImportedName: "List", LocalName: "L"}}}, wantPkg: "typing", want: ResolveResolved},
		{name: "qualified imported symbol", request: ResolveRequest{Language: basetypes.LanguageJava, Name: "List", Kind: basetypes.KindType, Qualifier: "java.util"}, wantPkg: "java.util", want: ResolveResolved},
		{name: "c include", request: ResolveRequest{Language: basetypes.LanguageC, Name: "printf", Kind: basetypes.KindFunction, Imports: []basetypes.ImportBindingFact{{ImportPath: "<stdio.h>"}}}, wantPkg: "stdio.h", want: ResolveResolved},
		{name: "c missing include", request: ResolveRequest{Language: basetypes.LanguageC, Name: "printf", Kind: basetypes.KindFunction}, want: ResolveNotFound},
		{name: "csharp using", request: ResolveRequest{Language: basetypes.LanguageCSharp, Name: "String", Kind: basetypes.KindType, Imports: []basetypes.ImportBindingFact{{ImportPath: "System"}}}, wantPkg: "System", want: ResolveResolved},
		{name: "rust prelude", request: ResolveRequest{Language: basetypes.LanguageRust, Name: "println", Kind: basetypes.KindFunction}, wantPkg: "std", want: ResolveResolved},
		{name: "package global", request: ResolveRequest{Language: basetypes.LanguageRust, Package: "std", Name: "println", Kind: basetypes.KindFunction}, wantPkg: "std", want: ResolveResolved},
		{name: "qualified runtime rejected", request: ResolveRequest{Language: basetypes.LanguageJavaScript, Qualifier: "client", Name: "fetch", Kind: basetypes.KindFunction, Runtime: basetypes.RuntimeBrowser}, want: ResolveNotFound},
		{name: "shadowed imported symbol", request: ResolveRequest{Language: basetypes.LanguageCSharp, Name: "String", Kind: basetypes.KindType, Imports: []basetypes.ImportBindingFact{{ImportPath: "System"}}, Shadowed: true}, want: ResolveShadowed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := Resolve(test.request)
			if decision.Status != test.want || decision.Result.PackagePath != test.wantPkg {
				t.Fatalf("Resolve() = %#v; want package %q, status %q", decision, test.wantPkg, test.want)
			}
		})
	}
}

func TestResolveHandlesReceiverMethod(t *testing.T) {
	decision := Resolve(ResolveRequest{
		Language: basetypes.LanguageGo, Package: "net/url", Receiver: "Values",
		Name: "Get", Kind: basetypes.KindMethod,
	})
	if !decision.Resolved() || decision.Result.Layer != basetypes.SystemLayerStdlib || decision.Result.ReceiverType != "Values" || decision.Result.Kind != basetypes.KindMethod {
		t.Fatalf("Resolve() = %#v", decision)
	}
	if decision.Result.CanonicalName != "net/url.Values.Get" {
		t.Fatalf("CanonicalName = %q", decision.Result.CanonicalName)
	}
}

func TestResolveHandlesExactPackageFunction(t *testing.T) {
	decision := Resolve(ResolveRequest{
		Language: basetypes.LanguageTypeScript, Package: "node:child_process",
		Name: "exec", Kind: basetypes.KindFunction,
	})
	if !decision.Resolved() || decision.Result.PackagePath != "child_process" || decision.Result.CanonicalName != "child_process.exec" {
		t.Fatalf("Resolve() = %#v", decision)
	}
}

func TestCanonicalNameUsesLanguageSeparator(t *testing.T) {
	tests := []struct{ language, packagePath, name, want string }{
		{language: basetypes.LanguageJava, packagePath: "java.lang", name: "String", want: "java.lang.String"},
		{language: basetypes.LanguageRust, packagePath: "std", name: "println", want: "std::println"},
		{language: basetypes.LanguageTypeScript, packagePath: "node:child_process", name: "exec", want: "child_process.exec"},
	}
	for _, test := range tests {
		if got := CanonicalName(test.language, test.packagePath, test.name); got != test.want {
			t.Fatalf("CanonicalName(%q, %q, %q) = %q, want %q", test.language, test.packagePath, test.name, got, test.want)
		}
	}
}

func TestResolveReportsMinimalEvidence(t *testing.T) {
	tests := []struct {
		request ResolveRequest
		want    EvidenceSource
	}{
		{request: ResolveRequest{Language: basetypes.LanguageGo, Name: "len", Kind: basetypes.KindFunction}, want: EvidenceBuiltin},
		{request: ResolveRequest{Language: basetypes.LanguageRust, Name: "println", Kind: basetypes.KindFunction}, want: EvidencePrelude},
		{request: ResolveRequest{Language: basetypes.LanguageJava, Name: "List", Kind: basetypes.KindType, Imports: []basetypes.ImportBindingFact{{ImportPath: "java.util", ImportedName: "List"}}}, want: EvidenceImport},
		{request: ResolveRequest{Language: basetypes.LanguageJava, Qualifier: "java.util", Name: "List", Kind: basetypes.KindType}, want: EvidenceQualified},
		{request: ResolveRequest{Language: basetypes.LanguageJavaScript, Name: "fetch", Kind: basetypes.KindFunction, Runtime: basetypes.RuntimeBrowser}, want: EvidenceRuntime},
		{request: ResolveRequest{Language: basetypes.LanguageRust, Package: "std", Name: "println", Kind: basetypes.KindFunction}, want: EvidencePackageInference},
		{request: ResolveRequest{Language: basetypes.LanguageGo, Package: "net/url", Receiver: "Values", Name: "Get", Kind: basetypes.KindMethod}, want: EvidenceTypeInference},
	}
	for _, test := range tests {
		decision := Resolve(test.request)
		if !decision.Resolved() || decision.Result.Evidence != test.want {
			t.Fatalf("Resolve() = %#v, want evidence %q", decision, test.want)
		}
	}
}

func TestResolveQualifiedImportRequiresMatchingLocalBinding(t *testing.T) {
	request := ResolveRequest{
		Language: basetypes.LanguageJavaScript, Qualifier: "client", Name: "readFile", Kind: basetypes.KindFunction,
		Imports: []basetypes.ImportBindingFact{{ImportPath: "fs", LocalName: "fs"}},
	}
	if decision := Resolve(request); decision.Status != ResolveNotFound {
		t.Fatalf("Resolve() = %#v, want not_found", decision)
	}
}

func TestValidateIdentityRequiresExactSymbol(t *testing.T) {
	tests := []struct {
		name     string
		identity SymbolIdentity
		want     ResolveStatus
	}{
		{name: "builtin", identity: SymbolIdentity{Language: basetypes.LanguagePython, Layer: basetypes.SystemLayerBuiltin, Name: "print", Kind: basetypes.KindFunction}, want: ResolveResolved},
		{name: "stdlib global", identity: SymbolIdentity{Language: basetypes.LanguageC, Layer: basetypes.SystemLayerStdlib, Package: "stdio.h", Name: "printf", Kind: basetypes.KindFunction}, want: ResolveResolved},
		{name: "wrong stdlib package", identity: SymbolIdentity{Language: basetypes.LanguageC, Layer: basetypes.SystemLayerStdlib, Package: "stdlib.h", Name: "printf", Kind: basetypes.KindFunction}, want: ResolveNotFound},
		{name: "receiver method", identity: SymbolIdentity{Language: basetypes.LanguageGo, Layer: basetypes.SystemLayerStdlib, Package: "net/url", Receiver: "Values", Name: "Get", Kind: basetypes.KindMethod}, want: ResolveResolved},
		{name: "normalized node package", identity: SymbolIdentity{Language: basetypes.LanguageTypeScript, Layer: basetypes.SystemLayerStdlib, Package: "node:child_process", Name: "exec", Kind: basetypes.KindFunction}, want: ResolveResolved},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ValidateIdentity(test.identity).Status; got != test.want {
				t.Fatalf("ValidateIdentity() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestValidateIdentityReportsIdentityEvidence(t *testing.T) {
	decision := ValidateIdentity(SymbolIdentity{
		Language: basetypes.LanguageRust, Layer: basetypes.SystemLayerStdlib,
		Package: "std", Name: "println", Kind: basetypes.KindFunction,
	})
	if !decision.Resolved() || decision.Result.Evidence != EvidenceIdentity {
		t.Fatalf("ValidateIdentity() = %#v", decision)
	}
}
