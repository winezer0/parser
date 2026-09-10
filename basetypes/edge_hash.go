package basetypes

// Standard constants for the 64-bit FNV-1a hash algorithm.
// fnvPrime64 is the 64-bit FNV prime used in each multiplication step.
const fnvPrime64 = 1099511628211

// fnvOffset64 is the 64-bit FNV offset basis used as the initial hash seed.
const fnvOffset64 = 1469598103934665603

// EdgeHash is the hashed storage form of an edge logical identity.
// The original EdgeKey is composed of multiple strings plus an integer and costs
// about 72 bytes when used directly as a map key.
// Converting it to a 128-bit hash significantly reduces memory usage in edge
// index maps and auxiliary key lists, which helps lower steady-state memory cost.
// Two independent 64-bit unsigned integers are combined to form the 128-bit hash.
// At typical graph sizes, the collision probability is negligibly small.
// It can safely replace EdgeKey as the internal unique index key for deduplication
// and list exchange without changing higher-level logic.
type EdgeHash struct{ lo, hi uint64 }

// HashEdgeIdentity computes the full identity hash of an edge, including origin.
// It builds on the base logical key EdgeKey and mixes in the Origin field as an
// additional identity dimension.
// The implementation reuses the FNV hashing flow and treats Origin as a sixth field.
// A 0xff separator is preserved between fields to avoid ambiguous concatenation.
// This is intentionally different from HashEdgeKey:
// deduplication indexes still use the pure logical key without Origin so an existing
// edge can be upgraded in place when the parse source improves, while the identity
// hash includes Origin so source changes produce a different identity value.
func HashEdgeIdentity(k EdgeKey, origin string) EdgeHash {
	return EdgeHash{
		lo: mixOriginInto(fnv1aEdge(fnvOffset64, k, false), origin),
		hi: mixOriginInto(fnv1aEdge(0x9e3779b97f4a7c15, k, true), origin),
	}
}

// mixOriginInto mixes the Origin string into an existing FNV-1a hash value.
// It uses the same 0xff field-separator rule as EdgeKey fields so Origin becomes
// a native part of the identity hash rather than an ad hoc suffix.
func mixOriginInto(h uint64, origin string) uint64 {
	for i := 0; i < len(origin); i++ {
		h ^= uint64(origin[i])
		h *= fnvPrime64
	}
	h ^= 0xff
	h *= fnvPrime64
	return h
}

// fnv1aEdge aggregates all EdgeKey fields into a single 64-bit hash using FNV-1a.
// A 0xff separator is appended after each string field to avoid collisions such as
// "ab"+"c" and "a"+"bc" producing the same concatenated byte stream.
// reversed controls the traversal order of string fields:
// true uses reverse order and false uses forward order to construct two independent
// hash halves for the combined 128-bit result.
func fnv1aEdge(seed uint64, k EdgeKey, reversed bool) uint64 {
	h := seed
	mix := func(s string) {
		for i := 0; i < len(s); i++ {
			h ^= uint64(s[i])
			h *= fnvPrime64
		}
		h ^= 0xff
		h *= fnvPrime64
	}
	if reversed {
		mix(k.RelationIdentity)
		mix(k.Alias)
		mix(k.ArgCount)
		mix(k.FilePath)
		mix(string(k.Kind))
		mix(k.To)
		mix(k.From)
	} else {
		mix(k.From)
		mix(k.To)
		mix(string(k.Kind))
		mix(k.FilePath)
		mix(k.ArgCount)
		mix(k.Alias)
		mix(k.RelationIdentity)
	}
	h ^= uint64(k.Line)
	h *= fnvPrime64
	h ^= uint64(k.SourceCol)
	h *= fnvPrime64
	return h
}

// HashEdgeKey computes a unique 128-bit hash for the edge logical key.
// It uses two independent FNV-1a passes to produce the low and high 64-bit halves:
// different seeds and opposite field traversal orders make the two halves independent,
// so the pair behaves like a proper 128-bit hash rather than two copies of one hash.
func HashEdgeKey(k EdgeKey) EdgeHash {
	return EdgeHash{
		lo: fnv1aEdge(fnvOffset64, k, false),       // Low 64-bit hash.
		hi: fnv1aEdge(0x9e3779b97f4a7c15, k, true), // High 64-bit hash with reversed field order.
	}
}
