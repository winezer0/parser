package basetypes

import (
	"encoding/json"
	"testing"
)

func TestParseArityRange(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "exact", input: "2", want: "2"},
		{name: "normalized exact", input: "2..2", want: "2"},
		{name: "finite", input: "1..8", want: "1..8"},
		{name: "unbounded", input: "1..*", want: "1..*"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseArityRange(tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != tt.want {
				t.Fatalf("String() = %q, want %q", got.String(), tt.want)
			}
		})
	}
}

func TestParseArityRangeRejectsInvalidValues(t *testing.T) {
	for _, input := range []string{"", "-1", "1..", "..8", "*..8", "8..1", "1..2..3", "1.5"} {
		t.Run(input, func(t *testing.T) {
			if _, err := ParseArityRange(input); err == nil {
				t.Fatalf("ParseArityRange(%q) returned nil error", input)
			}
		})
	}
}

func TestArityRangeContains(t *testing.T) {
	ranges := []struct {
		name       string
		rangeValue ArityRange
		accepted   []int
		rejected   []int
	}{
		{name: "exact", rangeValue: ExactArity(2), accepted: []int{2}, rejected: []int{1, 3}},
		{name: "finite", rangeValue: mustArityRange(t, "1..8"), accepted: []int{1, 4, 8}, rejected: []int{0, 9}},
		{name: "unbounded", rangeValue: mustArityRange(t, "1..*"), accepted: []int{1, 100}, rejected: []int{0}},
	}
	for _, tt := range ranges {
		t.Run(tt.name, func(t *testing.T) {
			for _, count := range tt.accepted {
				if !tt.rangeValue.Contains(count) {
					t.Errorf("Contains(%d) = false", count)
				}
			}
			for _, count := range tt.rejected {
				if tt.rangeValue.Contains(count) {
					t.Errorf("Contains(%d) = true", count)
				}
			}
		})
	}
}

func TestArityRangeJSON(t *testing.T) {
	rangeValue := mustArityRange(t, "1..*")
	data, err := json.Marshal(rangeValue)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `"1..*"` {
		t.Fatalf("MarshalJSON = %s, want %q", data, `"1..*"`)
	}
	var decoded ArityRange
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != "1..*" {
		t.Fatalf("decoded String() = %q", decoded.String())
	}
}

func TestExactArityRejectsNegative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("ExactArity(-1) did not panic")
		}
	}()
	ExactArity(-1)
}

func mustArityRange(t *testing.T, input string) ArityRange {
	t.Helper()
	value, err := ParseArityRange(input)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
