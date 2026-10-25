package rust

// qRustAll is a single tree-sitter query containing all patterns needed by the Rust extractor
const qRustAll = `
[
  (function_item
    name: (identifier) @func.name
    type_parameters: (_)? @func.type_params) @func.def

  (function_signature_item
    name: (identifier) @sig.name
    type_parameters: (_)? @sig.type_params) @sig.def

  (struct_item
    name: (type_identifier) @struct.name
    type_parameters: (_)? @struct.type_params) @struct.def

  (enum_item
    name: (type_identifier) @enum.name) @enum.def

  (trait_item
    name: (type_identifier) @trait.name
    type_parameters: (_)? @trait.type_params) @trait.def

  (enum_variant
    name: (identifier) @variant.name) @variant.def

  (field_declaration
    name: (field_identifier) @field.name) @field.def

  (const_item
    name: (identifier) @const.name) @const.def

  (static_item
    name: (identifier) @static.name) @static.def

  (use_declaration
    argument: (_) @use.path) @use.def

  (mod_item
    name: (identifier) @mod.name) @mod.def

  (let_declaration
    pattern: (identifier) @lvar.name
    type: (_)? @lvar.type
    value: (_)? @lvar.value) @lvar.def

  (call_expression
    function: (identifier) @call.name) @call.expr

  (call_expression
    function: (scoped_identifier
      name: (identifier) @callp.name)) @callp.expr

  (call_expression
    function: (field_expression
      value: (_) @callm.receiver
      field: (field_identifier) @callm.method)) @callm.expr

  (call_expression
    function: (generic_function)) @callg.expr

  (field_expression
    value: (_) @read.receiver
    field: (field_identifier) @read.field) @read.expr

  (assignment_expression
    left: (field_expression
      value: (_) @write.receiver
      field: (field_identifier) @write.field)) @write.expr

  (compound_assignment_expr
    left: (field_expression
      value: (_) @write.receiver
      field: (field_identifier) @write.field)) @write.expr

  (impl_item
    trait: (_) @impl.trait
    type: (_) @impl.type) @impl.def

  (impl_item
    type: (_) @impl.type) @impl.def

  (macro_invocation
    macro: (identifier) @tracing.name
    (token_tree) @tracing.args) @tracing.expr

  (index_expression) @index.expr

  (assignment_expression
    left: (index_expression) @index_write.expr)
]
`
