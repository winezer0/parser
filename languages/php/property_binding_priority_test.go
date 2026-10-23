package php

import "testing"

// TestPHPPropertyBindingPriority checks declared and assignment evidence conflicts.
func TestPHPPropertyBindingPriority(t *testing.T) {
	for _, tc := range []struct {
		name     string
		bindings []phpPropertyBinding
		wantType string
		wantRank int
	}{
		{"declared_over_assignment", []phpPropertyBinding{{"service", "A", phpPropertyTypeAssignment}, {"service", "B", phpPropertyTypeDeclared}}, "B", phpPropertyTypeDeclared},
		{"same_type", []phpPropertyBinding{{"service", "A", phpPropertyTypeAssignment}, {"service", "A", phpPropertyTypeAssignment}}, "A", phpPropertyTypeAssignment},
		{"conflicting_assignments", []phpPropertyBinding{{"service", "A", phpPropertyTypeAssignment}, {"service", "B", phpPropertyTypeAssignment}}, "", 0},
		{"unknown_assignment", []phpPropertyBinding{{"service", "A", phpPropertyTypeAssignment}, {"service", "", phpPropertyTypeAssignment}}, "", 0},
		{"different_property", []phpPropertyBinding{{"other", "A", phpPropertyTypeDeclared}}, "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotType, gotRank := phpResolvePropertyBinding(tc.bindings, "service")
			if gotType != tc.wantType || gotRank != tc.wantRank {
				t.Fatalf("type/rank = %q/%d, want %q/%d", gotType, gotRank, tc.wantType, tc.wantRank)
			}
		})
	}
}

// TestPHPPropertyLookupKeepsContainerScope checks overlapping class ranges.
func TestPHPPropertyLookupKeepsContainerScope(t *testing.T) {
	env := &phpExpressionContext{properties: []phpPropertyScope{
		{start: 1, end: 30, bindings: []phpPropertyBinding{{"service", "Outer", phpPropertyTypeDeclared}}},
		{start: 10, end: 20, bindings: []phpPropertyBinding{{"service", "Inner", phpPropertyTypeDeclared}}},
	}}
	for _, tc := range []struct {
		line int
		want string
	}{
		{5, "Outer"}, {15, "Inner"}, {25, "Outer"}, {31, ""},
	} {
		if got := env.lookupProperty("service", tc.line); got != tc.want {
			t.Errorf("line %d: type = %q, want %q", tc.line, got, tc.want)
		}
	}
}

// TestPHPPropertyBindingRejectsInvalidEvidence checks uncertain writes and invalid declarations.
func TestPHPPropertyBindingRejectsInvalidEvidence(t *testing.T) {
	scope := &phpPropertyScope{}
	phpAddPropertyBinding(scope, "service", "", phpPropertyTypeDeclared)
	phpAddPropertyBinding(scope, "", "A", phpPropertyTypeDeclared)
	phpAddPropertyBinding(scope, "service", "A", 0)
	if len(scope.bindings) != 0 {
		t.Fatalf("invalid bindings = %#v", scope.bindings)
	}
	phpAddPropertyBinding(scope, "service", "", phpPropertyTypeAssignment)
	if got, rank := scope.lookup("service"); got != "" || rank != phpPropertyTypeAssignment {
		t.Fatalf("unknown assignment = %q/%d", got, rank)
	}
	phpAddPropertyBinding(scope, "service", "A", phpPropertyTypeDeclared)
	if got, rank := scope.lookup("service"); got != "A" || rank != phpPropertyTypeDeclared {
		t.Fatalf("declared type = %q/%d", got, rank)
	}
}

// TestPHPPropertyLookupWithoutEvidence keeps absent receivers unresolved.
func TestPHPPropertyLookupWithoutEvidence(t *testing.T) {
	var missing *phpExpressionContext
	if got := missing.lookupProperty("service", 1); got != "" {
		t.Fatalf("nil environment type = %q", got)
	}
	var missingScope *phpPropertyScope
	if got, rank := missingScope.lookup("service"); got != "" || rank != 0 {
		t.Fatalf("nil scope evidence = %q/%d", got, rank)
	}
	env := &phpExpressionContext{properties: []phpPropertyScope{{start: 1, end: 8}}}
	if got := env.lookupProperty("service", 3); got != "" {
		t.Fatalf("unbound property type = %q", got)
	}
	if got := env.lookupProperty("", 3); got != "" {
		t.Fatalf("empty property type = %q", got)
	}
	if got, rank := phpResolvePropertyBinding(nil, ""); got != "" || rank != 0 {
		t.Fatalf("empty evidence = %q/%d", got, rank)
	}
}

// TestPHPPropertyScopeIgnoresMissingAST checks incomplete files do not invent scopes.
func TestPHPPropertyScopeIgnoresMissingAST(t *testing.T) {
	env := &phpExpressionContext{}
	phpCollectPropertyScopes(nil, nil, env)
	phpCollectPropertyScopes(nil, nil, nil)
	if phpIsPropertyContainer(nil) {
		t.Fatal("nil AST classified as property container")
	}
	if len(env.properties) != 0 {
		t.Fatalf("property scopes = %#v", env.properties)
	}
}
