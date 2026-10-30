package kotlin

import "testing"

// TestReceiverUseOwnership retains only real instance-owned receiver occurrences.
func TestReceiverUseOwnership(t *testing.T) {
	for _, test := range []struct {
		source string
		want   bool
	}{{"class C {\nfun f(){sink(this)}\n}\n", true}, {"fun f(){sink(this)}", false}} {
		facts, err := NewKotlinExtractor().SourceOperationSpans("receiver.kt", []byte(test.source))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, operation := range facts {
			for _, use := range operation.ReceiverUses {
				if use.Text != "this" {
					t.Fatalf("unexpected receiver use: %+v", use)
				}
				found = true
			}
		}
		if found != test.want {
			t.Fatalf("instance receiver=%v want %v", found, test.want)
		}
	}
}
