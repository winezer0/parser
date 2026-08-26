package php

// qPhpAll is a single tree-sitter query containing all patterns required by the PHP extractor.
// It replaces the old manual AST traversal via walkNode to improve performance and unify the architecture.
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

  (member_call_expression
    object: (_) @dcall.receiver
    name: (variable_name) @dcall.method) @dcall.expr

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
