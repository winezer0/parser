package externalapi

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCatalogFingerprintIsStable(t *testing.T) {
	first := CatalogFingerprint()
	if first == "" || first == "unavailable" {
		t.Fatalf("fingerprint = %q", first)
	}
	if first != CatalogFingerprint() {
		t.Fatal("catalog fingerprint changed between calls")
	}
}

func TestLookupRequiresExactPackagePath(t *testing.T) {
	if _, ok := LookupFactoryReturn(basetypes.LanguageGo, "github.com/gin-gonic/gin-extra", "Default"); ok {
		t.Fatal("similar package path must not match external API catalog")
	}
	if _, ok := LookupFactoryReturn(basetypes.LanguageGo, "github.com/gin-gonic/gin", "Default"); !ok {
		t.Fatal("exact package path should match external API catalog")
	}
}

func TestLookupTypeRequiresExactPackagePath(t *testing.T) {
	if _, ok := LookupType(basetypes.LanguageGo, "github.com/gin-gonic/gin", "Context"); !ok {
		t.Fatal("exact Gin Context type should match external API catalog")
	}
	if _, ok := LookupType(basetypes.LanguageGo, "github.com/gin-gonic/gin-extra", "Context"); ok {
		t.Fatal("similar package path must not match external type catalog")
	}
}

func TestLookupGlobalRequiresExactPackagePath(t *testing.T) {
	global, ok := LookupGlobal(basetypes.LanguageGo, "github.com/gin-gonic/gin", "DebugMode")
	if !ok || global.Kind != basetypes.KindConstant {
		t.Fatalf("Gin DebugMode global = %#v, %v", global, ok)
	}
	if _, ok := LookupGlobal(basetypes.LanguageGo, "github.com/gin-gonic/gin-extra", "DebugMode"); ok {
		t.Fatal("similar package path must not match external global catalog")
	}
}

func TestLookupMethodAndArity(t *testing.T) {
	method, ok := LookupReceiverMethod(basetypes.LanguageGo, "gorm.io/gorm", "DB", "Exec")
	if !ok || method.ArgCount == nil || !method.ArgCount.Contains(1) || !method.ArgCount.Contains(3) {
		t.Fatalf("unexpected gorm Exec metadata: %#v, %v", method, ok)
	}
	if ArityCompatible(method.ArgCount, basetypes.ArityPtr(basetypes.ExactArity(0))) {
		t.Fatal("zero-argument call must not match gorm Exec")
	}
}

func TestPythonRequestFactoriesAcceptKeywordOptions(t *testing.T) {
	for _, packagePath := range []string{"requests", "httpx"} {
		factory, ok := LookupFactoryReturn(basetypes.LanguagePython, packagePath, "get")
		if !ok || factory.ArgCount == nil || !factory.ArgCount.Contains(1) || !factory.ArgCount.Contains(2) {
			t.Fatalf("%s.get keyword-capable arity = %#v, %v", packagePath, factory.ArgCount, ok)
		}
	}
}

func TestRustBlockingFactoryRetainsQualifiedResponseType(t *testing.T) {
	factory, ok := LookupFactoryReturn(basetypes.LanguageRust, "reqwest::blocking", "get")
	if !ok || len(factory.ReturnTypes) != 1 || factory.ReturnTypes[0] != "Result<reqwest::blocking::Response, Error>" {
		t.Fatalf("reqwest::blocking::get return types = %#v, %v", factory.ReturnTypes, ok)
	}
}

func TestHTTPXClientGetModelsReceiverStateWithoutLosingExternalContent(t *testing.T) {
	for _, test := range []struct {
		name, receiver, modelID string
		awaited                 bool
	}{
		{name: "Client", receiver: "Client", modelID: "python.httpx.client.response"},
		{name: "AsyncClient", receiver: "AsyncClient", modelID: "python.httpx.async-client.response", awaited: true},
	} {
		method, ok := LookupReceiverMethod(basetypes.LanguagePython, "httpx", test.receiver, "get")
		if !ok || method.ArgCount == nil || !method.ArgCount.Contains(1) || method.ContentModel == nil || method.ContentModel.ID != test.modelID {
			t.Fatalf("httpx.%s.get = %#v, %v", test.receiver, method, ok)
		}
		if test.awaited && (method.AwaitedReturnType != "httpx.Response" || method.ContentModel.ResultProjection != "awaited") {
			t.Fatalf("httpx.AsyncClient.get awaited contract = %#v", method)
		}
		var externalContent, receiverState bool
		for _, effect := range method.ContentModel.Effects {
			externalContent = externalContent || effect.From.Kind == basetypes.ContentPortExternal && effect.To.Kind == basetypes.ContentPortReturn && effect.To.Field == "content"
			receiverState = receiverState || effect.From.Kind == basetypes.ContentPortReceiver && effect.To.Kind == basetypes.ContentPortReturn && effect.To.Field == ""
		}
		if !externalContent || !receiverState {
			t.Fatalf("httpx.%s.get content effects = %#v", test.receiver, method.ContentModel.Effects)
		}
	}
}

func TestHTTPXClientConstructorsDeclareReceiverTypes(t *testing.T) {
	for _, name := range []string{"Client", "AsyncClient"} {
		factory, ok := LookupFactoryReturn(basetypes.LanguagePython, "httpx", name)
		if !ok || len(factory.ReturnTypes) != 1 || factory.ReturnTypes[0] != "httpx."+name {
			t.Fatalf("httpx.%s constructor = %#v, %v", name, factory, ok)
		}
	}
}

func TestHTTPXContextManagerMethodsDeclareEnteredClientTypes(t *testing.T) {
	method, ok := LookupReceiverMethod(basetypes.LanguagePython, "httpx", "Client", "__enter__")
	if !ok || len(method.ReturnTypes) != 1 || method.ReturnTypes[0] != "httpx.Client" {
		t.Fatalf("httpx.Client.__enter__ = %#v, %v", method, ok)
	}
	method, ok = LookupReceiverMethod(basetypes.LanguagePython, "httpx", "AsyncClient", "__aenter__")
	if !ok || len(method.ReturnTypes) != 1 || method.ReturnTypes[0] != "Coroutine[Any, Any, httpx.AsyncClient]" || method.AwaitedReturnType != "httpx.AsyncClient" || method.ContentModel == nil || method.ContentModel.ResultProjection != basetypes.ContentProjectionAwaited {
		t.Fatalf("httpx.AsyncClient.__aenter__ = %#v, %v", method, ok)
	}
}

// TestGinFormFileDeclaresTypedReturn preserves the multipart result needed for field resolution.
func TestGinFormFileDeclaresTypedReturn(t *testing.T) {
	method, ok := LookupReceiverMethod(basetypes.LanguageGo, "github.com/gin-gonic/gin", "Context", "FormFile")
	if !ok || len(method.ReturnTypes) != 2 || method.ReturnTypes[0] != "*mime/multipart.FileHeader" || method.ReturnTypes[1] != "error" {
		t.Fatalf("Gin Context.FormFile metadata = %#v, %v", method, ok)
	}
}

// TestFindReceiverMethodCandidatesByName verifies third-party method candidate discovery.
func TestFindReceiverMethodCandidatesByName(t *testing.T) {
	methods := FindReceiverMethodCandidatesByName(basetypes.LanguageGo, "Set")
	if len(methods) == 0 {
		t.Fatal("expected external Set methods")
	}
	for _, candidate := range methods {
		method := candidate.Method
		if method.PackagePath == "github.com/go-redis/redis/v8" && method.ReceiverType == "Client" {
			return
		}
	}
	t.Fatalf("missing redis Client.Set: %#v", methods)
}
