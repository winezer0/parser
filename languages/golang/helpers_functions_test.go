package golang

import (
	"context"
	"testing"

	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestIndexGoFunctionBodiesByStartLine(t *testing.T) {
	src := []byte("package main\nfunc first() {\n}\nfunc second() {\n}\n")
	parser := tsitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(golang.GetLanguage())
	tree, err := parser.ParseCtx(context.Background(), nil, src)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	bodies := indexGoFunctionBodies(tree.RootNode())
	if len(bodies) != 2 {
		t.Fatalf("indexed bodies = %d, want 2", len(bodies))
	}
	if got := bodies[2]; got == nil || got.Type() != "block" {
		t.Fatalf("first body = %#v, want block", got)
	}
	if got := bodies[4]; got == nil || got.Type() != "block" {
		t.Fatalf("second body = %#v, want block", got)
	}
}

func TestIndexGoFunctionBodiesNilRoot(t *testing.T) {
	if got := indexGoFunctionBodies(nil); len(got) != 0 {
		t.Fatalf("nil root index = %#v, want empty", got)
	}
}
