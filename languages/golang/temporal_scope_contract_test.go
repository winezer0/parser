package golang

import "testing"

// TestGoTemporalVariableTraceRejectsInvisibleDeclarations prevents unrelated block bindings from becoming dispatch names.
func TestGoTemporalVariableTraceRejectsInvisibleDeclarations(t *testing.T) {
	for _, tc := range []struct {
		body, want string
		ok         bool
	}{
		{`var name string; _ = func(){ name := "Wrong"; _ = name }; dispatch(name)`, "", false},
		{`name := "Daily"; _ = func(){ name := "Wrong"; _ = name }; dispatch(name)`, "Daily", true},
		{`var name string; { name := "Wrong"; _ = name }; dispatch(name)`, "", false},
		{`name := "Daily"; mutate := func(){ name = "Other" }; mutate(); dispatch(name)`, "", false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			src := []byte("package demo\nfunc use(){" + tc.body + "}")
			root := parseGo(t, string(src))
			call := goFindCallByName(root, src, "dispatch")
			if call == nil {
				t.Fatal("missing dispatch")
			}
			value, constant, ok := goTemporalVarTrace(call, "name", src)
			if value != tc.want || constant != "" || ok != tc.ok {
				t.Fatalf("trace=(%q,%q,%t), want (%q,empty,%t)", value, constant, ok, tc.want, tc.ok)
			}
		})
	}
}
