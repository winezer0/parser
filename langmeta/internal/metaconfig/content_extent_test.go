package metaconfig

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestContentExtentValidation prevents interval claims without a declared length result.
func TestContentExtentValidation(t *testing.T) {
	for _, test := range []struct {
		name        string
		extent      string
		length      *int
		destination string
		valid       bool
	}{
		{"whole", "", nil, basetypes.ContentPortArgument, true},
		{"partial", basetypes.ContentExtentPartial, nil, basetypes.ContentPortArgument, true},
		{"partial with length", basetypes.ContentExtentPartial, extentIndex(0), basetypes.ContentPortArgument, false},
		{"prefix", basetypes.ContentExtentWrittenPrefix, extentIndex(0), basetypes.ContentPortArgument, true},
		{"receiver", basetypes.ContentExtentWrittenPrefix, extentIndex(0), basetypes.ContentPortReceiver, true},
		{"missing length", basetypes.ContentExtentWrittenPrefix, nil, basetypes.ContentPortArgument, false},
		{"unknown length", basetypes.ContentExtentWrittenPrefix, extentIndex(2), basetypes.ContentPortArgument, false},
		{"negative length", basetypes.ContentExtentWrittenPrefix, extentIndex(-1), basetypes.ContentPortArgument, false},
		{"orphan length", "", extentIndex(0), basetypes.ContentPortArgument, false},
		{"unknown extent", "all", extentIndex(0), basetypes.ContentPortArgument, false},
		{"return extent", basetypes.ContentExtentWrittenPrefix, extentIndex(0), basetypes.ContentPortReturn, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			effect := basetypes.ContentEffect{To: basetypes.ContentPort{Kind: test.destination, Field: basetypes.ContentStorageField}, Extent: test.extent, LengthReturn: test.length}
			if got := contentExtentValid(SymbolSpec{ReturnTypes: []string{"int", "error"}}, effect); got != test.valid {
				t.Fatalf("valid=%v, expected=%v", got, test.valid)
			}
		})
	}
}

func extentIndex(value int) *int { return &value }
