package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// sequenceSlotsComplete rejects omitted array elements instead of shifting following argument positions.
func sequenceSlotsComplete(sequence *tsitter.Node, separator string, comments []basetypes.SyntaxFact) bool {
	if separator == "" {
		return true
	}
	expectValue := true
	for index := uint32(0); index < sequence.ChildCount(); index++ {
		child := sequence.Child(int(index))
		if occurrenceIsOpaque(child, nil, comments) {
			continue
		}
		if child.Type() == separator {
			if expectValue {
				return false
			}
			expectValue = true
		} else if child.IsNamed() {
			if !expectValue {
				return false
			}
			expectValue = false
		}
	}
	return true
}
