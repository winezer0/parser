package golang

// qGoAll is a single tree-sitter query containing all patterns required by the Go extractor.
// Only one tree traversal per file is required, replacing each Extract call in the previous design
// Up to 20+ RunQuery calls (requiring recompiling the query and running a standalone cursor each time).
// Capture names are disjoint across schemas, so dispatch in Extract can branch by the set name.
const qGoAll = `
[
  (package_clause (package_identifier) @pkg.name)

  (function_declaration
    name: (identifier) @func.name
    parameters: (parameter_list) @func.params
    result: (_)? @func.result) @func.def

  (method_declaration
    receiver: (parameter_list) @method.receiver
    name: (field_identifier) @method.name
    parameters: (parameter_list) @method.params
    result: (_)? @method.result) @method.def

  (type_declaration
    (type_spec
      name: (type_identifier) @typedef.name
      type: (_) @typedef.body)) @typedef.def

  (type_declaration
    (type_alias
      name: (type_identifier) @alias.name
      type: (_) @alias.type)) @alias.def

  (import_spec
    name: (package_identifier)? @import.alias
    path: (interpreted_string_literal) @import.path) @import.spec

  (call_expression
    function: (identifier) @call.name) @call.expr

  (call_expression
    function: (parenthesized_expression) @callwrap.function) @callwrap.expr

  (call_expression
    function: (selector_expression
      operand: (_) @callm.receiver
      field: (field_identifier) @callm.method)) @callm.expr

  (var_spec
    name: (identifier) @var.name
    type: (_)? @var.type
    value: (expression_list (_)? @var.value)?) @var.def

  (const_declaration
    (const_spec
      name: (identifier) @const.name)) @const.def

  (short_var_declaration
    left: (expression_list (identifier) @svar.name)
    right: (expression_list (_) @svar.value)) @svar.def

  (composite_literal
    type: (type_identifier) @comp.type) @comp.expr

  (composite_literal
    type: (qualified_type
      package: (package_identifier) @compq.pkg
      name: (type_identifier) @compq.type)) @compq.expr

  (field_declaration
    type: (type_identifier) @ftype.name) @ftype.decl

  (const_spec
    type: (type_identifier) @ctype.name) @ctype.decl

  (var_spec
    type: (type_identifier) @vtype.name) @vtype.decl

  (parameter_declaration
    type: (type_identifier) @ptype.name) @ptype.decl

  (type_assertion_expression
    type: (type_identifier) @assert.name) @assert.decl

  (type_assertion_expression
    type: (qualified_type
      package: (package_identifier) @assertq.pkg
      name: (type_identifier) @assertq.name)) @assertq.decl

  (argument_list
    (selector_expression
      operand: (_) @selarg.receiver
      field: (field_identifier) @selarg.field)) @selarg.list

  (short_var_declaration
    right: (expression_list
      (selector_expression
        operand: (_) @localread.receiver
        field: (field_identifier) @localread.field) @localread.expr))

  (argument_list
    (identifier) @identarg.name) @identarg.list

  (keyed_element
    (literal_element (identifier) @fieldval.key)
    (literal_element (identifier) @fieldval.value)) @fieldval.elem

  (keyed_element
    (literal_element (identifier) @fieldstr.key)
    (literal_element (interpreted_string_literal) @fieldstr.val)) @fieldstr.elem

  (keyed_element
    (literal_element (identifier) @fieldsel.key)
    (literal_element
      (selector_expression
        operand: (_) @fieldsel.receiver
        field: (field_identifier) @fieldsel.method))) @fieldsel.elem

  (assignment_statement
    left: (expression_list
      (selector_expression
        operand: (_) @assign.receiver
        field: (field_identifier) @assign.field))) @assign.def

  (inc_statement
    (selector_expression
      operand: (_) @incsel.receiver
      field: (field_identifier) @incsel.field)) @incsel.def

  (dec_statement
    (selector_expression
      operand: (_) @decsel.receiver
      field: (field_identifier) @decsel.field)) @decsel.def

  (return_statement
    (expression_list
      (selector_expression
        operand: (_) @retsel.receiver
        field: (field_identifier) @retsel.field)) @retsel.list)

  (return_statement
    (expression_list
      (identifier) @retident.name) @retident.list)
]
`
