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

func TestLookupMethodAndArity(t *testing.T) {
	method, ok := LookupReceiverMethod(basetypes.LanguageGo, "gorm.io/gorm", "DB", "Exec")
	if !ok || method.ArgCount == nil || !method.ArgCount.Contains(1) || !method.ArgCount.Contains(3) {
		t.Fatalf("unexpected gorm Exec metadata: %#v, %v", method, ok)
	}
	if ArityCompatible(method.ArgCount, basetypes.ArityPtr(basetypes.ExactArity(0))) {
		t.Fatal("zero-argument call must not match gorm Exec")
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
