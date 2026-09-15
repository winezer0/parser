package basetypes

// TypeNameAny is the canonical query-only unknown type name. Missing annotations
// and unbounded generics retain target-free slots; they never emit declaration edges
// to this name. Explicit language declarations such as Python's `Any` preserve
// their source spelling and remain distinct declaration evidence.
const TypeNameAny = "any"
