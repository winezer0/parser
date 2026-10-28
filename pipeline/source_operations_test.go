package pipeline

import (
	"testing"

	"github.com/winezer0/parser/tsitter"
)

const missingOperationGrammarFailure = "missing grammar must return an error without source anchors"

type missingOperationGrammar struct{ NodeHandler }

// Grammar supplies an unavailable grammar to exercise the parser error boundary.
func (missingOperationGrammar) Grammar() *tsitter.Language { return nil }

// TestSourceOperationsRejectsMissingGrammar preserves parser failures as unavailable evidence.
func TestSourceOperationsRejectsMissingGrammar(t *testing.T) {
	pipeline := &ExtractPipeline{handler: missingOperationGrammar{}}
	anchors, err := pipeline.SourceOperationSpans("", nil)
	if err == nil || len(anchors) != 0 {
		t.Fatal(missingOperationGrammarFailure)
	}
}
