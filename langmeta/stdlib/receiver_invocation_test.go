package stdlib

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestReceiverInvocationProtocols distinguishes executable functional methods from other members.
func TestReceiverInvocationProtocols(t *testing.T) {
	for _, test := range []struct {
		receiver, method string
		arity            int
	}{
		{"Function", "apply", 1}, {"BiFunction", "apply", 2}, {"Supplier", "get", 0},
		{"Consumer", "accept", 1}, {"BiConsumer", "accept", 2}, {"Predicate", "test", 1},
		{"BiPredicate", "test", 2}, {"UnaryOperator", "apply", 1}, {"BinaryOperator", "apply", 2},
	} {
		t.Run(test.receiver, func(t *testing.T) {
			got, ok := LookupReceiverMethod(basetypes.LanguageJava, "java.util.function", test.receiver, test.method)
			if !ok || !got.InvokesReceiver || got.ArgCount == nil || !got.ArgCount.Contains(test.arity) || got.ArgCount.Contains(test.arity+1) {
				t.Fatalf("functional method = %#v, found=%v", got, ok)
			}
			other, _ := LookupReceiverMethod(basetypes.LanguageJava, "java.util.function", test.receiver, "toString")
			if other.InvokesReceiver {
				t.Fatal("ordinary object member invokes functional receiver")
			}
		})
	}
	for _, test := range []struct{ pkg, receiver, method string }{{"java.lang", "Runnable", "run"}, {"java.util.concurrent", "Callable", "call"}} {
		got, ok := LookupReceiverMethod(basetypes.LanguageJava, test.pkg, test.receiver, test.method)
		if !ok || !got.InvokesReceiver || got.ArgCount == nil || !got.ArgCount.Contains(0) {
			t.Fatalf("zero-argument protocol = %#v, found=%v", got, ok)
		}
	}
}
