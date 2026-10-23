package javascript

// qJSAll is a single tree-sitter query containing all patterns required by the JavaScript extractor
const qJSAll = `
[
  (function_declaration
    name: (identifier) @func.name) @func.def

  (generator_function_declaration
    name: (identifier) @func.name) @func.def

  (lexical_declaration
    (variable_declarator
      name: (identifier) @arrow.name
      value: (arrow_function))) @arrow.def

  (class_declaration
    name: (identifier) @class.name) @class.def

  (pair
    key: (property_identifier) @objfn.name
    value: (arrow_function)) @objfn.def

  (method_definition
    name: [(property_identifier) (private_property_identifier) (computed_property_name)] @method.name) @method.def

  (field_definition
    property: (property_identifier) @classarrow.name
    value: (arrow_function)) @classarrow.def

  (field_definition
    property: (property_identifier) @field.name) @field.def

  (call_expression
    arguments: (arguments
      (arrow_function) @anon_arrow.def))

  (pair
    key: (property_identifier) @anon_arrow_pair.key
    value: (arrow_function)) @anon_arrow_pair.def

  (pair
    key: (property_identifier) @objmethod.name
    value: (function_expression)) @objmethod.def

  (import_statement
    source: (string (string_fragment) @import.path)) @import.def

  (export_statement
    source: (string (string_fragment) @reexport.path)) @reexport.def

  (call_expression
    function: (import)
    arguments: (arguments (_) @dynamic_import.path)) @dynamic_import.def

  (call_expression
    function: (identifier) @req.name
    arguments: (arguments (string (string_fragment) @req.path))) @req.def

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
      name: (identifier) @var.name)) @var.def

  (variable_declaration
    (variable_declarator
      name: (identifier) @varDecl.name)) @varDecl.def

  (new_expression
    (identifier) @new.name) @new.expr
]
`
