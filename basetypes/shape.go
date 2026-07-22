package basetypes

// Shape describes the externally visible field-level structure of a type.
// The parser layer builds this structure while walking type definitions and
// stores it in the type node's Meta[MetaShape].
// Downstream consumers such as contract validation can read it directly from graph nodes
// without reparsing the source code.
type Shape struct {
	// Kind is the syntax form used to define the type, such as "struct" (Go),
	// "interface" or "type" (TS), or "class" (Python/Java).
	Kind   string       `json:"kind"`
	Fields []ShapeField `json:"fields"`
}

// ShapeField describes a single field or property in a type.
type ShapeField struct {
	// Name is the declared field name, such as a Go struct field or a TS property name.
	Name string `json:"name"`
	// Type is the field type expression text, such as "string", "int64", "[]User", or "Profile".
	Type string `json:"type"`
	// JSONTag is the serialized name, such as a Go `json:"..."` tag,
	// Java `@JsonProperty`, or proto `json_name`.
	JSONTag string `json:"json_tag,omitempty"`
	// Required is true when the field must appear in serialized output.
	Required bool `json:"required"`
	// Repeated is true when the field is a list, array, or slice type.
	Repeated bool `json:"repeated,omitempty"`
	// Comment is the inline documentation comment for the field, capped at 120 characters.
	Comment string `json:"comment,omitempty"`
}
