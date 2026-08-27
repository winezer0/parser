package basetypes

import "testing"

// TestResolverReasonConstants 验证解析原因常量保持稳定，入参为测试上下文，返回值为空。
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
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Fatalf("resolver reason = %q, want %q", test.got, test.want)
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
