package stdlib

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta"
)

// TestKotlinArrayFactoryElements checks exact catalog identities and unbounded positional arity.
func TestKotlinArrayFactoryElements(t *testing.T) {
	for name, result := range map[string]string{"arrayOf": "Array", "booleanArrayOf": "BooleanArray", "byteArrayOf": "ByteArray", "charArrayOf": "CharArray", "shortArrayOf": "ShortArray", "intArrayOf": "IntArray", "longArrayOf": "LongArray", "floatArrayOf": "FloatArray", "doubleArrayOf": "DoubleArray"} {
		t.Run(name, func(t *testing.T) {
			factory, ok := LookupFactoryReturn(basetypes.LanguageKotlin, "kotlin", name)
			if !ok || !factory.ElementsFromArguments || langmeta.ReturnTypeAt(factory.ReturnTypes, 0) != result || factory.ArgCount == nil || !factory.ArgCount.Contains(0) || !factory.ArgCount.Contains(64) {
				t.Fatalf("factory contract=%+v, found=%t", factory, ok)
			}
			if _, found := LookupFactoryReturn(basetypes.LanguageKotlin, "application", name); found {
				t.Fatal("source package cannot inherit a catalog factory contract")
			}
		})
	}
}
