package rust

import "testing"

// TestRustConstValueFormsPreserveLiteralEvidence checks supported literal forms.
func TestRustConstValueFormsPreserveLiteralEvidence(t *testing.T) {
	src := []byte(`const COUNT: i32 = 12;
const RATIO: f64 = 1.5;
const READY: bool = true;
const LABEL: &str = "ok";
const INITIAL: char = 'x';
const COMPUTED: i32 = COUNT + 1;`)
	result, err := NewRustExtractor().Extract("Constants.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, node := range result.Nodes {
		names[node.ID] = node.Name
	}
	values := map[string]string{}
	for _, value := range result.ConstValues {
		values[names[value.NodeID]] = value.Value
	}
	want := map[string]string{"COUNT": "12", "RATIO": "1.5", "READY": "true", "LABEL": `"ok"`, "INITIAL": "'x'"}
	for name, expected := range want {
		if values[name] != expected {
			t.Errorf("%s=%q, want %q", name, values[name], expected)
		}
	}
	if _, ok := values["COMPUTED"]; ok {
		t.Fatalf("computed value falsely confirmed: %v", values)
	}
}
