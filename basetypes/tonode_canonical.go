package basetypes

import "strings"

// canonicalIDWriter either builds an identity or compares its canonical chunks in place.
type canonicalIDWriter struct {
	builder   strings.Builder
	remaining string
	comparing bool
	mismatch  bool
}

// appendString consumes the next canonical chunk without building a validation string.
func (w *canonicalIDWriter) appendString(value string) {
	if !w.comparing {
		w.builder.WriteString(value)
		return
	}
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

// appendByte consumes the next canonical delimiter.
func (w *canonicalIDWriter) appendByte(value byte) {
	if !w.comparing {
		w.builder.WriteByte(value)
		return
	}
	if w.mismatch {
		return
	}
	if len(w.remaining) == 0 || w.remaining[0] != value {
		w.mismatch = true
		return
	}
	w.remaining = w.remaining[1:]
}

// matchesCanonicalID applies the encoder's rules without allocating a complete encoded ID.
func (t ToNode) matchesCanonicalID(id string) bool {
	w := canonicalIDWriter{remaining: id, comparing: true}
	t.writeCanonicalID(&w)
	return !w.mismatch && w.remaining == ""
}
