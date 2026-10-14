package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSNullishReturnPreservesBothCallSources checks alternative return providers.
func TestTSNullishReturnPreservesBothCallSources(t *testing.T) {
	expressions := []struct {
		name string
		expr string
		want bool
	}{
		{name: "nullish", expr: "first() ?? second()", want: true},
		{name: "or", expr: "first() || second()", want: true},
		{name: "and", expr: "first() && second()", want: true},
		{name: "addition", expr: "first() + second()", want: false},
	}
	tests := []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
		{name: "full_only", opts: func() pipeline.ExtractOptions {
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return opts
		}()},
	}
	for _, expression := range expressions {
		for _, tc := range tests {
			t.Run(expression.name+"/"+tc.name, func(t *testing.T) {
				src := []byte("function first(): string { return 'a'; }\nfunction second(): string { return 'b'; }\nfunction choose(): string { return " + expression.expr + "; }\n")
				result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("logical-return.ts", src, nil)
				if err != nil {
					t.Fatal(err)
				}
				found := map[string]bool{"first": false, "second": false}
				for _, edge := range result.Edges {
					if edge == nil || edge.Kind != basetypes.EdgeReturnsTo || edge.Line != 3 {
						continue
					}
					from := basetypes.ToNodeFromID(edge.From)
					to := basetypes.ToNodeFromID(edge.To)
					if to.Name == "choose" {
						if _, ok := found[from.Name]; ok {
							found[from.Name] = true
						}
					}
				}
				for name, ok := range found {
					if ok != expression.want {
						t.Errorf("returns_to from %s to choose = %v, want %v", name, ok, expression.want)
					}
				}
			})
		}
	}
}

// TestTSSequenceReturnUsesFinalValue rejects discarded call results.
func TestTSSequenceReturnUsesFinalValue(t *testing.T) {
	src := []byte("function first(): string { return 'a'; }\nfunction second(): string { return 'b'; }\nfunction choose(): string { return (first(), second()); }")
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("sequence-return.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			found := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Line == 3 && basetypes.ToNodeFromID(edge.To).Name == "choose" && (edge.Kind == basetypes.EdgeReturnsTo || edge.Kind == basetypes.EdgeValueFlow) {
					found[basetypes.ToNodeFromID(edge.From).Name+":"+string(edge.Kind)]++
				}
			}
			if found["second:returns_to"] != 1 || len(found) != 1 {
				t.Fatalf("sequence return sources=%v, want only second:returns_to", found)
			}
		})
	}
}

// TestTSSequenceInitializerUsesFinalCall checks local call-result identity.
func TestTSSequenceInitializerUsesFinalCall(t *testing.T) {
	src := []byte("function first() { return 1; }\nfunction second() { return 2; }\nfunction run() { const selected = (first(), second()); return selected; }")
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("sequence-initializer.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			from := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReturnsTo && edge.Line == 3 && basetypes.ToNodeFromID(edge.To).Name == "selected" {
					from[basetypes.ToNodeFromID(edge.From).Name]++
				}
			}
			if from["second"] != 1 || len(from) != 1 {
				t.Fatalf("sequence initializer call results=%v, want only second", from)
			}
		})
	}
}

// TestTSNullishReturnPreservesParameterSource checks a non-call alternative.
func TestTSNullishReturnPreservesParameterSource(t *testing.T) {
	src := []byte("function fallback(): string { return 'b'; }\nfunction choose(input: string | null): string { return input ?? fallback(); }\n")
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewTypeScriptExtractorWithOptions(options).Extract("mixed-return.ts", src, nil)
		if err != nil {
			t.Fatal(err)
		}
		foundParam, foundCall := false, false
		for _, edge := range result.Edges {
			if edge == nil || edge.Line != 2 || basetypes.ToNodeFromID(edge.To).Name != "choose" {
				continue
			}
			from := basetypes.ToNodeFromID(edge.From)
			foundParam = foundParam || edge.Kind == basetypes.EdgeValueFlow && from.Name == "input"
			foundCall = foundCall || edge.Kind == basetypes.EdgeReturnsTo && from.Name == "fallback"
		}
		if !foundParam || !foundCall {
			t.Fatalf("mixed return sources: param=%v call=%v", foundParam, foundCall)
		}
	}
}

// TestTSWrappedMixedReturnKeepsAlternatives checks wrappers around selectable values.
func TestTSWrappedMixedReturnKeepsAlternatives(t *testing.T) {
	expressions := []struct {
		name, expr, prefix string
	}{
		{"grouped", "(input ?? fallback())", "function"},
		{"asserted", "(input ?? fallback()) as string", "function"},
		{"non_null", "(input ?? fallback())!", "function"},
		{"satisfies", "(input ?? fallback()) satisfies string", "function"},
		{"ternary", "flag ? input : fallback()", "function"},
		{"grouped_ternary", "(flag ? input : fallback())", "function"},
		{"awaited", "await (input ?? fallback())", "async function"},
	}
	options := []struct {
		name  string
		value pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", func() pipeline.ExtractOptions {
			value := pipeline.FullValueFlowOptions()
			value.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return value
		}()},
	}
	for _, expression := range expressions {
		for _, option := range options {
			t.Run(expression.name+"/"+option.name, func(t *testing.T) {
				src := []byte("function fallback(): string { return 'b'; }\n" + expression.prefix + " choose(flag: boolean, input: string | null) { return " + expression.expr + "; }\n")
				result, err := NewTypeScriptExtractorWithOptions(option.value).Extract("wrapped-return.ts", src, nil)
				if err != nil {
					t.Fatal(err)
				}
				found := map[string]bool{"input:value_flow": false, "fallback:returns_to": false}
				var seen []string
				for _, edge := range result.Edges {
					if edge == nil || edge.Line != 2 || basetypes.ToNodeFromID(edge.To).Name != "choose" {
						continue
					}
					from := basetypes.ToNodeFromID(edge.From).Name
					key := from + ":" + string(edge.Kind)
					seen = append(seen, key)
					if _, ok := found[key]; ok {
						found[key] = true
					}
				}
				for key, ok := range found {
					if !ok {
						t.Errorf("missing return source %s; seen=%v", key, seen)
					}
				}
			})
		}
	}
}
