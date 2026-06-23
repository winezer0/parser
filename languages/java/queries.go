package java

// qJavaAll 是单个 tree-sitter 查询，包含 Java 提取器需要的所有模式
const qJavaAll = `
[
  (class_declaration
    name: (identifier) @class.name
    type_parameters: (_)? @class.type_params) @class.def

  (interface_declaration
    name: (identifier) @iface.name
    type_parameters: (_)? @iface.type_params) @iface.def

  (annotation_type_declaration
    name: (identifier) @iface.name) @iface.def

  (enum_declaration
    name: (identifier) @enum.name) @enum.def

  (object_creation_expression
    (class_body)) @anon.def

  (method_declaration
    name: (identifier) @method.name
    type_parameters: (_)? @method.type_params) @method.def

  (constructor_declaration
    name: (identifier) @ctor.name
    type_parameters: (_)? @ctor.type_params) @ctor.def

  (enum_constant
    name: (identifier) @enum_member.name) @enum_member.def

  (field_declaration
    type: (_) @fvar.type
    declarator: (variable_declarator
      name: (identifier) @fvar.name)) @fvar.def

  (local_variable_declaration
    type: (_) @lvar.type
    declarator: (variable_declarator
      name: (identifier) @lvar.name)) @lvar.def

  (import_declaration
    (scoped_identifier) @import.path) @import.def

  (method_invocation
    name: (identifier) @call.name) @call.expr

  (method_invocation
    object: (_) @callm.receiver
    name: (identifier) @callm.method) @callm.expr

  (field_access
    object: (_) @fa.object
    field: (identifier) @fa.field) @fa.expr
]
`
