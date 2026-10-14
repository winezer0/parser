package python

import "testing"

// TestPythonHandlerLifecycle checks the public language registration contract.
func TestPythonHandlerLifecycle(t *testing.T) {
	handler := NewPyHandler()
	if got := handler.Extensions(); len(got) != 1 || got[0] != ".py" {
		t.Errorf("extensions=%v", got)
	}
	if err := handler.Close(); err != nil {
		t.Fatal(err)
	}
	var absent *PyHandler
	if err := absent.Close(); err != nil {
		t.Fatal(err)
	}
}
