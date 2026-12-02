package basetypes

import (
	"bytes"
	"encoding/json"
	"math"
	"reflect"
	"testing"
)

// TestCallSourceSpanRoundTrip preserves exact coordinates in native and persisted representations.
func TestCallSourceSpanRoundTrip(t *testing.T) {
	for _, span := range []SyntaxFact{
		{Type: "call_expression", StartByte: 0, EndByte: 4, StartLine: 1, StartCol: 1, EndLine: 1, EndCol: 5},
		{Type: "invocation_expression", StartByte: 10, EndByte: 25, StartLine: 2, StartCol: 5, EndLine: 3, EndCol: 2},
	} {
		encoded, ok := CallSourceSpanMetadata(span)
		if !ok || len(encoded) != 7 {
			t.Fatalf("valid span did not encode seven fields: %#v", encoded)
		}
		if _, exists := encoded["Text"]; exists {
			t.Fatal("production span metadata retained a Text field")
		}
		for _, representation := range []any{span, encoded} {
			meta := map[string]any{MetaCallSourceSpan: representation}
			wire, err := json.Marshal(meta)
			if err != nil {
				t.Fatal(err)
			}
			var persisted, numbered map[string]any
			if err := json.Unmarshal(wire, &persisted); err != nil {
				t.Fatal(err)
			}
			decoder := json.NewDecoder(bytes.NewReader(wire))
			decoder.UseNumber()
			if err := decoder.Decode(&numbered); err != nil {
				t.Fatal(err)
			}
			for _, input := range []map[string]any{meta, persisted, numbered} {
				got, valid := CallSourceSpanFromMeta(input)
				if !valid || got != span {
					t.Fatalf("span changed across representation: got=%#v valid=%t want=%#v", got, valid, span)
				}
			}
			after, err := json.Marshal(meta)
			if err != nil || !bytes.Equal(wire, after) {
				t.Fatal("span getter mutated its original metadata")
			}
		}
	}
}

// TestCallSourceSpanRejectsMalformedMetadata keeps unproven occurrence data outside normalization.
func TestCallSourceSpanRejectsMalformedMetadata(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(map[string]any)
	}{
		{"missing zero byte", func(value map[string]any) { delete(value, "StartByte") }},
		{"unknown field", func(value map[string]any) { value["Owner"] = "semantic" }},
		{"unknown field and text", func(value map[string]any) { value["Owner"], value["Text"] = "semantic", "" }},
		{"source text", func(value map[string]any) { value["Text"] = "run()" }},
		{"null text", func(value map[string]any) { value["Text"] = nil }},
		{"missing type", func(value map[string]any) { delete(value, "Type") }},
		{"type whitespace", func(value map[string]any) { value["Type"] = " call_expression" }},
		{"numeric type", func(value map[string]any) { value["Type"] = 1 }},
		{"null zero byte", func(value map[string]any) { value["StartByte"] = nil }},
		{"string number", func(value map[string]any) { value["StartLine"] = "1" }},
		{"boolean number", func(value map[string]any) { value["StartLine"] = true }},
		{"fraction", func(value map[string]any) { value["StartCol"] = 1.5 }},
		{"negative byte", func(value map[string]any) { value["StartByte"] = -1 }},
		{"overflow byte", func(value map[string]any) { value["EndByte"] = uint64(^uint32(0)) + 1 }},
		{"overflow line", func(value map[string]any) { value["EndLine"] = json.Number("18446744073709551616") }},
		{"nan", func(value map[string]any) { value["EndCol"] = math.NaN() }},
		{"infinity", func(value map[string]any) { value["EndCol"] = math.Inf(1) }},
		{"empty byte range", func(value map[string]any) { value["EndByte"] = 0 }},
		{"unknown line", func(value map[string]any) { value["StartLine"] = 0 }},
		{"reversed lines", func(value map[string]any) { value["StartLine"] = 2 }},
		{"unknown column", func(value map[string]any) { value["StartCol"] = 0 }},
		{"reversed columns", func(value map[string]any) { value["EndCol"] = 1 }},
		{"inconsistent byte and column", func(value map[string]any) { value["EndCol"] = 6 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			span := SyntaxFact{Type: "call_expression", StartByte: 0, EndByte: 4, StartLine: 1, StartCol: 1, EndLine: 1, EndCol: 5}
			value, ok := CallSourceSpanMetadata(span)
			if !ok {
				t.Fatal("invalid test fixture")
			}
			test.edit(value)
			if got, valid := CallSourceSpanFromMeta(map[string]any{MetaCallSourceSpan: value}); valid || got != (SyntaxFact{}) {
				t.Fatalf("malformed span was accepted: %#v", value)
			}
		})
	}
	for _, value := range []any{nil, "unresolved", SyntaxFact{}, SyntaxFact{Type: "call", Text: "run()"}} {
		if got, valid := CallSourceSpanFromMeta(map[string]any{MetaCallSourceSpan: value}); valid || got != (SyntaxFact{}) {
			t.Fatalf("invalid typed span was accepted: %#v", value)
		}
	}
	if value, ok := CallSourceSpanMetadata(SyntaxFact{}); ok || value != nil {
		t.Fatalf("invalid span encoded metadata: %#v", value)
	}
	if got, ok := CallSourceSpanFromMeta(nil); ok || !reflect.DeepEqual(got, SyntaxFact{}) {
		t.Fatalf("absent span was accepted: %#v", got)
	}
}
