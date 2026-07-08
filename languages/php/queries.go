package php

// qPhpAll 是单个 tree-sitter 查询，包含 PHP 提取器需要的所有模式
// 替代旧的 walkNode 手动 AST 遍历，提升性能并统一架构
const qPhpAll = `
[
  (namespace_definition
    name: (namespace_name) @ns.name) @ns.def

  (class_declaration
    name: (name) @class.name) @class.def

  (interface_declaration
    name: (name) @iface.name) @iface.def

  (trait_declaration
    name: (name) @trait.name) @trait.def

  (enum_declaration
    name: (name) @enum.name) @enum.def

  (function_definition
    name: (name) @func.name) @func.def

  (method_declaration
    name: (name) @method.name) @method.def

  (namespace_use_declaration) @use.def

  (require_expression) @require.expr
  (require_once_expression) @require.expr
  (include_expression) @require.expr
  (include_once_expression) @require.expr

  (function_call_expression
    function: (name) @call.name) @call.expr

  (member_call_expression
    object: (_) @callm.receiver
    name: (name) @callm.method) @callm.expr

  (scoped_call_expression
    scope: (_) @calls.scope
    name: (name) @calls.name) @calls.expr

  (object_creation_expression) @new.expr

  (member_access_expression
    object: (_) @prop.obj
    name: (name) @prop.name) @prop.expr

  (nullsafe_member_access_expression
    object: (_) @prop.obj
    name: (name) @prop.name) @prop.expr
]
`
