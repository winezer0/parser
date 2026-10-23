package typescript

// tsQAll is a single tree-sitter query containing all patterns needed by the TypeScript extractor
const tsQAll = `
[
  (function_declaration
    name: (identifier) @func.name
    type_parameters: (_)? @func.type_params) @func.def

  (generator_function_declaration
    name: (identifier) @func.name) @func.def

  (lexical_declaration
    (variable_declarator
      name: (identifier) @arrow.name
      value: (arrow_function) @arrow.body)) @arrow.def

  (pair
    key: (property_identifier) @objfn.name
    value: (arrow_function) @objfn.body) @objfn.def

  (class_declaration
    name: (type_identifier) @class.name
    type_parameters: (_)? @class.type_params) @class.def

  (interface_declaration
    name: (type_identifier) @iface.name
    type_parameters: (_)? @iface.type_params) @iface.def

  (type_alias_declaration
    name: (type_identifier) @type.name
    type_parameters: (_)? @type.type_params) @type.def

  (enum_declaration
    name: (identifier) @enum.name) @enum.def

  (import_statement
    source: (string) @import.path) @import.def

  (export_statement
    source: (string) @reexport.path) @reexport.def

  (call_expression
    function: (import)
    arguments: (arguments (_) @dynamic_import.path)) @dynamic_import.def

  (call_expression
    function: (identifier) @call.name) @call.expr

  (call_expression
    function: (member_expression
      object: (_) @callm.receiver
      property: (property_identifier) @callm.method)) @callm.expr

  (call_expression
    function: (subscript_expression
      object: (_) @callx.receiver
      index: (_) @callx.key)) @callx.expr

  (lexical_declaration
    (variable_declarator
      name: (identifier) @tvar.name
      type: (type_annotation (_) @tvar.type))) @tvar.def

  (lexical_declaration
    (variable_declarator
      name: (identifier) @var.name)) @var.def

  (method_definition
    name: [(property_identifier) (computed_property_name)] @method.name
    type_parameters: (_)? @method.type_params) @method.def

  (public_field_definition
    name: (property_identifier) @prop.name) @prop.def

  (public_field_definition
    name: (computed_property_name
      (string (string_fragment) @prop.name))) @prop.def

  (new_expression
    (identifier) @new.name) @new.expr

  (index_signature (identifier) @idx.name) @idx.def

  (required_parameter (accessibility_modifier) (identifier) @param_prop.name) @param_prop.def
  (required_parameter "readonly" (identifier) @param_prop.name) @param_prop.def
  (optional_parameter (accessibility_modifier) (identifier) @param_prop.name) @param_prop.def
  (optional_parameter "readonly" (identifier) @param_prop.name) @param_prop.def

  (interface_body (property_signature (property_identifier) @iface_field.name) @iface_field.def)
]
`
