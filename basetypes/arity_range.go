package basetypes

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ArityRange describes the inclusive minimum and maximum number of arguments.
type ArityRange struct {
	Min int
	Max *int
}

// ExactArity creates an arity range containing one exact non-negative count.
func ExactArity(count int) ArityRange {
	if count < 0 {
		panic(fmt.Sprintf("arity count must be non-negative: %d", count))
	}
	return ArityRange{Min: count, Max: intPtr(count)}
}

// ArityPtr returns a pointer to an arity range value.
func ArityPtr(value ArityRange) *ArityRange {
	return &value
}

// NewArityRange validates and creates an arity range.
func NewArityRange(min int, max *int) (ArityRange, error) {
	if min < 0 {
		return ArityRange{}, fmt.Errorf("arity minimum must be non-negative: %d", min)
	}
	if max != nil && (*max < min || *max < 0) {
		return ArityRange{}, fmt.Errorf("invalid arity range %d..%d", min, *max)
	}
	return ArityRange{Min: min, Max: cloneInt(max)}, nil
}

// ParseArityRange parses N, Min..Max, or Min..* notation.
func ParseArityRange(raw string) (ArityRange, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ArityRange{}, fmt.Errorf("arity is empty")
	}
	if !strings.Contains(raw, "..") {
		count, err := parseNonNegativeInt(raw)
		if err != nil {
			return ArityRange{}, err
		}
		return ExactArity(count), nil
	}
	if strings.Count(raw, "..") != 1 {
		return ArityRange{}, fmt.Errorf("invalid arity range: %q", raw)
	}
	parts := strings.SplitN(raw, "..", 2)
	min, err := parseNonNegativeInt(parts[0])
	if err != nil {
		return ArityRange{}, err
	}
	if parts[1] == "*" {
		return NewArityRange(min, nil)
	}
	max, err := parseNonNegativeInt(parts[1])
	if err != nil {
		return ArityRange{}, err
	}
	return NewArityRange(min, &max)
}

// String returns the canonical compact range notation.
func (r ArityRange) String() string {
	if r.Max != nil && *r.Max == r.Min {
		return strconv.Itoa(r.Min)
	}
	if r.Max == nil {
		return fmt.Sprintf("%d..*", r.Min)
	}
	return fmt.Sprintf("%d..%d", r.Min, *r.Max)
}

// Contains reports whether an exact count is inside the range.
func (r ArityRange) Contains(count int) bool {
	return count >= r.Min && (r.Max == nil || count <= *r.Max)
}

// Intersects reports whether two ranges share at least one count.
func (r ArityRange) Intersects(other ArityRange) bool {
	min := r.Min
	if other.Min > min {
		min = other.Min
	}
	if r.Max != nil && min > *r.Max {
		return false
	}
	if other.Max != nil && min > *other.Max {
		return false
	}
	return true
}

// IsExact reports whether the range contains exactly one count.
func (r ArityRange) IsExact() bool {
	return r.Max != nil && *r.Max == r.Min
}

// MarshalJSON encodes an arity range using the canonical compact notation.
func (r ArityRange) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

// UnmarshalJSON decodes an arity range from the canonical compact notation.
func (r *ArityRange) UnmarshalJSON(data []byte) error {
	if r == nil {
		return fmt.Errorf("cannot decode arity into nil receiver")
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	parsed, err := ParseArityRange(raw)
	if err != nil {
		return err
	}
	*r = parsed
	return nil
}

func parseNonNegativeInt(raw string) (int, error) {
	if raw == "" {
		return 0, fmt.Errorf("arity bound is empty")
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("invalid non-negative arity bound: %q", raw)
	}
	return value, nil
}

func intPtr(value int) *int {
	return &value
}

func cloneInt(value *int) *int {
	if value == nil {
		return nil
	}
	copyValue := *value
	return &copyValue
}
