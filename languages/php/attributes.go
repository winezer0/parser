package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type phpAttribute struct {
	name     string
	line     int
	args     map[string]string
	argNodes map[string]*sitter.Node
	raw      string
}

func collectPHPAttributes(node *sitter.Node, src []byte) []phpAttribute {
	var out []phpAttribute
	if node == nil {
		return out
	}
	// Check attribute_list in named child nodes.
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != "attribute_list" {
			continue
		}
		out = append(out, parseAttributeGroup(child, src)...)
	}
	// Also check unnamed child nodes (attribute_list on PHP methods may be unnamed).
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil || child.Type() != "attribute_list" {
			continue
		}
		// Avoid duplicate parsing for nodes already handled in the named loop.
		already := false
		for j := 0; j < int(node.NamedChildCount()); j++ {
			if node.NamedChild(j) == child {
				already = true
				break
			}
		}
		if !already {
			out = append(out, parseAttributeGroup(child, src)...)
		}
	}
	return out
}

func parseAttributeGroup(attrList *sitter.Node, src []byte) []phpAttribute {
	var out []phpAttribute
	if attrList == nil {
		return out
	}
	for j := 0; j < int(attrList.NamedChildCount()); j++ {
		group := attrList.NamedChild(j)
		if group == nil || group.Type() != "attribute_group" {
			continue
		}
		for k := 0; k < int(group.NamedChildCount()); k++ {
			attr := group.NamedChild(k)
			if attr == nil || attr.Type() != "attribute" {
				continue
			}
			nameNode := attr.ChildByFieldName("name")
			if nameNode == nil {
				for index := 0; index < int(attr.NamedChildCount()); index++ {
					candidate := attr.NamedChild(index)
					if candidate != nil && (candidate.Type() == "name" || candidate.Type() == "qualified_name") {
						nameNode = candidate
						break
					}
				}
			}
			if nameNode == nil {
				continue
			}
			parsed := phpAttribute{name: strings.TrimSpace(nameNode.Content(src)), line: int(attr.StartPoint().Row) + 1, args: map[string]string{}, argNodes: map[string]*sitter.Node{}, raw: strings.TrimSpace(attr.Content(src))}
			argsNode := attr.ChildByFieldName("parameters")
			if argsNode == nil {
				argsNode = attr.ChildByFieldName("arguments")
			}
			if argsNode != nil {
				for argIndex := 0; argIndex < int(argsNode.NamedChildCount()); argIndex++ {
					arg := argsNode.NamedChild(argIndex)
					if arg == nil || arg.Type() != "argument" {
						continue
					}
					key, value, valueNode := phpAttributeArgument(arg, src)
					parsed.argNodes[key] = valueNode
					if value != "" {
						parsed.args[key] = value
					}
				}
			}
			out = append(out, parsed)
		}
	}
	return out
}

func phpAttributeArgument(node *sitter.Node, src []byte) (string, string, *sitter.Node) {
	key := ""
	value := ""
	var valueNode *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "name" && key == "" {
			key = strings.TrimSpace(child.Content(src))
			continue
		}
		if value == "" {
			value = phpAttributeArgumentValue(child, src)
			valueNode = child
		}
	}
	return key, value, valueNode
}

func phpAttributeArgumentValue(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	text = strings.TrimSuffix(text, "::class")
	text = strings.Trim(text, "\"'`")
	return text
}

func (h *PhpHandler) emitPHPAttributeEdges(attrs []phpAttribute, fromID string, filePath string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	for _, attr := range attrs {
		if attr.name == "" {
			continue
		}
		toNode := basetypes.ToNode{Name: attr.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeAnnotated, Line: attr.line, Vias: []string{basetypes.ViaPHP8Attribute}, Meta: map[string]any{basetypes.MetaAttribute: attr.name, basetypes.MetaRaw: attr.raw}})
		result.AddEdge(edge)
	}
}

func (h *PhpHandler) emitPHPAttributeSemanticEdges(attrs []phpAttribute, fromID string, filePath string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	for _, attr := range attrs {
		name := phpImportedAttributeName(attr.name, result.ImportBindingFacts)
		switch name {
		case "AsEventListener", "Symfony\\Component\\EventDispatcher\\Attribute\\AsEventListener":
			eventClass := attr.args["event"]
			if eventClass == "" {
				continue
			}
			eventClass = phpImportedClassArgument(eventClass, attr.argNodes["event"], result.ImportBindingFacts)
			toNode := basetypes.ToNode{Name: eventClass, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeConsumes, Line: attr.line, Meta: map[string]any{basetypes.MetaDispatchAttribute: attr.name, basetypes.MetaSymfonyEvent: eventClass}})
			result.AddEdge(edge)
		case "AsMessageHandler", "Symfony\\Component\\Messenger\\Attribute\\AsMessageHandler":
			messageClass := attr.args["handles"]
			if messageClass == "" {
				continue
			}
			messageClass = phpImportedClassArgument(messageClass, attr.argNodes["handles"], result.ImportBindingFacts)
			toNode := basetypes.ToNode{Name: messageClass, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeConsumes, Line: attr.line, Meta: map[string]any{basetypes.MetaDispatchAttribute: attr.name, basetypes.MetaSymfonyMessage: messageClass}})
			result.AddEdge(edge)
		case "ObservedBy":
			observerClass := attr.args[""]
			if observerClass == "" {
				continue
			}
			observerClass = phpImportedClassArgument(observerClass, attr.argNodes[""], result.ImportBindingFacts)
			toNode := basetypes.ToNode{Name: observerClass, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeAnnotated, Line: attr.line, Meta: map[string]any{basetypes.MetaFrameworkAttribute: attr.name, basetypes.MetaLaravelObserver: observerClass}})
			result.AddEdge(edge)
		}
	}
}

// phpImportedClassArgument expands imports only for explicit Foo::class arguments.
func phpImportedClassArgument(value string, node *sitter.Node, facts []basetypes.ImportBindingFact) string {
	if node == nil || node.Type() != "class_constant_access_expression" {
		return value
	}
	return phpImportedAttributeName(value, facts)
}

// phpImportedAttributeName resolves a local attribute name using existing import facts.
func phpImportedAttributeName(name string, facts []basetypes.ImportBindingFact) string {
	name = strings.TrimPrefix(name, "\\")
	for _, fact := range facts {
		if fact.LocalName == name {
			return strings.TrimPrefix(fact.ImportPath, "\\")
		}
		if strings.HasPrefix(name, fact.LocalName+"\\") {
			return strings.TrimPrefix(fact.ImportPath, "\\") + strings.TrimPrefix(name, fact.LocalName)
		}
	}
	return name
}
