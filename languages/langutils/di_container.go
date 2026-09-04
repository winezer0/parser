package langutils

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"gopkg.in/yaml.v3"
)

func DIContainerShortName(fqcn string) string {
	s := strings.TrimSpace(fqcn)
	s = strings.TrimPrefix(s, "@")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if i := strings.LastIndexAny(s, "\\."); i >= 0 && i+1 < len(s) {
		return s[i+1:]
	}
	return s
}

func LooksLikeClassFQCN(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "%") || strings.HasPrefix(s, "!") {
		return false
	}
	return true
}

func IsSymfonyServicesYAML(root *yaml.Node) bool {
	if root == nil || root.Kind != yaml.MappingNode {
		return false
	}
	svc := yamlMappingGet(root, "services")
	if svc == nil || svc.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(svc.Content); i += 2 {
		key := strings.TrimSpace(svc.Content[i].Value)
		if strings.Contains(key, `\`) || key == "_defaults" || key == "_instanceof" {
			return true
		}
	}
	return false
}

func ExtractSymfonyServicesYAML(filePath, fileID string, src []byte, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) bool {
	em := tsemitter.NewNodeEmitter(nil, filePath, fileID, "", result)
	em.Context = pc
	dec := yaml.NewDecoder(bytes.NewReader(src))
	recognised := false
	for {
		var doc yaml.Node
		if err := dec.Decode(&doc); err != nil {
			break
		}
		root := yamlDocumentMapping(&doc)
		if !IsSymfonyServicesYAML(root) {
			continue
		}
		recognised = true
		services := yamlMappingGet(root, "services")
		emitSymfonyServiceBindings(filePath, fileID, services, em)
	}
	return recognised
}

func emitSymfonyServiceBindings(filePath, fileID string, services *yaml.Node, em *tsemitter.NodeEmitter) {
	if services == nil || services.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(services.Content); i += 2 {
		keyNode := services.Content[i]
		valNode := services.Content[i+1]
		if keyNode == nil {
			continue
		}
		serviceID := strings.TrimSpace(keyNode.Value)
		if serviceID == "" {
			continue
		}
		switch serviceID {
		case "_defaults", "_instanceof":
			continue
		}
		line := keyNode.Line
		if line <= 0 {
			line = 1
		}
		impl := symfonyBindingTarget(valNode)
		if impl == "" || !LooksLikeClassFQCN(impl) {
			continue
		}
		if !LooksLikeClassFQCN(serviceID) {
			continue
		}
		if serviceID == impl {
			continue
		}
		emitDIProvides(em, fileID, filePath, line, serviceID, impl, "symfony")
	}
}

func symfonyBindingTarget(val *yaml.Node) string {
	if val == nil {
		return ""
	}
	switch val.Kind {
	case yaml.ScalarNode:
		if val.Tag == "!!null" {
			return ""
		}
		return strings.TrimSpace(val.Value)
	case yaml.MappingNode:
		if c := yamlScalarOf(yamlMappingGet(val, "class")); c != "" {
			return strings.TrimSpace(c)
		}
		if a := yamlScalarOf(yamlMappingGet(val, "alias")); a != "" {
			return strings.TrimSpace(a)
		}
	}
	return ""
}

func IsSpringBeansXML(src []byte) bool {
	head := src
	const headCap = 8 * 1024
	if len(head) > headCap {
		head = head[:headCap]
	}
	lower := bytes.ToLower(head)
	if bytes.Contains(lower, []byte("springframework.org/schema/beans")) ||
		bytes.Contains(lower, []byte("springframework.org/dtd/spring-beans")) {
		return true
	}
	if bytes.Contains(lower, []byte("<beans")) && bytes.Contains(lower, []byte("<bean")) {
		return true
	}
	return false
}

type springBean struct {
	id       string
	class    string
	line     int
	ctorRefs []string
	propRefs []string
}

func ParseSpringBeans(src []byte, filePath string) []springBean {
	dec := xml.NewDecoder(bytes.NewReader(src))
	dec.Strict = false
	var beans []springBean
	var cur *springBean

	flush := func() {
		if cur != nil {
			beans = append(beans, *cur)
			cur = nil
		}
	}

	clampOffset := func(offset int64, length int) int64 {
		if offset < 0 {
			return 0
		}
		if offset > int64(length) {
			return int64(length)
		}
		return offset
	}

	for {
		tok, err := dec.Token()
		if err == io.EOF || err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch strings.ToLower(t.Name.Local) {
			case "bean":
				flush()
				b := springBean{
					id:    xmlAttr(t, "id"),
					class: xmlAttr(t, "class"),
				}
				if b.id == "" {
					b.id = xmlAttr(t, "name")
				}
				b.line = 1 + bytes.Count(src[:clampOffset(dec.InputOffset(), len(src))], []byte{'\n'})
				cur = &b
			case "constructor-arg":
				if cur != nil {
					if ref := xmlAttr(t, "ref"); ref != "" {
						cur.ctorRefs = append(cur.ctorRefs, ref)
					}
				}
			case "property":
				if cur != nil {
					if ref := xmlAttr(t, "ref"); ref != "" {
						cur.propRefs = append(cur.propRefs, ref)
					}
				}
			}
		case xml.EndElement:
			if strings.ToLower(t.Name.Local) == "bean" {
				flush()
			}
		}
	}
	flush()
	return beans
}

func EmitSpringBeanBindings(filePath, fileID string, beans []springBean, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	em := tsemitter.NewNodeEmitter(nil, filePath, fileID, "", result)
	em.Context = pc
	byID := make(map[string]springBean, len(beans))
	for _, b := range beans {
		if b.id != "" {
			byID[b.id] = b
		}
	}

	emitted := make(map[string]struct{})
	bind := func(iface, impl string, line int) {
		if iface == "" || impl == "" || iface == impl {
			return
		}
		if !LooksLikeClassFQCN(iface) || !LooksLikeClassFQCN(impl) {
			return
		}
		key := iface + "->" + impl
		if _, dup := emitted[key]; dup {
			return
		}
		emitted[key] = struct{}{}
		if line <= 0 {
			line = 1
		}
		emitDIProvides(em, fileID, filePath, line, iface, impl, "spring")
	}

	for _, b := range beans {
		if b.id != "" && b.class != "" && b.id != b.class {
			bind(b.id, b.class, b.line)
		}
		for _, ref := range append(append([]string{}, b.ctorRefs...), b.propRefs...) {
			target, ok := byID[ref]
			if !ok || target.class == "" {
				continue
			}
			if target.id != target.class {
				bind(target.id, target.class, target.line)
			}
		}
	}
}

func emitDIProvides(em *tsemitter.NodeEmitter, fileID, filePath string, line int, ifaceFQCN, implFQCN, source string) {
	implShort := DIContainerShortName(implFQCN)
	if implShort == "" {
		return
	}
	ifaceShort := DIContainerShortName(ifaceFQCN)
	edge := em.Edge(tsemitter.EdgeSpec{
		From: fileID,
		To:   basetypes.ToNode{NodeKind: basetypes.KindType, Name: implShort, IsResolved: false},
		Kind: basetypes.EdgeProvides, SourceFile: filePath, Line: line,
		Origin: basetypes.OriginASTInferred, Meta: map[string]any{
			basetypes.MetaBinding:       "useClass",
			basetypes.MetaProvidesFor:   ifaceShort,
			basetypes.MetaDI:            source,
			basetypes.MetaInterfaceFQCN: diNormalizeFQCN(ifaceFQCN),
			basetypes.MetaImplFQCN:      diNormalizeFQCN(implFQCN),
		},
	})
	em.Result.AddEdge(edge)
}

func diNormalizeFQCN(fqcn string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(fqcn), "@"))
}

func xmlAttr(se xml.StartElement, local string) string {
	for _, a := range se.Attr {
		if a.Name.Local == local {
			return strings.TrimSpace(a.Value)
		}
	}
	return ""
}

func yamlMappingGet(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i] != nil && strings.TrimSpace(node.Content[i].Value) == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func yamlDocumentMapping(doc *yaml.Node) *yaml.Node {
	if doc == nil {
		return nil
	}
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return doc.Content[0]
	}
	return doc
}

func yamlScalarOf(node *yaml.Node) string {
	if node == nil || node.Kind != yaml.ScalarNode {
		return ""
	}
	return node.Value
}
