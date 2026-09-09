package frameworks

import "testing"

func TestComponentRefName_PascalCase(t *testing.T) {
	if got := ComponentRefName("MyButton"); got != "MyButton" {
		t.Fatalf("expected MyButton, got %q", got)
	}
}

func TestComponentRefName_KebabCase(t *testing.T) {
	if got := ComponentRefName("my-button"); got != "MyButton" {
		t.Fatalf("expected MyButton, got %q", got)
	}
}

func TestComponentRefName_MultiHyphen(t *testing.T) {
	if got := ComponentRefName("my-custom-button"); got != "MyCustomButton" {
		t.Fatalf("expected MyCustomButton, got %q", got)
	}
}

func TestComponentRefName_Empty(t *testing.T) {
	if got := ComponentRefName(""); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestIsComponentTagName_PascalCase(t *testing.T) {
	if !isComponentTagName("MyComponent") {
		t.Error("expected true for PascalCase")
	}
}

func TestIsComponentTagName_KebabCase(t *testing.T) {
	if !isComponentTagName("my-component") {
		t.Error("expected true for kebab-case")
	}
}

func TestIsComponentTagName_HTML(t *testing.T) {
	if isComponentTagName("div") {
		t.Error("expected false for HTML element")
	}
}

func TestIsComponentTagName_SvelteSpecial(t *testing.T) {
	if isComponentTagName("svelte:self") {
		t.Error("expected false for svelte: special element")
	}
}

func TestIsComponentTagName_AstroSpecial(t *testing.T) {
	if isComponentTagName("astro:image") {
		t.Error("expected false for astro: special element")
	}
}
