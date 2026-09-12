package builtin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestLookup_KotlinBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		symbol   string
		wantKind basetypes.NodeKind
		wantOk   bool
	}{
		{name: "Kotlin primitive type", symbol: "Int", wantKind: basetypes.KindType, wantOk: true},
		{name: "Kotlin unit type", symbol: "Unit", wantKind: basetypes.KindType, wantOk: true},
		{name: "Kotlin runtime API is not builtin", symbol: "Runtime.exec", wantKind: "", wantOk: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := LookupUnique("kotlin", tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("Lookup(%q, %q) ok = %v, want %v", "kotlin", tt.symbol, ok, tt.wantOk)
			}
			if ok && kind != tt.wantKind {
				t.Errorf("Lookup(%q, %q) kind = %q, want %q", "kotlin", tt.symbol, kind, tt.wantKind)
			}
		})
	}
}
