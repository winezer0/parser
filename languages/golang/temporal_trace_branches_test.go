package golang

import (
	"testing"

	sitter "github.com/winezer0/parser/tsitter"
)

// TestGoTemporalDefaultCallBoundaries preserves literal, symbolic, and unknown defaults.
func TestGoTemporalDefaultCallBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, expr, value string
		constant, ok      bool
	}{
		{"literal", `cmp.Or(os.Getenv("KEY"), "Daily")`, "Daily", false, true},
		{"constant", `cmp.Or(os.Getenv("KEY"), pkg.Daily)`, "Daily", true, true},
		{"no_env", `cmp.Or("Daily", "Weekly")`, "", false, false},
		{"no_default", `cmp.Or(os.Getenv("KEY"))`, "", false, false},
		{"dynamic_default", `cmp.Or(os.Getenv("KEY"), choose())`, "", false, false},
		{"different_os_method", `cmp.Or(os.ReadFile("KEY"), "Daily")`, "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call, src := callExprInFunc(t, tc.expr)
			value, constant, ok := goCallEnvDefaultLiteral(call, src)
			if value != tc.value || constant != tc.constant || ok != tc.ok {
				t.Fatalf("default=(%q,%t,%t), want (%q,%t,%t)", value, constant, ok, tc.value, tc.constant, tc.ok)
			}
		})
	}
}

// TestGoTemporalHelperDefaults preserves explicit helper configuration and rejects unrelated calls.
func TestGoTemporalHelperDefaults(t *testing.T) {
	for _, tc := range []struct {
		name, expr, value       string
		extra                   map[string]bool
		heuristic, constant, ok bool
	}{
		{"qualified_allowlist", `cfg.GetEnvOrDefault("KEY", "Daily")`, "Daily", nil, false, false, true},
		{"custom_allowlist", `cfg.Custom("KEY", pkg.Daily)`, "Daily", map[string]bool{"custom": true}, false, true, true},
		{"missing_default", `GetEnvOrDefault("KEY")`, "", nil, false, false, false},
		{"unknown", `cfg.Other("KEY", "Daily")`, "", nil, false, false, false},
		{"anonymous", `func() {}()`, "", nil, false, false, false},
		{"qualified_heuristic", `cfg.CustomEnv("KEY", DefaultName)`, "DefaultName", nil, true, true, true},
		{"heuristic_missing_default", `cfg.CustomEnv("KEY")`, "", nil, true, false, false},
		{"heuristic_anonymous", `func() {}()`, "", nil, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call, src := callExprInFunc(t, tc.expr)
			value, constant, ok := goEnvHelperDefaultLiteral(call, src, tc.extra)
			if tc.heuristic {
				value, constant, ok = goEnvHelperHeuristicDefault(call, src)
			}
			if value != tc.value || constant != tc.constant || ok != tc.ok {
				t.Fatalf("helper=(%q,%t,%t), want (%q,%t,%t)", value, constant, ok, tc.value, tc.constant, tc.ok)
			}
		})
	}
}

// TestGoTemporalAssignmentSlots rejects multi-result guesses and preserves parallel assignment slots.
func TestGoTemporalAssignmentSlots(t *testing.T) {
	for _, tc := range []struct{ statement, name, want string }{
		{`left, right := "First", "Second"`, "right", `"Second"`},
		{`left, right := names()`, "right", ""},
		{`left := "First"`, "missing", ""},
		{`obj.field = "First"`, "field", ""},
	} {
		t.Run(tc.statement+tc.name, func(t *testing.T) {
			source := "package p\nfunc f() { " + tc.statement + " }"
			root := parseGo(t, source)
			var assignment *sitter.Node
			walkAST(root, func(n *sitter.Node) bool {
				if n.Type() == "short_var_declaration" || n.Type() == "assignment_statement" {
					assignment = n
					return false
				}
				return true
			})
			if assignment == nil {
				t.Fatal("missing assignment")
			}
			rhs := goAssignRHSExpr(assignment, tc.name, []byte(source))
			got := ""
			if rhs != nil {
				got = rhs.Content([]byte(source))
			}
			if got != tc.want {
				t.Fatalf("assignment RHS=%q, want %q", got, tc.want)
			}
		})
	}
}
