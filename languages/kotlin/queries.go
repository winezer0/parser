package kotlin

// qKotlinAll is a single tree-sitter query containing all patterns required by the Kotlin extractor
const qKotlinAll = `
[
  (class_declaration
    (type_identifier) @class.name) @class.def

  (object_declaration
    (type_identifier) @obj.name) @obj.def

  (object_declaration) @obj.def

  (companion_object
    (type_identifier) @obj.name) @obj.def

  (companion_object) @obj.def

  (class_declaration
    (class_body
      (function_declaration
        (simple_identifier) @method.name) @method.def))

  (object_declaration
    (class_body
      (function_declaration
        (simple_identifier) @method.name) @method.def))

  (companion_object
    (class_body
      (function_declaration
        (simple_identifier) @method.name) @method.def))

  (function_declaration
    (simple_identifier) @func.name) @func.def

  (property_declaration
    (variable_declaration
      (simple_identifier) @prop.name)) @prop.def

  (property_declaration
    (variable_declaration
      (simple_identifier) @tprop.name
      (user_type) @tprop.type)) @tprop.def

  (import_header
    (identifier) @import.path) @import.def

  (call_expression
    (simple_identifier) @call.name) @call.expr

  (call_expression
    (navigation_expression
      (_) @callm.receiver
      (navigation_suffix
        (simple_identifier) @callm.method))) @callm.expr

  (navigation_expression
    (_) @read.receiver
    (navigation_suffix
      (simple_identifier) @read.field)) @read.expr

  (assignment
    (navigation_expression) @write.target)
]
`
