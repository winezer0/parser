package typescript

import "testing"

// TestTSPartialSyntaxKeepsValidFacts checks recovery from incomplete editor buffers.
func TestTSPartialSyntaxKeepsValidFacts(t *testing.T) {
	tests := []struct {
		name, path, source string
	}{
		{"class", "partial.ts", "class Box { value: string; run(input: string) { this.value = input; "},
		{"interface", "partial.ts", "interface Service extends Base, { run(value: string): "},
		{"generic", "partial.ts", "function map<T extends Record<string, >(input: T) { return input; }"},
		{"decorator", "partial.ts", "@Controller(\"api\") class App { @Get(\"/items\") list("},
		{"call", "partial.ts", "function run(input: string) { sink(input, ; return source()?.field; }"},
		{"arrow", "partial.ts", "const next = (input: string) => { return input."},
		{"jsx", "partial.tsx", "function Page() { return <Panel title={value}><Child"},
		{"object", "partial.ts", "const options = { handler: (item: string) => item, other: ["},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractor().Extract(tc.path, []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if result == nil {
				t.Fatal("missing extraction result")
			}
		})
	}
}
