package php

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type phpAttribute struct {
	name string
	line int
	args map[string]string
	raw  string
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
			parsed := phpAttribute{name: strings.TrimSpace(nameNode.Content(src)), line: int(attr.StartPoint().Row) + 1, args: map[string]string{}, raw: strings.TrimSpace(attr.Content(src))}
			if argsNode := attr.ChildByFieldName("arguments"); argsNode != nil {
				for argIndex := 0; argIndex < int(argsNode.NamedChildCount()); argIndex++ {
					arg := argsNode.NamedChild(argIndex)
					if arg == nil || arg.Type() != "argument" {
						continue
					}
					key, value := phpAttributeArgument(arg, src)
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

func phpAttributeArgument(node *sitter.Node, src []byte) (string, string) {
	key := ""
	value := ""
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
		}
	}
	return key, value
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

func (h *PhpHandler) emitPHPAttributeEdges(attrs []phpAttribute, fromID string, filePath string, result *basetypes.ExtractionResult) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguagePHP, result)
	for _, attr := range attrs {
		if attr.name == "" {
			continue
		}
		toNode := basetypes.ToNode{Name: attr.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeAnnotated, Line: attr.line, Vias: []string{basetypes.ViaPHP8Attribute}, Meta: map[string]any{basetypes.MetaAttribute: attr.name, basetypes.MetaRaw: attr.raw}})
		result.AddEdge(edge)
	}
}

func (h *PhpHandler) emitPHPAttributeSemanticEdges(attrs []phpAttribute, fromID string, filePath string, result *basetypes.ExtractionResult) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguagePHP, result)
	for _, attr := range attrs {
		switch attr.name {
		case "AsEventListener":
			eventClass := attr.args["event"]
			if eventClass == "" {
				eventClass = phpExtractNamedAttributeValue(attr.raw, "event")
			}
			if eventClass == "" {
				continue
			}
			toNode := basetypes.ToNode{Name: eventClass, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeConsumes, Line: attr.line, Meta: map[string]any{basetypes.MetaDispatchAttribute: attr.name, basetypes.MetaSymfonyEvent: eventClass}})
			result.AddEdge(edge)
		case "AsMessageHandler":
			messageClass := attr.args["handles"]
			if messageClass == "" {
				messageClass = phpExtractNamedAttributeValue(attr.raw, "handles")
			}
			if messageClass == "" {
				continue
			}
			toNode := basetypes.ToNode{Name: messageClass, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeConsumes, Line: attr.line, Meta: map[string]any{basetypes.MetaDispatchAttribute: attr.name, basetypes.MetaSymfonyMessage: messageClass}})
			result.AddEdge(edge)
		case "ObservedBy":
			observerClass := attr.args[""]
			if observerClass == "" {
				observerClass = phpExtractFirstAttributeValue(attr.raw)
			}
			if observerClass == "" {
				continue
			}
			toNode := basetypes.ToNode{Name: observerClass, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeAnnotated, Line: attr.line, Meta: map[string]any{basetypes.MetaFrameworkAttribute: attr.name, basetypes.MetaLaravelObserver: observerClass}})
			result.AddEdge(edge)
		}
	}
}

func phpExtractNamedAttributeValue(raw string, key string) string {
	needle := key + ":"
	idx := strings.Index(raw, needle)
	if idx < 0 {
		return ""
	}
	value := strings.TrimSpace(raw[idx+len(needle):])
	if comma := strings.Index(value, ","); comma >= 0 {
		value = value[:comma]
	}
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(value, ")]")
	value = strings.TrimSuffix(value, ")")
	value = strings.TrimSuffix(value, "]")
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(value, "::class")
	value = strings.Trim(value, "\"'`")
	return strings.TrimSpace(value)
}

func phpExtractFirstAttributeValue(raw string) string {
	start := strings.Index(raw, "(")
	end := strings.LastIndex(raw, ")")
	if start < 0 || end <= start {
		return ""
	}
	value := strings.TrimSpace(raw[start+1 : end])
	if comma := strings.Index(value, ","); comma >= 0 {
		value = value[:comma]
	}
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(value, "::class")
	value = strings.Trim(value, "\"'`")
	return strings.TrimSpace(value)
}
