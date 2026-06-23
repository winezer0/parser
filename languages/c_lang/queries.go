package c_lang

// qCAll 是单个 tree-sitter 查询，包含 C 提取器需要的所有模式
const qCAll = `
[
  (function_definition
    declarator: (function_declarator
      declarator: (identifier) @func.name)) @func.def

  (function_definition
    declarator: (pointer_declarator
      (function_declarator
        declarator: (identifier) @func.name))) @func.def

  (function_definition
    declarator: (parenthesized_declarator
      (pointer_declarator
        (function_declarator
          declarator: (identifier) @func.name)))) @func.def

  (declaration
    declarator: (function_declarator
      declarator: (identifier) @proto.name)) @proto.def

  (struct_specifier
    name: (type_identifier) @struct.name
    body: (field_declaration_list) @struct.body) @struct.def

  (enum_specifier
    name: (type_identifier) @enum.name) @enum.def

  (type_definition
    declarator: (type_identifier) @typedef.name) @typedef.def

  (type_definition
    declarator: (function_declarator
      declarator: (parenthesized_declarator
        (pointer_declarator
          declarator: (type_identifier) @fptypedef.name)))) @fptypedef.def

  (preproc_include
    path: (_) @include.path) @include.def

  (preproc_def
    name: (identifier) @macro.name) @macro.def

  (preproc_function_def
    name: (identifier) @macrofn.name) @macrofn.def

  (call_expression
    function: (identifier) @call.name) @call.expr

  (declaration
    declarator: (init_declarator
      declarator: (identifier) @var.name)) @var.def

  (field_expression
    argument: (_) @field.arg
    field: (field_identifier) @field.name) @field.expr
]
`

// qCDataflow 是数据流分析查询，在函数体范围内匹配声明、赋值、调用和返回语句
const qCDataflow = `
[
  (declaration) @flow.decl
  (assignment_expression) @flow.assign
  (call_expression) @flow.call
  (return_statement) @flow.ret
]
`
