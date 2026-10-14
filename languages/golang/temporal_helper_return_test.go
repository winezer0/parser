package golang

import "testing"

// TestGoTemporalFuncReturnName covers unambiguous and rejected helper return forms.
func TestGoTemporalFuncReturnName(t *testing.T) {
	cases := []struct {
		name      string
		helper    string
		wantLit   string
		wantConst string
		wantOK    bool
	}{
		{"literal", `func activityName() string { return "literal" }`, "literal", "", true},
		{"raw_literal", "func activityName() string { return `raw` }", "raw", "", true},
		{"constant", `const activity = "constant"; func activityName() string { return activity }`, "", "activity", true},
		{"selector", `func activityName() string { return names.Activity }`, "", "Activity", true},
		{"multiple_returns", `func activityName(ok bool) string { if ok { return "a" }; return "b" }`, "", "", false},
		{"no_return", `func activityName() string { panic("missing") }`, "", "", false},
		{"external_body", `func activityName() string`, "", "", false},
		{"missing_helper", ``, "", "", false},
		{"multiple_values", `func activityName() (string, string) { return "one", "two" }`, "", "", false},
		{"empty_literal", `func activityName() string { return "" }`, "", "", false},
		{"computed_value", `func activityName() string { return "one" + "two" }`, "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := "package sample\n" + tc.helper + "\nfunc register() { RegisterActivity(activityName()) }"
			root := parseGo(t, source)
			bytes := []byte(source)
			call := goFindCallByName(root, bytes, "activityName")
			if call == nil {
				t.Fatal("missing helper call")
			}
			literal, constant, ok := goTemporalFuncReturnName(call, call, bytes)
			if literal != tc.wantLit || constant != tc.wantConst || ok != tc.wantOK {
				t.Fatalf("goTemporalFuncReturnName() = (%q, %q, %t)", literal, constant, ok)
			}
		})
	}
}
