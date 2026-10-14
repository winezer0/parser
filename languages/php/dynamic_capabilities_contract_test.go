package php

import (
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPDeclaredCapabilities guards the handler's public evidence contract.
func TestPHPDeclaredCapabilities(t *testing.T) {
	want := basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityTypeRelations,
	}
	got := NewPhpHandler().Capabilities()
	if !slices.Equal(got, want) {
		t.Errorf("capabilities=%v, want %v", got, want)
	}
}

// TestPHPHandlerLifecycle checks the public language, extension, grammar, and query lifecycle contract.
func TestPHPHandlerLifecycle(t *testing.T) {
	h := NewPhpHandler()
	if h.Language() != basetypes.LanguagePHP || !slices.Equal(h.Extensions(), []string{".php"}) || h.Grammar() == nil {
		t.Errorf("PHP handler identity: language=%q extensions=%v grammar=%v", h.Language(), h.Extensions(), h.Grammar())
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	var nilHandler *PhpHandler
	if err := nilHandler.Close(); err != nil {
		t.Fatal(err)
	}
}
