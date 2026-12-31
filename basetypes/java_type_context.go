package basetypes

const (
	MetaJavaTypeExpression    = "java_type_expression"
	MetaJavaLambdaContext     = "java_lambda_context"
	MetaJavaTypeHierarchyOpen = "java_type_hierarchy_open"
	// JavaTypeContextMaxDepth bounds syntax extraction and contextual projection.
	JavaTypeContextMaxDepth = 16
)

// JavaTypeExpression records static syntax, never a runtime value or execution proof.
// Declaration uses the public 1-based UTF-8 byte position of the selected name.
type JavaTypeExpression struct {
	TypeVariables []string            `json:"type_variables,omitempty"`
	RawType       string              `json:"raw_type,omitempty"`
	Name          string              `json:"name,omitempty"`
	Declaration   LexicalPosition     `json:"declaration,omitempty"`
	Receiver      *JavaTypeExpression `json:"receiver,omitempty"`
	Field         string              `json:"field,omitempty"`
	Method        string              `json:"method,omitempty"`
	ArgCount      int                 `json:"arg_count,omitempty"`
}

// JavaLambdaContext preserves an explicit target or one exact invocation argument slot.
// Argument is 1-based; zero means the expression itself supplies the target type.
type JavaLambdaContext struct {
	Target   *JavaTypeExpression `json:"target,omitempty"`
	Argument int                 `json:"argument,omitempty"`
}
