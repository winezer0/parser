package basetypes

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// SyntaxFact is a lightweight source fact. It stores location and optional
// text, never the parse tree or source buffer itself.
type SyntaxFact struct {
	Type      string
	Text      string
	StartByte uint32
	EndByte   uint32
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
}

// SyntaxFacts groups reusable syntax-level facts for one file.
type SyntaxFacts struct {
	nodeIndex    *syntaxNodeIndex
	Declarations []SyntaxFact
	Scopes       []SyntaxFact
	Imports      []ImportBindingFact
	Aliases      map[string][]ImportBindingFact
	Identifiers  []SyntaxFact
	Literals     []SyntaxFact
	Annotations  []SyntaxFact
	Comments     []SyntaxFact
}

// All returns all syntax nodes in source order.
func (f *SyntaxFacts) All() []*sitter.Node {
	if f == nil || f.nodeIndex == nil {
		return nil
	}
	return f.nodeIndex.All()
}

// Nodes returns syntax nodes of one grammar type in source order.
func (f *SyntaxFacts) Nodes(nodeType string) []*sitter.Node {
	if f == nil || f.nodeIndex == nil {
		return nil
	}
	return f.nodeIndex.Nodes(nodeType)
}

// FreezeImports replaces the import facts with the normalized parser-owned set.
func (f *SyntaxFacts) FreezeImports(bindings []ImportBindingFact) {
	if f == nil {
		return
	}
	f.Imports = append([]ImportBindingFact(nil), bindings...)
	f.Aliases = make(map[string][]ImportBindingFact)
	for _, binding := range f.Imports {
		if binding.LocalName != "" {
			f.Aliases[binding.LocalName] = append(f.Aliases[binding.LocalName], binding)
		}
	}
}

// RefreshDeclarations replaces result-derived declaration facts without
// traversing the parse tree again.
func (f *SyntaxFacts) RefreshDeclarations(result *ExtractionResult) {
	if f == nil {
		return
	}
	f.Declarations = nil
	if result == nil {
		return
	}
	for _, node := range result.Nodes {
		if node == nil || !isDeclarationKind(node.Kind) {
			continue
		}
		f.Declarations = append(f.Declarations, SyntaxFact{
			Type:      string(node.Kind),
			Text:      node.Name,
			StartLine: node.StartLine,
			StartCol:  node.StartCol,
			EndLine:   node.EndLine,
			EndCol:    node.EndCol,
		})
	}
}

// BuildSyntaxFacts builds lightweight syntax facts from one parse tree and result.
func BuildSyntaxFacts(result *ExtractionResult, source []byte, root *sitter.Node) *SyntaxFacts {
	facts := &SyntaxFacts{
		nodeIndex: buildSyntaxNodeIndex(root),
		Aliases:   make(map[string][]ImportBindingFact),
	}
	if result != nil {
		for _, node := range result.Nodes {
			if node == nil || !isDeclarationKind(node.Kind) {
				continue
			}
			facts.Declarations = append(facts.Declarations, SyntaxFact{
				Type:      string(node.Kind),
				Text:      node.Name,
				StartLine: node.StartLine,
				StartCol:  node.StartCol,
				EndLine:   node.EndLine,
				EndCol:    node.EndCol,
			})
		}
		facts.Imports = append(facts.Imports, result.ImportBindingFacts...)
		for _, binding := range result.ImportBindingFacts {
			if binding.LocalName != "" {
				facts.Aliases[binding.LocalName] = append(facts.Aliases[binding.LocalName], binding)
			}
		}
	}
	if facts.nodeIndex == nil {
		return facts
	}
	for _, node := range facts.nodeIndex.All() {
		fact := syntaxFactFromNode(node, source)
		typeName := strings.ToLower(fact.Type)
		switch {
		case strings.Contains(typeName, "comment"):
			facts.Comments = append(facts.Comments, fact)
		case strings.Contains(typeName, "annotation"), strings.Contains(typeName, "decorator"), strings.Contains(typeName, "attribute"):
			facts.Annotations = append(facts.Annotations, fact)
		case isLiteralNodeType(typeName):
			facts.Literals = append(facts.Literals, fact)
		case isIdentifierNodeType(typeName):
			facts.Identifiers = append(facts.Identifiers, fact)
		case isScopeNodeType(typeName):
			facts.Scopes = append(facts.Scopes, fact)
		}
	}
	return facts
}

func isLiteralNodeType(typeName string) bool {
	return strings.Contains(typeName, "literal") || strings.Contains(typeName, "string") ||
		strings.Contains(typeName, "integer") || strings.Contains(typeName, "float") ||
		strings.Contains(typeName, "number") || typeName == "true" || typeName == "false" || typeName == "null"
}

func isIdentifierNodeType(typeName string) bool {
	return typeName == "identifier" || strings.HasSuffix(typeName, "_identifier")
}

func isScopeNodeType(typeName string) bool {
	return strings.Contains(typeName, "scope") || strings.Contains(typeName, "block") ||
		strings.Contains(typeName, "body") || typeName == "program" || typeName == "source_file"
}

func isDeclarationKind(kind NodeKind) bool {
	switch kind {
	case KindFunction, KindMethod, KindType, KindInterface, KindVariable, KindConstant, KindField, KindParam, KindImport:
		return true
	default:
		return false
	}
}

func syntaxFactFromNode(node *sitter.Node, source []byte) SyntaxFact {
	if node == nil {
		return SyntaxFact{}
	}
	text := ""
	span := node.EndByte() - node.StartByte()
	if source != nil && (node.ChildCount() == 0 || span <= 256) {
		text = strings.TrimSpace(node.Content(source))
	}
	return SyntaxFact{
		Type:      node.Type(),
		Text:      text,
		StartByte: node.StartByte(),
		EndByte:   node.EndByte(),
		StartLine: int(node.StartPoint().Row) + 1,
		StartCol:  int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndCol:    int(node.EndPoint().Column),
	}
}
