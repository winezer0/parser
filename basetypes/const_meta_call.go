package basetypes

// Call, parameter, and data-flow metadata keys.
const (
	MetaArgIndex = "arg_index" // One-based argument position; zero means unknown.
	MetaArgs     = "args"      // Argument list.
	MetaCallee   = "callee"    // Callee function name.
	MetaVariadic = "variadic"  // Variadic marker.

	// Data-flow and type-constraint metadata.
	MetaBound           = "bound"            // Type constraint bound, for example Java generics.
	MetaCapturedVar     = "captured_var"     // Name of a variable captured by a closure.
	MetaTypeParams      = "type_params"      // Type parameter list.
	MetaEnum            = "enum"             // Enum marker for TypeScript and others.
	MetaFunctionPointer = "function_pointer" // Function pointer marker in C.

	// Function and method modifiers.
	MetaFnValueName                = "fn_value_name"                // Function value name, for example a callback candidate.
	MetaCallableParameterCandidate = "callable_parameter_candidate" // Resolver ownership of parameter-derived callback context.
	MetaFunctionShape              = "function_shape"               // Function shape such as arrow or arrow_field.
	MetaPrototype                  = "prototype"                    // Function prototype marker, for example a C declaration.
	MetaAttribute                  = "attribute"                    // Attribute identifier, for example a dispatch attribute.
	MetaFrameworkAttribute         = "framework_attribute"          // Framework attribute name, for example in Rust.
	MetaDispatchAttribute          = "dispatch_attribute"           // Dispatch attribute name.
	MetaDispatchDecorator          = "dispatch_decorator"           // Dispatch decorator name.
	MetaMethods                    = "methods"                      // Interface method list.
	MetaArgTypes                   = "arg_types"                    // Best-effort call argument type hints.
	MetaCallVariadicExpanded       = "call_variadic_expanded"       // Actual Go trailing slice expansion, not a declared variadic parameter.

	// C++ specific parameter metadata.
	MetaCPPParamTypes         = "cpp_param_types"          // C++ parameter type signature.
	MetaCPPParamShapes        = "cpp_param_shapes"         // C++ parameter shape signature.
	MetaCPPSig                = "cpp_sig"                  // C++ function signature.
	MetaCPPVariadic           = "cpp_variadic"             // C++ variadic marker.
	MetaCPPReqParams          = "cpp_req_params"           // Number of required C++ parameters.
	MetaCPPCallableIdentity   = "cpp_callable_identity"    // Strict supported C++ redeclaration shape.
	MetaCPPDefinition         = "cpp_definition"           // Whether the callable has a source body.
	MetaCPPOutOfLine          = "cpp_out_of_line"          // Explicit qualified out-of-class definition.
	MetaCPPNominalTypes       = "cpp_nominal_types"        // Namespace class names referenced by the callable identity.
	MetaCPPNominalTypesProven = "cpp_nominal_types_proven" // All nominal names have local, unconditional declarations.

	// Dynamic access metadata.
	MetaDynKey   = "dyn_key"   // Dynamic key.
	MetaDynShape = "dyn_shape" // Dynamic shape.
)
