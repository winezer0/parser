package basetypes

// TypeNameAny is the fallback type name when a type constraint cannot be
// resolved precisely. It is used for `typed_as` edges on generic parameters
// across languages when no canonical constraint name can be extracted. Its
// meaning is aligned with Go's built-in `any` type (`interface{}` alias).
const TypeNameAny = "any"
