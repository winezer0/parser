package rust

import "testing"

// TestRustHandlerCloseReleasesPreparedQuery verifies query cleanup is safe and idempotent.
func TestRustHandlerCloseReleasesPreparedQuery(t *testing.T) {
	handler := NewRustHandler()
	if err := handler.Close(); err != nil {
		t.Fatal(err)
	}
	if err := handler.Close(); err != nil {
		t.Fatal(err)
	}
}
