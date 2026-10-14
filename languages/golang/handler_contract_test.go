package golang

import "testing"

// TestGoHandlerCloseAndVisibilityContracts verifies lifecycle and Go naming defaults.
func TestGoHandlerCloseAndVisibilityContracts(t *testing.T) {
	handler := NewGoHandler()
	if err := handler.Close(); err != nil {
		t.Fatal(err)
	}
	if err := (*GoHandler)(nil).Close(); err != nil {
		t.Fatal(err)
	}
	if got := VisibilityByUnderscore("_internal"); got != VisibilityPrivate {
		t.Fatalf("underscore visibility=%q", got)
	}
	if got := VisibilityByUnderscore("Exported"); got != VisibilityPublic {
		t.Fatalf("regular visibility=%q", got)
	}
}
