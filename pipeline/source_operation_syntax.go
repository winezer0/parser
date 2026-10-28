package pipeline

import "errors"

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
}

// SourceOperationSyntaxProvider opts a grammar into bounded expression evidence.
type SourceOperationSyntaxProvider interface {
	SourceOperationSyntax() SourceOperationSyntax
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
