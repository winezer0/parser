package python

// qPyAll is a single tree-sitter query containing all patterns required by the Python extractor.
const qPyAll = `
[
  (function_definition
    name: (identifier) @func.name) @func.def

  (class_definition
    name: (identifier) @class.name) @class.def

  (import_statement
    name: (dotted_name) @import.name) @import.def

  (import_statement
    name: (aliased_import) @import.name) @import.def

  (import_from_statement
    module_name: (dotted_name) @import.module) @importfrom.def

  (import_from_statement
    module_name: (relative_import) @importfrom.rel) @importfrom_rel.def

  (call
    function: (identifier) @call.name) @call.expr

  (call
    function: (attribute
      object: (_) @callattr.receiver
      attribute: (identifier) @callattr.method)) @callattr.expr

  (call
    function: (subscript
      value: (_) @subcall.receiver
      subscript: (_) @subcall.key)) @subcall.expr

  (call
    function: (call
      function: (identifier) @getattr.name
      arguments: (argument_list
        (_) @getattr.receiver
        (_) @getattr.key))) @getattr.expr

  (assignment
    left: (identifier) @var.name) @var.def

  (assignment
    left: (identifier) @tvar.name
    type: (type (identifier) @tvar.type)) @tvar.def

  (assignment
    left: (identifier) @uvar.name
    right: (call
      function: (identifier) @uvar.callee)) @uvar.def
]
`
