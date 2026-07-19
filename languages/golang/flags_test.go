package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoFlags_LaunchDarklyCheck(t *testing.T) {
	src := []byte(`package foo

import "gopkg.in/launchdarkly/go-server-sdk.v5/lduser"

func Handler(ld *lduser.LDClient) bool {
	return ld.BoolVariation("new-dashboard", lduser.NewUserBuilder("user-1").Build(), false)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flags := nodesOfKind(result.Nodes, basetypes.KindFlag)
	if len(flags) == 0 {
		t.Fatal("expected KindFlag node")
	}

	found := false
	for _, n := range flags {
		if n.Name == "new-dashboard" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected flag name 'new-dashboard'")
	}

	toggles := edgesOfKind(result.Edges, basetypes.EdgeTogglesFlag)
	if len(toggles) == 0 {
		t.Fatal("expected EdgeTogglesFlag edge")
	}
}

func TestGoFlags_GrowthBookCheck(t *testing.T) {
	src := []byte(`package foo

import "github.com/growthbook/growthbook-go"

func Handler(gb *growthbook.GrowthBook) bool {
	return gb.IsOn("dark-mode")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flags := nodesOfKind(result.Nodes, basetypes.KindFlag)
	if len(flags) == 0 {
		t.Fatal("expected KindFlag node")
	}

	found := false
	for _, n := range flags {
		if n.Name == "dark-mode" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected flag name 'dark-mode'")
	}
}

func TestGoFlags_NoFlagIgnored(t *testing.T) {
	src := []byte(`package foo

func Process(data []byte) {
	fmt.Println("hello")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flags := nodesOfKind(result.Nodes, basetypes.KindFlag)
	if len(flags) > 0 {
		t.Errorf("expected no KindFlag nodes, got %d", len(flags))
	}
}

func TestGoFlags_FlagMeta(t *testing.T) {
	src := []byte(`package foo

import "gopkg.in/launchdarkly/go-server-sdk.v5/lduser"

func Handler(ld *lduser.LDClient) bool {
	return ld.BoolVariation("test-flag", lduser.NewUserBuilder("user-1").Build(), false)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flags := nodesOfKind(result.Nodes, basetypes.KindFlag)
	if len(flags) == 0 {
		t.Fatal("expected KindFlag node")
	}

	if flags[0].Meta == nil {
		t.Fatal("expected Meta on KindFlag node")
	}
	if provider, ok := flags[0].Meta[basetypes.MetaProvider].(string); !ok || provider != "launchdarkly" {
		t.Errorf("expected provider 'launchdarkly', got %v", flags[0].Meta[basetypes.MetaProvider])
	}
}

func TestGoFlags_TogglesFlagEdgeMeta(t *testing.T) {
	src := []byte(`package foo

import "gopkg.in/launchdarkly/go-server-sdk.v5/lduser"

func Handler(ld *lduser.LDClient) bool {
	return ld.BoolVariation("test-flag", lduser.NewUserBuilder("user-1").Build(), false)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	toggles := edgesOfKind(result.Edges, basetypes.EdgeTogglesFlag)
	if len(toggles) == 0 {
		t.Fatal("expected EdgeTogglesFlag edge")
	}

	if toggles[0].Meta == nil {
		t.Fatal("expected Meta on EdgeTogglesFlag edge")
	}
	if method, ok := toggles[0].Meta[basetypes.MetaMethod].(string); !ok || method != "BoolVariation" {
		t.Errorf("expected method 'BoolVariation', got %v", toggles[0].Meta[basetypes.MetaMethod])
	}
}

func TestGoFlags_FlagNodeID(t *testing.T) {
	result := goFlagNodeID("launchdarkly", "new-dashboard", nil)
	expected := basetypes.ToNode{NodeKind: basetypes.KindFlag, Language: "launchdarkly", Name: "new-dashboard", IsResolved: true}.ToNodeID()
	if result != expected {
		t.Errorf("goFlagNodeID('launchdarkly', 'new-dashboard') = %q, want %q", result, expected)
	}
}
