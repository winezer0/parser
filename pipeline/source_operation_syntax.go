package pipeline

import (
	"errors"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	sourceOperationUnavailableError = "registered parser has no source operation syntax descriptor"
	sourceOperationBudgetError      = "source operation range exceeds the syntax budget"
)

var (
	ErrSourceOperationUnavailable = errors.New(sourceOperationUnavailableError)
	ErrSourceOperationBudget      = errors.New(sourceOperationBudgetError)
)

// SourceOperationSyntax describes exact grammar kinds owned by a registered language handler.
type SourceOperationSyntax struct {
	Operations []string
	Scopes     []string
	Callables  []string
}

// SourceOperationSyntaxProvider opts a grammar into bounded expression evidence.
type SourceOperationSyntaxProvider interface {
	SourceOperationSyntax() SourceOperationSyntax
}

// SourceCallableSyntaxProvider declares exact grammar-owned callable boundaries.
type SourceCallableSyntaxProvider interface {
	SourceCallableSyntax() []string
}

// SourceBindingSyntax describes exact grammar fields used for argument and result slots.
type SourceBindingSyntax struct {
	Calls                   []string
	ArgumentsField          string
	ArgumentsPath           []string
	Assignments             []string
	LeftField               string
	RightField              string
	Lists                   []string
	Returns                 []string
	NamedArgument           string
	ArgumentNameField       string
	ArgumentValueField      string
	ExpandedArguments       []string
	SequenceExpansions      []string
	ExpansionSequences      []string
	SequenceSeparator       string
	SequenceElementWrappers []string
	MappingExpansion        *SourceMappingExpansionSyntax
	IgnoredTargets          []string
	VariadicArguments       []string
	FunctionField           string
	FunctionFirst           bool
	MemberCalls             []string
	ReceiverField           string
	ReceiverFirst           bool
	CallReceiverField       string
	AssignmentFields        []SourceAssignmentFields
	ArgumentWrappers        []string
	ArgumentModifiers       []string
	NamedConsumesPosition   bool
	ArgumentNameSeparator   string
	ReturnIntroducers       []string
	ReturnModifiers         []string
	ReturnPredicate         func(*tsitter.Node) bool
	ReturnArity             func(*tsitter.Node) int
	ImplicitReturnBlocks    []string
	ImplicitReturnOwners    []string
	ImplicitReturnValues    []string
	ImplicitReturnField     string
	ImplicitReturnPredicate func(*tsitter.Node) bool
	TransparentValues       []string
	TransparentValue        func(*tsitter.Node) *tsitter.Node
	Projections             *SourceProjectionSyntax
	DirectTargets           []string
	Accesses                []SourceAccessSyntax
	Receiver                *SourceReceiverSyntax
	ArgumentReferenceMode   func(*tsitter.Node, []byte) string
	BindingGaps             []SourceBindingGapSyntax
}

// SourceBindingGapSyntax exposes grammar-owned missing relations without manufacturing calls.
type SourceBindingGapSyntax struct {
	OperationKind string
	Path          []string
	Reason        string
	TargetKinds   []string
	TargetNodes   func(*tsitter.Node) []*tsitter.Node
	// RequireTarget prevents operation-wide gaps when this descriptor names a specific syntax target.
	RequireTarget bool
}

// SourceReceiverSyntax declares real instance-receiver uses and their nearest callable boundaries.
type SourceReceiverSyntax struct {
	Kinds, Owners, Barriers, OwnerParents, StaticModifiers []string
	Text, StaticToken, ReceiverField                       string
	QualifiedParents                                       []string
	ObjectField                                            string
}

// SourceAccessSyntax describes exact storage grammar fields and fixed selector kinds.
type SourceAccessSyntax struct {
	Kind, AccessKind, BaseField, SelectorField, RequiredToken string
	BaseFirst, SelectorLast                                   bool
	StaticSelectors                                           []string
	SelectorWrappers                                          []string
}

// SourceProjectionSyntax declares fixed sequence values and destructuring targets without runtime projections.
type SourceProjectionSyntax struct {
	Values, Targets, Leaves, ElementWrappers, Excluded []string
	Separator                                          string
}

// SourceMappingExpansionSyntax declares literal keyword mappings and a language-owned static key decoder.
// Entries follow dictionary semantics: the last value for a repeated key wins within one mapping.
type SourceMappingExpansionSyntax struct {
	Expansion, Mapping, Entry string
	KeyField, ValueField      string
	KeyName                   func(*tsitter.Node, []byte) (string, bool)
}

// SourceAssignmentFields overrides the fields of a grammar-specific declaration.
type SourceAssignmentFields struct {
	Kind, Left, Right string
	RightLast         bool
	LeftPath          []string
}

// SourceBindingSyntaxProvider opts a grammar into exact call and result slot facts.
type SourceBindingSyntaxProvider interface {
	SourceBindingSyntax() SourceBindingSyntax
}

// SourceNamedReturnResolver resolves implicit result reads within the current native tree lifetime.
type SourceNamedReturnResolver func(*tsitter.Node) []basetypes.SourceNamedReturnSyntaxFact

// SourceNamedReturnProvider reuses language-owned binding facts for bare return statements.
type SourceNamedReturnProvider interface {
	SourceNamedReturnResolver(*tsitter.Node, []byte) (SourceNamedReturnResolver, error)
}

// containsSyntaxKind compares declared grammar identities without name-fragment inference.
func containsSyntaxKind(kinds []string, kind string) bool {
	for _, candidate := range kinds {
		if candidate == kind {
			return true
		}
	}
	return false
}
