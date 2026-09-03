package matcher

import "testing"

func TestMatchPackage(t *testing.T) {
	tests := []struct {
		name  string
		rule  PackageRule
		value string
		want  bool
	}{
		{name: "exact", rule: PackageRule{Pattern: "fmt", Mode: Exact}, value: "fmt", want: true},
		{name: "exact child", rule: PackageRule{Pattern: "fmt", Mode: Exact}, value: "fmt/print", want: false},
		{name: "exact mismatch", rule: PackageRule{Pattern: "fmt", Mode: Exact}, value: "os", want: false},
		{name: "prefix child", rule: PackageRule{Pattern: "net", Mode: Prefix}, value: "net/http", want: true},
		{name: "prefix dot child", rule: PackageRule{Pattern: "java.util", Mode: Prefix}, value: "java.util.concurrent", want: true},
		{name: "prefix colon child", rule: PackageRule{Pattern: "std", Mode: Prefix}, value: "std::io", want: true},
		{name: "prefix boundary", rule: PackageRule{Pattern: "net", Mode: Prefix}, value: "network", want: false},
		{name: "prefix partial component", rule: PackageRule{Pattern: "java.util", Mode: Prefix}, value: "java.utility", want: false},
		{name: "root", rule: PackageRule{Pattern: "serde", Mode: Root}, value: "serde::de", want: true},
		{name: "root child", rule: PackageRule{Pattern: "std", Mode: Root}, value: "std::process", want: true},
		{name: "root mismatch", rule: PackageRule{Pattern: "std", Mode: Root}, value: "serde::std", want: false},
		{name: "empty pattern", rule: PackageRule{Pattern: "", Mode: Prefix}, value: "anything", want: false},
		{name: "unknown mode", rule: PackageRule{Pattern: "fmt", Mode: Mode("suffix")}, value: "fmt", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MatchPackage(tt.rule, tt.value, DefaultSeparators); got != tt.want {
				t.Fatalf("MatchPackage(%#v, %q) = %v, want %v", tt.rule, tt.value, got, tt.want)
			}
		})
	}
}

func TestHasPrefixUsesConfiguredSeparators(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		prefix string
		seps   string
		want   bool
	}{
		{name: "slash", value: "net/http", prefix: "net", seps: "/", want: true},
		{name: "dot", value: "java.util.concurrent", prefix: "java.util", seps: ".", want: true},
		{name: "not configured", value: "java.util.concurrent", prefix: "java.util", seps: "/", want: false},
		{name: "exact", value: "net", prefix: "net", seps: "/", want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := HasPrefix(test.value, test.prefix, test.seps); got != test.want {
				t.Fatalf("HasPrefix(%q, %q, %q) = %v, want %v", test.value, test.prefix, test.seps, got, test.want)
			}
		})
	}
}

func TestNormalizePackage(t *testing.T) {
	tests := []struct {
		name string
		mode Normalization
		in   string
		want string
	}{
		{name: "python", mode: NormalizeTopLevel, in: "urllib.parse", want: "urllib"},
		{name: "rust", mode: NormalizeRustRoot, in: "std::process", want: "std"},
		{name: "node", mode: NormalizeNodeCore, in: "node:fs/promises", want: "fs"},
		{name: "identity trims", mode: NormalizeIdentity, in: "  fmt  ", want: "fmt"},
		{name: "node bare", mode: NormalizeNodeCore, in: "fs/promises", want: "fs"},
		{name: "rust single", mode: NormalizeRustRoot, in: "serde", want: "serde"},
		{name: "top level single", mode: NormalizeTopLevel, in: "os", want: "os"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizePackage(tt.in, tt.mode); got != tt.want {
				t.Fatalf("NormalizePackage(%q, %q) = %q, want %q", tt.in, tt.mode, got, tt.want)
			}
		})
	}
}

func TestRuleSetAppliesNormalizationAndRules(t *testing.T) {
	rules := RuleSet{
		Normalization: NormalizeTopLevel,
		Rules:         []PackageRule{{Pattern: "os", Mode: Prefix}},
	}
	for _, test := range []struct {
		value string
		want  bool
	}{
		{value: "os", want: true},
		{value: "os.path", want: true},
		{value: "requests", want: false},
	} {
		if got := rules.Match(test.value); got != test.want {
			t.Errorf("RuleSet.Match(%q) = %v, want %v", test.value, got, test.want)
		}
	}
}
