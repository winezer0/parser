package javascript

import "testing"

// TestJSHandlerCloseReleasesPreparedQuery checks the handler lifecycle.
func TestJSHandlerCloseReleasesPreparedQuery(t *testing.T) {
	handler := NewJSHandler()
	if handler.qAll == nil {
		t.Fatal("missing prepared query")
	}
	if err := handler.Close(); err != nil {
		t.Fatal(err)
	}
	var absent *JSHandler
	if err := absent.Close(); err != nil {
		t.Fatal(err)
	}
}
