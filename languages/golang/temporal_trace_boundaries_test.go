package golang

import "testing"

// TestGoTemporalTraceBoundaries separates constant evidence, missing helpers, and unresolved runtime values.
func TestGoTemporalTraceBoundaries(t *testing.T) {
	for _, tc := range []struct {
		declarations, body, literal, constant string
		ok                                    bool
	}{
		{`const Daily="x"`, `name := Daily; dispatch(name)`, "", "Daily", true},
		{"", `name := constants.Daily; dispatch(name)`, "", "Daily", true},
		{"", `name := os.Getenv("KEY"); dispatch(name)`, "", "", false},
		{"", `name := helper(value); dispatch(name)`, "", "", false},
		{"", `name := unknown(); dispatch(name)`, "", "", false},
		{"", `name := ""; dispatch(name)`, "", "", false},
		{"", `name := 123; dispatch(name)`, "", "", false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			src := []byte("package demo\n" + tc.declarations + "\nfunc use(){" + tc.body + "}")
			root := parseGo(t, string(src))
			call := goFindCallByName(root, src, "dispatch")
			if call == nil {
				t.Fatal("missing dispatch")
			}
			lit, constant, ok := goTemporalVarTrace(call, "name", src)
			if lit != tc.literal || constant != tc.constant || ok != tc.ok {
				t.Fatalf("trace=(%q,%q,%t)", lit, constant, ok)
			}
		})
	}
}

// TestGoTemporalEnvironmentTraceInvalidation clears stale defaults after an ambiguous assignment.
func TestGoTemporalEnvironmentTraceInvalidation(t *testing.T) {
	for _, tc := range []struct {
		body, constant, origin string
		ok                     bool
	}{
		{`name := GetEnvOrDefault("KEY", constants.Daily); dispatch(name)`, "Daily", "const_ref", true},
		{`name := CustomEnv("KEY", constants.Daily); dispatch(name)`, "Daily", "heuristic", true},
		{`name := GetEnvOrDefault("KEY", "Daily"); name, other = pair(); dispatch(name)`, "", "", false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			src := []byte("package demo\nfunc use(){" + tc.body + "}")
			root := parseGo(t, string(src))
			call := goFindCallByName(root, src, "dispatch")
			if call == nil {
				t.Fatal("missing dispatch")
			}
			lit, constant, origin, ok := goTemporalEnvDefaultName(call, "name", src, nil)
			if lit != "" || constant != tc.constant || origin != tc.origin || ok != tc.ok {
				t.Fatalf("trace=(%q,%q,%q,%t)", lit, constant, origin, ok)
			}
		})
	}
}
