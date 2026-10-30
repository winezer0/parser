package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// expandedMappingArguments resolves complete literal keyword mappings without consuming positional slots.
func expandedMappingArguments(argument *tsitter.Node, source []byte, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) ([]basetypes.SourceArgumentSyntaxFact, bool) {
	mappingSyntax := syntax.MappingExpansion
	if argument == nil || mappingSyntax == nil || mappingSyntax.KeyName == nil || argument.Type() != mappingSyntax.Expansion || argument.NamedChildCount() != 1 {
		return nil, false
	}
	mapping := syntaxTransparentValue(argument.NamedChild(0), syntax, comments)
	if mapping == nil || mapping.Type() != mappingSyntax.Mapping {
		return nil, false
	}
	var arguments []basetypes.SourceArgumentSyntaxFact
	positions := make(map[string]int)
	for _, entry := range syntaxValues(mapping, nil, comments) {
		value, ok := mappingArgument(entry, source, syntax, comments)
		if !ok {
			return nil, false
		}
		if position, exists := positions[value.Name]; exists {
			arguments[position] = value
			continue
		}
		positions[value.Name] = len(arguments)
		arguments = append(arguments, value)
	}
	return arguments, true
}

// mappingArgument preserves the actual value occurrence and rejects entries without a static string key.
func mappingArgument(entry *tsitter.Node, source []byte, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) (basetypes.SourceArgumentSyntaxFact, bool) {
	descriptor := syntax.MappingExpansion
	if entry.Type() != descriptor.Entry {
		return basetypes.SourceArgumentSyntaxFact{}, false
	}
	key := syntaxTransparentValue(entry.ChildByFieldName(descriptor.KeyField), syntax, comments)
	value := entry.ChildByFieldName(descriptor.ValueField)
	if key == nil || value == nil {
		return basetypes.SourceArgumentSyntaxFact{}, false
	}
	name, ok := descriptor.KeyName(key, source)
	if !ok || name == "" {
		return basetypes.SourceArgumentSyntaxFact{}, false
	}
	return basetypes.SourceArgumentSyntaxFact{Expression: operationSyntaxFact(value, source), Name: name}, true
}
