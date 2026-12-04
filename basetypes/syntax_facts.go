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
	// StartLine and EndLine are one-based; zero means unknown.
	StartLine int
	StartCol  int // one-based UTF-8 byte column; zero means unknown
	EndLine   int
	EndCol    int // one-based UTF-8 byte column; zero means unknown
}

// SyntaxFacts groups reusable syntax-level facts for one file.
type SyntaxFacts struct {
	nodeIndex    *syntaxNodeIndex
	declarations []SyntaxFact
	scopes       []SyntaxFact
	imports      []ImportBindingFact
	aliases      map[string][]ImportBindingFact
	identifiers  []SyntaxFact
	literals     []SyntaxFact
	annotations  []SyntaxFact
	comments     []SyntaxFact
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

// Declarations returns a copy of declaration facts in source order.
func (f *SyntaxFacts) Declarations() []SyntaxFact { return copySyntaxFacts(f.declarations) }

// Scopes returns a copy of lexical scope facts in source order.
func (f *SyntaxFacts) Scopes() []SyntaxFact { return copySyntaxFacts(f.scopes) }

// Imports returns a copy of normalized import facts in source order.
func (f *SyntaxFacts) Imports() []ImportBindingFact {
	if f == nil {
		return nil
	}
	return append([]ImportBindingFact(nil), f.imports...)
}

// Aliases returns a copy of normalized import candidates grouped by local name.
func (f *SyntaxFacts) Aliases() map[string][]ImportBindingFact {
	if f == nil {
		return nil
	}
	result := make(map[string][]ImportBindingFact, len(f.aliases))
	for name, bindings := range f.aliases {
		result[name] = append([]ImportBindingFact(nil), bindings...)
	}
	return result
}

// Identifiers returns a copy of identifier facts in source order.
func (f *SyntaxFacts) Identifiers() []SyntaxFact { return copySyntaxFacts(f.identifiers) }

// Literals returns a copy of literal facts in source order.
func (f *SyntaxFacts) Literals() []SyntaxFact { return copySyntaxFacts(f.literals) }

// Annotations returns a copy of annotation facts in source order.
func (f *SyntaxFacts) Annotations() []SyntaxFact { return copySyntaxFacts(f.annotations) }

// Comments returns a copy of comment facts in source order.
func (f *SyntaxFacts) Comments() []SyntaxFact { return copySyntaxFacts(f.comments) }

func copySyntaxFacts(facts []SyntaxFact) []SyntaxFact {
	return append([]SyntaxFact(nil), facts...)
}

// freezeImports replaces the import facts with the normalized parser-owned set.
func (f *SyntaxFacts) freezeImports(bindings []ImportBindingFact) {
	if f == nil {
		return
	}
	f.imports = append([]ImportBindingFact(nil), bindings...)
	f.aliases = make(map[string][]ImportBindingFact)
	for _, binding := range f.imports {
		if binding.LocalName != "" {
			f.aliases[binding.LocalName] = append(f.aliases[binding.LocalName], binding)
		}
	}
}

// refreshDeclarations replaces result-derived declaration facts without
// traversing the parse tree again.
func (f *SyntaxFacts) refreshDeclarations(result *ExtractionResult) {
	if f == nil {
		return
	}
	f.declarations = nil
	if result == nil {
		return
	}
	for _, node := range result.Nodes {
		if node == nil || !isDeclarationKind(node.Kind) {
			continue
		}
		f.declarations = append(f.declarations, SyntaxFact{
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
		aliases:   make(map[string][]ImportBindingFact),
	}
	if result != nil {
		for _, node := range result.Nodes {
			if node == nil || !isDeclarationKind(node.Kind) {
				continue
			}
			facts.declarations = append(facts.declarations, SyntaxFact{
				Type:      string(node.Kind),
				Text:      node.Name,
				StartLine: node.StartLine,
				StartCol:  node.StartCol,
				EndLine:   node.EndLine,
				EndCol:    node.EndCol,
			})
		}
		facts.imports = append(facts.imports, result.ImportBindingFacts...)
		for _, binding := range result.ImportBindingFacts {
			if binding.LocalName != "" {
				facts.aliases[binding.LocalName] = append(facts.aliases[binding.LocalName], binding)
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
			facts.comments = append(facts.comments, fact)
		case strings.Contains(typeName, "annotation"), strings.Contains(typeName, "decorator"), strings.Contains(typeName, "attribute"):
			facts.annotations = append(facts.annotations, fact)
		case isLiteralNodeType(typeName):
			facts.literals = append(facts.literals, fact)
		case isIdentifierNodeType(typeName):
			facts.identifiers = append(facts.identifiers, fact)
		case isScopeNodeType(typeName):
			facts.scopes = append(facts.scopes, fact)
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
	case KindFunction, KindMethod, KindType, KindInterface, KindVariable, KindConstant, KindField, KindParam:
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
		StartLine: SourceLineFromTreeSitterRow(node.StartPoint().Row),
		StartCol:  SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		EndLine:   SourceLineFromTreeSitterRow(node.EndPoint().Row),
		EndCol:    SourceColumnFromTreeSitterColumn(node.EndPoint().Column),
	}
}
