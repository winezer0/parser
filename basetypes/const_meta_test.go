package basetypes

import "testing"

// TestResolverReasonConstants verifies stable resolver reason values.
func TestResolverReasonConstants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "cross file or dynamic", got: ResolverReasonCrossFileOrDynamic, want: "cross_file_or_dynamic"},
		{name: "ambiguous candidates", got: ResolverReasonAmbiguousFallback, want: "ambiguous_candidates"},
		{name: "local miss", got: ResolverReasonLocalMiss, want: "local_miss"},
		{name: "speculative dispatch", got: ResolverReasonSpeculativeDispatch, want: "speculative_dispatch"},
		{name: "candidate limit exceeded", got: ResolverReasonCandidateLimitExceeded, want: "candidate_limit_exceeded"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Fatalf("resolver reason = %q, want %q", test.got, test.want)
			}
		})
	}
}

// TestCandidateEvidenceConstants verifies stable candidate evidence values.
func TestCandidateEvidenceConstants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "method name and arity", got: CandidateMatchMethodNameArity, want: "method_name_arity"},
		{name: "argument types", got: CandidateMatchMethodNameArityArgTypes, want: "method_name_arity_arg_types"},
		{name: "method reason", got: ResolverReasonAPIMethodNameArity, want: "resolve_api_method_name_arity"},
		{name: "argument type reason", got: ResolverReasonAPIMethodNameArityArgTypes, want: "resolve_api_method_name_arity_arg_types"},
		{name: "function name and arity", got: CandidateMatchFunctionNameArity, want: "function_name_arity"},
		{name: "function reason", got: ResolverReasonAPIFunctionNameArity, want: "resolve_api_function_name_arity"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Fatalf("candidate evidence = %q, want %q", test.got, test.want)
			}
		})
	}
}

// TestCandidateStatusConstants verifies stable candidate decision status values.
func TestCandidateStatusConstants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "active", got: CandidateStatusActive, want: "active"},
		{name: "conflict", got: CandidateStatusConflict, want: "conflict"},
		{name: "truncated", got: CandidateStatusTruncated, want: "truncated"},
		{name: "unresolved", got: CandidateStatusUnresolved, want: "unresolved"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Fatalf("candidate status = %q, want %q", test.got, test.want)
			}
		})
	}
}
