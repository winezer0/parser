package basetypes

// Call, parameter, and data-flow metadata keys.
const (
	MetaArgIndex    = "arg_index"    // Argument index.
	MetaArgPosition = "arg_position" // Argument position.
	MetaArgs        = "args"         // Argument list.
	MetaCallee      = "callee"       // Callee function name.
	MetaHandler     = "handler"      // Handler function name, for example in framework routing.
	MetaVariadic    = "variadic"     // Variadic marker.

	// Data-flow and type-constraint metadata.
	MetaBound           = "bound"            // Type constraint bound, for example Java generics.
	MetaCapturedVar     = "captured_var"     // Name of a variable captured by a closure.
	MetaTypeParams      = "type_params"      // Type parameter list.
	MetaEnum            = "enum"             // Enum marker for TypeScript and others.
	MetaFunctionPointer = "function_pointer" // Function pointer marker in C.

	// Function and method modifiers.
	MetaFnValueName        = "fn_value_name"       // Function value name, for example a callback candidate.
	MetaFunctionShape      = "function_shape"      // Function shape such as arrow or arrow_field.
	MetaPrototype          = "prototype"           // Function prototype marker, for example a C declaration.
	MetaAttribute          = "attribute"           // Attribute identifier, for example a dispatch attribute.
	MetaFrameworkAttribute = "framework_attribute" // Framework attribute name, for example in Rust.
	MetaDispatchAttribute  = "dispatch_attribute"  // Dispatch attribute name.
	MetaDispatchDecorator  = "dispatch_decorator"  // Dispatch decorator name.
	MetaMethods            = "methods"             // Interface method list.

	// C++ specific parameter metadata.
	MetaCPPParamTypes  = "cpp_param_types"  // C++ parameter type signature.
	MetaCPPParamShapes = "cpp_param_shapes" // C++ parameter shape signature.
	MetaCPPSig         = "cpp_sig"          // C++ function signature.
	MetaCPPVariadic    = "cpp_variadic"     // C++ variadic marker.
	MetaCPPReqParams   = "cpp_req_params"   // Number of required C++ parameters.

	// Dynamic access metadata.
	MetaDynKey   = "dyn_key"   // Dynamic key.
	MetaDynShape = "dyn_shape" // Dynamic shape.
)
