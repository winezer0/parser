package typescript

import "testing"

func TestGetLanguage(t *testing.T) {
	if GetLanguage() == nil {
		t.Fatal("GetLanguage returned nil")
	}
}
