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
