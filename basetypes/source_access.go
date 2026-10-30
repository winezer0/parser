package basetypes

const (
	SourceAccessMember      = "member"
	SourceAccessIndex       = "index"
	SourceAccessDereference = "dereference"
)

// SourceAccessSyntaxFact separates a storage occurrence from its base without claiming alias equivalence.
type SourceAccessSyntaxFact struct {
	Expression, Base, Selector SyntaxFact
	Kind                       string
	Written                    bool
	StaticSelector             bool
	BaseStable                 bool
}
