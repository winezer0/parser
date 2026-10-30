package tsmgr

import (
	"reflect"
	"testing"
)

// TestPythonFixedMappingArguments checks exact keyword expansion without interpreting dynamic mappings.
func TestPythonFixedMappingArguments(t *testing.T) {
	for _, test := range []struct {
		name, arguments string
		want            []string
	}{
		{"literal", `**{"second": value}`, []string{"0:second:value:false"}},
		{"single quotes", `**{'second': value}`, []string{"0:second:value:false"}},
		{"unicode key", `**{"参数": value}`, []string{"0:参数:value:false"}},
		{"triple quotes", `**{"""second""": value}`, []string{"0:second:value:false"}},
		{"reordered", `**{"second": value, "first": safe}`, []string{"0:second:value:false", "0:first:safe:false"}},
		{"parenthesized mapping", `**(({"second": value}))`, []string{"0:second:value:false"}},
		{"parenthesized key", `**{("second"): value}`, []string{"0:second:value:false"}},
		{"empty", `first, **{}`, []string{"1::first:false"}},
		{"mixed", `first, **{"second": value}, third=other`, []string{"1::first:false", "0:second:value:false", "0:third:other:false"}},
		{"last key wins", `**{"second": first, "second": value}`, []string{"0:second:value:false"}},
		{"separate mappings conflict", `**{"second": first}, **{"second": value}`, []string{"0:second:first:false", "0:second:value:false"}},
		{"explicit keyword conflict", `second=first, **{"second": value}`, []string{"0:second:first:false", "0:second:value:false"}},
		{"unknown mapping", `**values`, []string{"1::**values:true"}},
		{"dynamic key", `**{key: value}`, []string{"1::**{key: value}:true"}},
		{"nested unknown", `**{"second": value, **values}`, []string{"1::**{\"second\": value, **values}:true"}},
		{"comprehension", `**{key: value for key in values}`, []string{"1::**{key: value for key in values}:true"}},
		{"non string key", `**{1: value}`, []string{"1::**{1: value}:true"}},
		{"escaped key", `**{"se\u0063ond": value}`, []string{`1::**{"se\u0063ond": value}:true`}},
		{"prefixed key", `**{r"second": value}`, []string{`1::**{r"second": value}:true`}},
		{"interpolated key", `**{f"{key}": value}`, []string{`1::**{f"{key}": value}:true`}},
		{"empty key", `**{"": value}`, []string{`1::**{"": value}:true`}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := pythonSourceArgumentShapes(t, test.arguments); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("arguments=%q want=%q", got, test.want)
			}
		})
	}
}
