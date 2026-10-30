package basetypes

// SourceOperationFact freezes an operation and its distinct named syntax occurrences.
// Expressions retain original bytes; they do not assert value propagation.
type SourceOperationFact struct {
	SyntaxFact
	Expressions        []SyntaxFact
	Owner              SyntaxFact
	Calls              []SourceCallSyntaxFact
	Results            []SourceResultSyntaxFact
	Returns            []SyntaxFact
	TransparentReturns []SourceReturnSyntaxFact
	NamedReturns       []SourceNamedReturnSyntaxFact
	ForwardedReturns   []SourceForwardedReturnSyntaxFact
	ProjectedReturns   []SourceProjectedReturnSyntaxFact
	Accesses           []SourceAccessSyntaxFact
	ReceiverUses       []SyntaxFact
	BindingGaps        []string
	BindingGapFacts    []SourceBindingGapSyntaxFact
	BindingsAvailable  bool
}

// SourceProjectedReturnSyntaxFact identifies a value inside one returned fixed sequence, not another return slot.
type SourceProjectedReturnSyntaxFact struct {
	Expression     SyntaxFact
	ReturnPosition int
	ValuePath      []int
}

// SourceForwardedReturnSyntaxFact preserves a whole call forwarded into multiple declared result slots.
// ResultCount describes the enclosing callable, never the unresolved callee's inferred arity.
type SourceForwardedReturnSyntaxFact struct {
	Call        SyntaxFact
	ResultCount int
}

// SourceReturnSyntaxFact binds a transparent inner expression to its original zero-based return slot.
type SourceReturnSyntaxFact struct {
	Expression     SyntaxFact
	ReturnPosition int
}

// SourceNamedReturnSyntaxFact identifies an implicit result read by its real declaration and zero-based slot.
type SourceNamedReturnSyntaxFact struct {
	Declaration    SyntaxFact
	ReturnPosition int
}

// SourceArgumentSyntaxFact records a direct actual argument, including explicit keyword syntax.
type SourceArgumentSyntaxFact struct {
	Expression    SyntaxFact
	Position      int
	Name          string
	Expanded      bool
	Variadic      bool
	ReferenceMode string
}

// SourceCallSyntaxFact identifies a concrete call and its direct argument slots.
type SourceCallSyntaxFact struct {
	Call      SyntaxFact
	Receiver  SyntaxFact
	Arguments []SourceArgumentSyntaxFact
}

// SourceResultSyntaxFact binds a direct call result to its actual receiving syntax.
type SourceResultSyntaxFact struct {
	Call           SyntaxFact
	Target         SyntaxFact
	TargetKind     string
	ReturnPosition int
	Ignored        bool
	ValuePath      []int
}

// SourceBindingGapSyntaxFact ties an unsupported binding relation to its exact affected target.
type SourceBindingGapSyntaxFact struct {
	Reason string
	Target SyntaxFact
}

const (
	SourceTargetUnknown     = "unknown"
	SourceTargetDirectValue = "direct_value"
	SourceTargetStorage     = "storage"
)

// CloneSourceOperationFact isolates mutable syntax slices across query and evidence snapshots.
func CloneSourceOperationFact(operation SourceOperationFact) SourceOperationFact {
	operation.Expressions = append([]SyntaxFact(nil), operation.Expressions...)
	operation.Results = append([]SourceResultSyntaxFact(nil), operation.Results...)
	for index := range operation.Results {
		operation.Results[index].ValuePath = append([]int(nil), operation.Results[index].ValuePath...)
	}
	operation.Returns = append([]SyntaxFact(nil), operation.Returns...)
	operation.TransparentReturns = append([]SourceReturnSyntaxFact(nil), operation.TransparentReturns...)
	operation.NamedReturns = append([]SourceNamedReturnSyntaxFact(nil), operation.NamedReturns...)
	operation.ForwardedReturns = append([]SourceForwardedReturnSyntaxFact(nil), operation.ForwardedReturns...)
	operation.ProjectedReturns = append([]SourceProjectedReturnSyntaxFact(nil), operation.ProjectedReturns...)
	operation.Accesses = append([]SourceAccessSyntaxFact(nil), operation.Accesses...)
	operation.ReceiverUses = append([]SyntaxFact(nil), operation.ReceiverUses...)
	operation.BindingGaps = append([]string(nil), operation.BindingGaps...)
	operation.BindingGapFacts = append([]SourceBindingGapSyntaxFact(nil), operation.BindingGapFacts...)
	for index := range operation.ProjectedReturns {
		operation.ProjectedReturns[index].ValuePath = append([]int(nil), operation.ProjectedReturns[index].ValuePath...)
	}
	operation.Calls = append([]SourceCallSyntaxFact(nil), operation.Calls...)
	for index := range operation.Calls {
		operation.Calls[index].Arguments = append([]SourceArgumentSyntaxFact(nil), operation.Calls[index].Arguments...)
	}
	return operation
}
