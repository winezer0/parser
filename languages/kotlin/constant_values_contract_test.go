package kotlin

import "testing"

// TestKotlinPrimitiveConstValues persists every supported literal form.
func TestKotlinPrimitiveConstValues(t *testing.T) {
	const source = `object Constants {
 const val TEXT = "hello"
 const val NUMBER = 42
 const val DECIMAL = 1.5
 const val FLAG = true
 const val LETTER = 'a'
}`
	result, err := NewKotlinExtractor().Extract("Constants.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, node := range result.Nodes {
		if node != nil {
			names[node.ID] = node.Name
		}
	}
	got := map[string]string{}
	for _, value := range result.ConstValues {
		if value != nil {
			got[names[value.NodeID]] = value.Value
		}
	}
	want := map[string]string{"TEXT": "\"hello\"", "NUMBER": "42", "DECIMAL": "1.5", "FLAG": "true", "LETTER": "'a'"}
	if len(got) != len(want) {
		t.Fatalf("constant values = %#v", got)
	}
	for name, value := range want {
		if got[name] != value {
			t.Fatalf("%s = %q, want %q", name, got[name], value)
		}
	}
}
