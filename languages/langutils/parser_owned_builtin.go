package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"github.com/winezer0/parser/langmeta/stdlib"
)

func (m *parserOwnedNodeMaterializer) parserOwnedTypeNodeID(tn basetypes.ToNode) string {
	lang := nonEmptyString(tn.Language, m.em.Language)
	name := builtinTypeName(lang, tn)
	layer := basetypes.SystemLayerStdlib
	if isBuiltinTypeName(lang, tn.Name) && !isStdTypeName(lang, tn) {
		layer = basetypes.SystemLayerBuiltin
	}
	pkgName := systemPackageName(lang, tn.PkgName, layer)
	toNode := basetypes.ToNode{
		NodeKind:    basetypes.KindType,
		Name:        name,
		PkgName:     pkgName,
		SystemLayer: layer,
		Language:    lang,
		IsResolved:  true,
	}
	id := basetypes.ToNodeIDWithContext(toNode, m.em.Context)
	if !m.seen[id] {
		id = m.addParserOwnedTypeNode(id, name, lang, pkgName, layer)
	}
	return id
}

func (m *parserOwnedNodeMaterializer) addParserOwnedTypeNode(id, name, lang, pkgName string, layer basetypes.SystemLayer) string {
	node := &basetypes.Node{
		ID:                id,
		Kind:              basetypes.KindType,
		Name:              name,
		Language:          lang,
		PkgName:           pkgName,
		SystemLayer:       layer,
		ModuleClass:       basetypes.ModuleStandardLibrary,
		ResolutionState:   basetypes.ResolutionExternal,
		DeclarationOrigin: basetypes.DeclarationSynthetic,
	}
	node = m.em.PrepareNode(node)
	// Parser-owned identities are intentionally file-less; PrepareNode fills the
	// parser file for ordinary declarations, which must not leak into this ID.
	node.FilePath = ""
	node.QualName = ""
	node.PkgName = pkgName
	node.InitNodeID()
	m.em.Result.AddNode(node)
	m.seen[node.ID] = true
	return node.ID
}

func (m *parserOwnedNodeMaterializer) builtinFunctionNodeID(tn basetypes.ToNode) string {
	lang := nonEmptyString(tn.Language, m.em.Language)
	name := builtinFunctionName(nonEmptyString(tn.Method, tn.Name))
	layer := parserOwnedFunctionLayer(lang, name)
	pkgName := systemPackageName(lang, tn.PkgName, layer)
	toNode := basetypes.ToNode{
		NodeKind:    basetypes.KindFunction,
		Name:        name,
		PkgName:     pkgName,
		SystemLayer: layer,
		Language:    lang,
		IsResolved:  true,
	}
	id := basetypes.ToNodeIDWithContext(toNode, m.em.Context)
	if !m.seen[id] {
		id = m.addBuiltinFunctionNode(id, name, lang, pkgName, layer)
	}
	return id
}

func (m *parserOwnedNodeMaterializer) addBuiltinFunctionNode(id, name, lang, pkgName string, layer basetypes.SystemLayer) string {
	node := &basetypes.Node{
		ID:                id,
		Kind:              basetypes.KindFunction,
		Name:              name,
		Language:          lang,
		PkgName:           pkgName,
		SystemLayer:       layer,
		ModuleClass:       basetypes.ModuleStandardLibrary,
		ResolutionState:   basetypes.ResolutionExternal,
		DeclarationOrigin: basetypes.DeclarationSynthetic,
	}
	node = m.em.PrepareNode(node)
	node.FilePath = ""
	node.QualName = ""
	node.PkgName = pkgName
	node.InitNodeID()
	m.em.Result.AddNode(node)
	m.seen[node.ID] = true
	return node.ID
}

func parserOwnedFunctionLayer(language, name string) basetypes.SystemLayer {
	if builtin.IsBuiltin(language, name) {
		return basetypes.SystemLayerBuiltin
	}
	return basetypes.SystemLayerStdlib
}

func systemPackageName(language, pkgName string, layer basetypes.SystemLayer) string {
	if layer != basetypes.SystemLayerStdlib || !stdlib.IsStdLib(language, pkgName) {
		return ""
	}
	return pkgName
}

func isBuiltinTypeEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || tn.Name == "" || !isTypeContextEdge(edge.Kind) {
		return false
	}
	if tn.NodeKind != basetypes.KindType && tn.NodeKind != basetypes.KindFunction {
		return false
	}
	lang := nonEmptyString(tn.Language, fallbackLang)
	return isBuiltinTypeName(lang, tn.Name) || isStdTypeName(lang, tn)
}

func isBuiltinFunctionEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || !isCallContextEdge(edge.Kind) {
		return false
	}
	if tn.NodeKind != basetypes.KindFunction && tn.NodeKind != basetypes.KindMethod {
		return false
	}
	lang := nonEmptyString(tn.Language, fallbackLang)
	name := builtinFunctionName(nonEmptyString(tn.Method, tn.Name))
	return builtin.IsBuiltin(lang, name) || IsParserOwnedFunction(lang, name)
}

func isBuiltinConstructorEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || !isCallContextEdge(edge.Kind) {
		return false
	}
	if tn.NodeKind != basetypes.KindType && tn.NodeKind != basetypes.KindFunction {
		return false
	}
	lang := nonEmptyString(tn.Language, fallbackLang)
	return isBuiltinTypeName(lang, tn.Name)
}

func isStdTypeName(lang string, tn basetypes.ToNode) bool {
	if tn.PkgName != "" && stdlib.IsStdLib(lang, tn.PkgName) {
		return true
	}
	name := strings.TrimPrefix(tn.Name, "*")
	return stdlib.IsStdLib(lang, name)
}

func builtinTypeName(lang string, tn basetypes.ToNode) string {
	if tn.PkgName != "" && tn.Name != "" && !strings.Contains(tn.Name, ".") && !strings.Contains(tn.Name, "::") {
		return tn.PkgName + "." + tn.Name
	}
	name := strings.TrimPrefix(tn.Name, "*")
	if normalized, ok := normalizedBuiltinTypeName(lang, name); ok {
		return normalized
	}
	return name
}

func isBuiltinTypeName(lang, name string) bool {
	values := builtinTypeNames[lang]
	if values == nil {
		return false
	}
	_, ok := normalizedBuiltinTypeName(lang, name)
	return ok
}

func normalizedBuiltinTypeName(lang, name string) (string, bool) {
	values := builtinTypeNames[lang]
	if values == nil {
		return "", false
	}
	name = strings.TrimSpace(strings.TrimPrefix(name, "*"))
	if values[name] {
		return name, true
	}
	if normalized, ok := normalizedSequenceTypeName(values, name); ok {
		return normalized, true
	}
	if normalized, ok := normalizedGenericTypeName(values, name); ok {
		return normalized, true
	}
	if normalized, ok := normalizedBuiltinSequence(values, name); ok {
		return normalized, true
	}
	if idx := strings.LastIndexByte(name, ' '); idx >= 0 {
		base := strings.TrimSpace(name[idx+1:])
		if values[base] {
			return base, true
		}
	}
	if lang == basetypes.LanguageGo && strings.HasPrefix(name, "chan ") {
		base := strings.TrimSpace(strings.TrimPrefix(name, "chan "))
		if values[base] {
			return name, true
		}
	}
	return "", false
}

func normalizedBuiltinSequence(values map[string]bool, name string) (string, bool) {
	parts := strings.Fields(name)
	if len(parts) < 2 {
		return "", false
	}
	for _, part := range parts {
		if !values[part] {
			return "", false
		}
	}
	return strings.Join(parts, " "), true
}

func normalizedGenericTypeName(values map[string]bool, name string) (string, bool) {
	idx := strings.IndexByte(name, '<')
	if idx <= 0 || !strings.HasSuffix(name, ">") {
		return "", false
	}
	base := strings.TrimSpace(name[:idx])
	if values[base] {
		return name, true
	}
	return "", false
}

func normalizedSequenceTypeName(values map[string]bool, name string) (string, bool) {
	if strings.HasSuffix(name, "[]") {
		base := strings.TrimSuffix(name, "[]")
		return name, values[base]
	}
	if strings.HasPrefix(name, "[]") {
		base := strings.TrimPrefix(name, "[]")
		return name, values[base]
	}
	return "", false
}
