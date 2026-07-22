package csharp

// qCSharpAll is a single tree-sitter query that contains all patterns required by the C# extractor
const qCSharpAll = `
[
  (namespace_declaration
    name: (_) @ns.name) @ns.def

  (class_declaration
    name: (identifier) @class.name
    type_parameters: (_)? @class.type_params) @class.def

  (interface_declaration
    name: (identifier) @iface.name
    type_parameters: (_)? @iface.type_params) @iface.def

  (struct_declaration
    name: (identifier) @struct.name
    type_parameters: (_)? @struct.type_params) @struct.def

  (record_declaration
    name: (identifier) @record.name
    type_parameters: (_)? @record.type_params) @record.def

  (enum_declaration
    name: (identifier) @enum.name) @enum.def

  (anonymous_object_creation_expression) @anon.def

  (method_declaration
    name: (identifier) @method.name
    type_parameters: (_)? @method.type_params) @method.def

  (constructor_declaration
    name: (identifier) @ctor.name) @ctor.def

  (field_declaration
    (variable_declaration
      (variable_declarator
        name: (identifier) @field.name))) @field.def

  (property_declaration
    name: (identifier) @prop.name) @prop.def

  (using_directive (_) @using.path) @using.def

  (invocation_expression) @call.expr

  (local_declaration_statement
    (variable_declaration
      type: (_) @lvar.type
      (variable_declarator
        (identifier) @lvar.name))) @lvar.def

  (event_field_declaration
    (variable_declaration
      (variable_declarator
        name: (identifier) @event.name))) @event.def

  (event_declaration
    name: (identifier) @event.name) @event.def

  (indexer_declaration
    type: (_) @indexer.type
    parameters: (bracketed_parameter_list) @indexer.params) @indexer.def
]
`

// qCSharpDataflow is a data flow analysis query that matches data flow related nodes within the scope of the function body.
const qCSharpDataflow = `
[
  (local_declaration_statement) @flow.decl
  (assignment_expression) @flow.assign
  (invocation_expression) @flow.call
  (return_statement) @flow.ret
  (member_access_expression) @flow.field
]
`
