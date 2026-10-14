package golang

import (
	"reflect"
	"testing"
)

// TestGoBalancedFrameworkArguments ignores delimiters inside literals and rejects incomplete calls.
func TestGoBalancedFrameworkArguments(t *testing.T) {
	for _, tc := range []struct {
		source, want string
		start        int
	}{
		{`("a)\"", makeHandler(1, 2))`, `"a)\"", makeHandler(1, 2)`, 0},
		{"(`a)b`, handler)", "`a)b`, handler", 0},
		{`(')', handler)`, `')', handler`, 0},
		{`(handler`, "", 0},
		{`handler`, "", 0},
		{`(handler)`, "", -1},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if got := goBalancedCallArgs([]byte(tc.source), tc.start); got != tc.want {
				t.Fatalf("args=%q, want %q", got, tc.want)
			}
		})
	}
}

// TestGoHandlerCandidatesIgnoreExpressions preserves qualified handlers without treating arbitrary expressions as names.
func TestGoHandlerCandidatesIgnoreExpressions(t *testing.T) {
	for _, tc := range []struct {
		args string
		want []string
	}{
		{`"/x", , func(){}, handler`, []string{"handler"}},
		{`"/x", middleware(1, 2), pkg.Handler`, []string{"middleware", "pkg.Handler"}},
		{`"/x", values[0], 123, (dynamic)`, nil},
	} {
		t.Run(tc.args, func(t *testing.T) {
			if got := ginHandlerIdents(tc.args); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("handlers=%v, want %v", got, tc.want)
			}
		})
	}
}
