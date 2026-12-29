package pipeline

import "github.com/winezer0/parser/tsitter"

// PositionalCallArguments reuses source-binding expansion rules for exact ordered argument facts.
// Named, nested or nonliteral expansions remain unknown rather than occupying guessed positions.
func PositionalCallArguments(call *tsitter.Node, syntax SourceBindingSyntax) ([]*tsitter.Node, bool) {
	if call == nil {
		return nil, false
	}
	arguments := call.ChildByFieldName(syntax.ArgumentsField)
	if arguments == nil {
		return nil, false
	}
	var values []*tsitter.Node
	for _, argument := range syntaxValues(arguments, nil, nil) {
		if argument.Type() == syntax.NamedArgument {
			return nil, false
		}
		if containsSyntaxKind(syntax.ExpandedArguments, argument.Type()) {
			expanded, ok := expandedSequenceValues(argument, syntax, nil)
			if !ok {
				return nil, false
			}
			values = append(values, expanded...)
			continue
		}
		values = append(values, argument)
	}
	return values, true
}
