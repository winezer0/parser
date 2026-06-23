package cpp

// qCppAll 是单个 tree-sitter 查询，包含 C++ 提取器需要的所有模式
const qCppAll = `
[
  (namespace_definition
    name: (namespace_identifier) @ns.name) @ns.def

  (class_specifier
    name: (type_identifier) @class.name) @class.def

  (struct_specifier
    name: (type_identifier) @struct.name) @struct.def

  (enum_specifier
    name: (type_identifier) @enum.name) @enum.def

  (function_definition
    declarator: (function_declarator
      declarator: (identifier) @func.name)) @func.def

  (function_definition
    declarator: (function_declarator
      declarator: (qualified_identifier
        name: (identifier) @qfunc.name))) @qfunc.def

  (preproc_include
    path: (_) @include.path) @include.def

  (preproc_def
    name: (identifier) @macro.name) @macro.def

  (preproc_function_def
    name: (identifier) @macrofn.name) @macrofn.def

  (call_expression
    function: (identifier) @call.name) @call.expr

  (call_expression
    function: (qualified_identifier
      name: (identifier) @callq.method)) @callq.expr

  (call_expression
    function: (field_expression
      field: (field_identifier) @callm.method)) @callm.expr

  (new_expression
    type: (type_identifier) @new.type) @new.expr

  (using_declaration
    (identifier) @using_ns.name) @using_ns.def

  (function_definition
    declarator: (function_declarator
      declarator: (operator_name) @op.name)) @op.def

  (function_definition
    declarator: (function_declarator
      declarator: (qualified_identifier
        name: (operator_name) @op.name))) @op.def
]
`

// qCppDataflow 是数据流分析查询，在函数体范围内匹配数据流相关节点
const qCppDataflow = `
[
  (declaration) @flow.decl
  (assignment_expression) @flow.assign
  (call_expression) @flow.call
  (field_expression) @flow.field
  (return_statement) @flow.ret
  (update_expression) @flow.update
]
`
