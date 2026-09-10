package basetypes

// Reference context constants.
// They identify the semantic scenario in which a symbol is referenced and stay aligned with the graphify module REFERENCE_CONTEXTS definition.
// They support filtering reference scenarios such as parameter, return value, field, and call usage.
const (
	// RefContextParameterType marks a symbol used as a function parameter type.
	RefContextParameterType = "parameter_type"
	// RefContextReturnType marks a symbol used as a function return type.
	RefContextReturnType = "return_type"
	// RefContextField marks a symbol used as a struct or class member field.
	RefContextField = "field"
	// RefContextValue marks a symbol used as a regular variable or literal value.
	RefContextValue = "value"
	// RefContextType marks a symbol used as a generic type reference.
	RefContextType = "type"
	// RefContextAttribute marks a symbol used as an attribute or member property.
	RefContextAttribute = "attribute"
	// RefContextGenericArg marks a symbol used as a generic argument.
	RefContextGenericArg = "generic_arg"
	// RefContextCall marks a symbol that is invoked directly in a function or method call.
	RefContextCall = "call"
	// RefContextCallback marks a function referenced as a value to be invoked
	// later — registered as a callback / handler rather than called directly.
	RefContextCallback = "callback"
	// RefContextTemplate marks a reference that originates from a markup
	// template render site (`<Child />` in a Vue/Svelte/Astro component) rather
	// than from code. find_usages can then separate "rendered here" usages from
	// code-level references and show each positioned render location.
	RefContextTemplate = "template"
)

// RefContextOf determines the symbol reference context type for an edge.
// Priority rules:
// 1. Prefer edge metadata Meta[MetaRefContext]; language parsers can pre-mark special cases such as generic arguments.
// 2. If no manual mark exists, infer the reference scenario from the edge kind and source node kind.
// 3. Return an empty string when the edge has no matching reference context.
//
// Inference rules:
// - Return-value relation -> function return type
// - Type-binding relation: parameter node -> parameter type, field node -> member field, variable/constant/local -> regular value, others -> generic type
// - Annotation relation -> attribute or annotation
// - Read/write relation -> regular value reference
// - Reference, implementation, inheritance, composition, alias, override -> type reference
// - Call, instantiation -> function or method call
func RefContextOf(e *Edge, fromKind NodeKind) string {
	// Return empty immediately when the edge is nil.
	if e == nil {
		return ""
	}

	// Prefer the parser-pre-marked reference context when present.
	if e.Meta != nil {
		if c, _ := e.Meta[MetaRefContext].(string); c != "" {
			return c
		}
		if isTemplate, _ := e.Meta[RefContextTemplate].(bool); isTemplate {
			return RefContextTemplate
		}
	}

	// Infer the reference context from the edge kind.
	switch e.Kind {
	case EdgeReturns:
		// Return-value relation: mark as function return type.
		return RefContextReturnType

	case EdgeTypedAs, EdgeTypeCandidate:
		// Type-binding relation: refine the scenario by source node kind.
		switch fromKind {
		case KindParam:
			// Source is a function parameter: parameter type.
			return RefContextParameterType
		case KindField:
			// Source is a struct field: member field.
			return RefContextField
		case KindVariable, KindConstant, KindLocal:
			// Source is a variable, constant, or local: regular value reference.
			return RefContextValue
		}
		// Other node kinds: generic type reference.
		return RefContextType

	case EdgeAnnotated:
		// Annotation or decorator relation: attribute reference.
		return RefContextAttribute

	case EdgeReads, EdgeWrites:
		// Read or write relation: regular value reference.
		return RefContextValue

	case EdgeReferences, EdgeImplements, EdgeExtends, EdgeComposes, EdgeAliases:
		// Reference, interface implementation, inheritance, composition, alias, or override: type reference.
		return RefContextType

	case EdgeCalls, EdgeInstantiates:
		// Function call or instantiation: call context.
		return RefContextCall
	}

	// No matching reference context.
	return ""
}
