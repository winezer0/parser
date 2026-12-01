package basetypes

import "strings"

// canonicalIDFieldCapacity covers the five positional and thirteen optional identity fields.
const canonicalIDFieldCapacity = 18

type canonicalIDField struct{ key, value string }

// canonicalIDFields keeps the encoder and validator on one ordered field schema.
type canonicalIDFields struct {
	prefix string
	values [canonicalIDFieldCapacity]canonicalIDField
	count  int
}

// add records one canonical field without heap allocation or shared mutable state.
func (f *canonicalIDFields) add(key, value string) {
	f.values[f.count] = canonicalIDField{key: key, value: value}
	f.count++
}

// canonicalIDMatcher consumes canonical chunks without constructing an output string.
type canonicalIDMatcher struct {
	remaining string
	mismatch  bool
}

// appendString compares the next canonical chunk in place.
func (w *canonicalIDMatcher) appendString(value string) {
	if w.mismatch {
		return
	}
	remaining, ok := strings.CutPrefix(w.remaining, value)
	if !ok {
		w.mismatch = true
		return
	}
	w.remaining = remaining
}

// appendByte compares the next canonical delimiter.
func (w *canonicalIDMatcher) appendByte(value byte) {
	if w.mismatch {
		return
	}
	if len(w.remaining) == 0 || w.remaining[0] != value {
		w.mismatch = true
		return
	}
	w.remaining = w.remaining[1:]
}

// matchesCanonicalID applies the shared schema without allocating a complete encoded ID.
func (t ToNode) matchesCanonicalID(id string) bool {
	var fields canonicalIDFields
	t.canonicalFields(&fields)
	w := canonicalIDMatcher{remaining: id}
	w.appendString(fields.prefix)
	for _, field := range fields.values[:fields.count] {
		w.appendString("::[")
		if field.key != "" {
			w.appendString(field.key)
			w.appendByte(':')
		}
		w.appendString(encodeField(field.value))
		w.appendByte(']')
	}
	return !w.mismatch && w.remaining == ""
}
