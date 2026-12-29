package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

const pyImportStatementSyntax = "import_statement"

// lookupPyModuleImport resolves an explicitly imported module path through its selected lexical root.
func lookupPyModuleImport(receiver string, call *sitter.Node, src []byte, result *basetypes.ExtractionResult) (string, bool) {
	root, _, _ := strings.Cut(receiver, ".")
	binding, ok := lookupPyImportBinding(root, call, result)
	if !ok {
		return "", false
	}
	if binding.BindingKind != basetypes.ImportBindingKindPackage {
		return binding.ImportPath, receiver == root
	}
	statement := pySelectedImportStatement(call, binding)
	module, alias := pyImportNameAndAlias(statement, src)
	if module == "" {
		return "", false
	}
	if alias != "" {
		return binding.ImportPath, receiver == alias
	}
	if module == receiver || strings.HasPrefix(module, receiver+".") {
		return strings.TrimSuffix(binding.ImportPath, strings.TrimPrefix(module, receiver)), true
	}
	return "", false
}

// pySelectedImportStatement finds the exact import syntax already selected by authoritative binding facts.
func pySelectedImportStatement(node *sitter.Node, binding basetypes.ImportBindingFact) *sitter.Node {
	if node == nil {
		return nil
	}
	for node.Parent() != nil {
		node = node.Parent()
	}
	at := basetypes.LexicalPosition{Line: binding.StartLine, Column: binding.StartCol}
	for node != nil {
		start := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
		if node.Type() == pyImportStatementSyntax && start == at {
			return node
		}
		var child *sitter.Node
		for i := 0; i < int(node.NamedChildCount()); i++ {
			candidate := node.NamedChild(i)
			start := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(candidate.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(candidate.StartPoint().Column)}
			end := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(candidate.EndPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(candidate.EndPoint().Column)}
			if (at.Line > start.Line || at.Line == start.Line && at.Column >= start.Column) && (at.Line < end.Line || at.Line == end.Line && at.Column < end.Column) {
				child = candidate
				break
			}
		}
		node = child
	}
	return nil
}
