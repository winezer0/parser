package languages_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/pipeline"
)

func TestLanguageFlowCapabilityMatrix(t *testing.T) {
	tests := []struct {
		name                         string
		capabilities                 basetypes.LanguageCapabilities
		base, callSite, full, memory bool
	}{
		{"go", golang.NewGoHandler().Capabilities(), true, true, true, false},
		{"java", java.NewJavaHandler().Capabilities(), true, true, true, false},
		{"javascript", javascript.NewJSHandler().Capabilities(), true, true, true, false},
		{"python", python.NewPyHandler().Capabilities(), true, true, true, false},
		{"typescript", typescript.NewTSHandler().Capabilities(), true, false, false, false},
		{"kotlin", kotlin.NewKtHandler().Capabilities(), false, false, false, false},
		{"rust", rust.NewRustHandler().Capabilities(), false, false, false, false},
		{"cpp", cpp.NewCppHandler().Capabilities(), true, false, false, false},
		{"c", c_lang.NewCHandler().Capabilities(), true, false, false, false},
		{"csharp", csharp.NewCSharpHandler().Capabilities(), false, false, false, false},
		{"php", php.NewPhpHandler().Capabilities(), false, false, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertCapability(t, test.capabilities, basetypes.CapabilityBaseValueFlow, test.base)
			assertCapability(t, test.capabilities, basetypes.CapabilityCallSiteIdentity, test.callSite)
			assertCapability(t, test.capabilities, basetypes.CapabilityFullValueFlow, test.full)
			assertCapability(t, test.capabilities, basetypes.CapabilityMemoryBinding, test.memory)
		})
	}
}

func TestFullValueFlowLanguageFixtures(t *testing.T) {
	cases := []struct {
		language string
		source   string
		handler  pipeline.NodeHandler
	}{
		{language: "go", handler: golang.NewGoHandler(), source: "package sample\nfunc Source(input string) string { value := input; return Helper(value) }\nfunc Helper(value string) string { return value }"},
		{language: "java", handler: java.NewJavaHandler(), source: "class Sample { String source(String input) { String value = input; return helper(value); } String helper(String value) { return value; } }"},
		{language: "javascript", handler: javascript.NewJSHandler(), source: "function source(input) { const value = input; return helper(value) } function helper(value) { return value }"},
		{language: "python", handler: python.NewPyHandler(), source: "def source(input):\n    value = input\n    return helper(value)\ndef helper(value):\n    return value\n"},
	}
	for _, test := range cases {
		t.Run(test.language, func(t *testing.T) {
			pipelineExtractor := pipeline.NewExtractPipeline(test.handler)
			result, err := pipelineExtractor.Extract("flow_fixture."+test.language, []byte(test.source), nil)
			require.NoError(t, err)
			defer result.Tree.Release()
			found := map[basetypes.EdgeKind]bool{}
			for _, edge := range result.Edges {
				if edge != nil && (edge.Kind == basetypes.EdgeValueFlow || edge.Kind == basetypes.EdgeArgOf || edge.Kind == basetypes.EdgeReturnsTo) {
					found[edge.Kind] = true
				}
			}
			require.True(t, found[basetypes.EdgeValueFlow] || found[basetypes.EdgeArgOf] || found[basetypes.EdgeReturnsTo], "fixture emitted no value-flow evidence")
		})
	}
}

func TestLanguageFlowBoundaryFixtures(t *testing.T) {
	cases := []struct {
		language string
		source   string
		handler  pipeline.NodeHandler
	}{
		{language: "typescript", handler: typescript.NewTSHandler(), source: "function source(input: string): string { const value = input; return helper(value) } function helper(value: string): string { return value }"},
		{language: "c", handler: c_lang.NewCHandler(), source: "const char *helper(const char *value) { return value; } const char *source(const char *input) { return helper(input); }"},
		{language: "cpp", handler: cpp.NewCppHandler(), source: "const char *helper(const char *value) { return value; } const char *source(const char *input) { return helper(input); }"},
		{language: "kotlin", handler: kotlin.NewKtHandler(), source: "fun helper(value: String): String = value\nfun source(input: String): String { val value = input; return helper(value) }"},
		{language: "rust", handler: rust.NewRustHandler(), source: "fn helper(value: &str) -> &str { value }\nfn source(input: &str) -> &str { let value = input; helper(value) }"},
		{language: "csharp", handler: csharp.NewCSharpHandler(), source: "class Sample { string Helper(string value) { return value; } string Source(string input) { var value = input; return Helper(value); } }"},
		{language: "php", handler: php.NewPhpHandler(), source: "<?php function helper($value) { return $value; } function source($input) { $value = $input; return helper($value); }"},
	}
	for _, test := range cases {
		t.Run(test.language, func(t *testing.T) {
			pipelineExtractor := pipeline.NewExtractPipeline(test.handler)
			result, err := pipelineExtractor.Extract("flow_boundary."+test.language, []byte(test.source), nil)
			require.NoError(t, err)
			require.NotEmpty(t, result.Nodes)
			result.Tree.Release()
			capabilityProvider, ok := test.handler.(pipeline.CapabilityProvider)
			if ok && capabilityProvider.Capabilities().Has(basetypes.CapabilityFullValueFlow) {
				t.Fatalf("boundary fixture handler unexpectedly claims FullValueFlow without a first-tier fixture")
			}
		})
	}
}

func assertCapability(t *testing.T, capabilities basetypes.LanguageCapabilities, capability basetypes.Capability, want bool) {
	t.Helper()
	if got := capabilities.Has(capability); got != want {
		t.Fatalf("capability %q = %v, want %v", capability, got, want)
	}
}
