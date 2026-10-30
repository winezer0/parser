package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestStorageReceiverOccurrences distinguishes member, index and pointer writes from their bases.
func TestStorageReceiverOccurrences(t *testing.T) {
	for _, test := range []struct{ target, kind string }{
		{"obj.field", basetypes.SourceAccessMember},
		{"items[0]", basetypes.SourceAccessIndex},
		{"*ptr", basetypes.SourceAccessDereference},
	} {
		t.Run(test.target, func(t *testing.T) {
			source := []byte("void f(){" + test.target + "=target(); sink(" + test.target + ");}")
			facts, err := NewCExtractor().SourceOperationSpans("storage.c", source)
			if err != nil {
				t.Fatal(err)
			}
			writes, reads := 0, 0
			for _, fact := range facts {
				for _, access := range fact.Accesses {
					if access.Expression.Text != test.target || access.Kind != test.kind {
						continue
					}
					if access.Written {
						writes++
					} else if fact.Text == "sink("+test.target+")" {
						reads++
					}
				}
			}
			if writes != 1 || reads != 1 {
				t.Fatalf("writes=%d reads=%d, want one each", writes, reads)
			}
		})
	}
}
