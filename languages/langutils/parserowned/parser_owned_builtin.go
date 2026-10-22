package parserowned

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"github.com/winezer0/parser/langmeta/system"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/tsemitter"
)

func (m *parserOwnedNodeMaterializer) parserOwnedTypeNodeID(tn basetypes.ToNode) string {
	lang := nonEmptyString(tn.Language, m.em.Language)
	name := parserOwnedTypeName(lang, tn)
	layer := parserOwnedTypeLayer(lang, tn)
	pkgName := parserOwnedPackageName(tn.PkgName, layer)
	qualName := tn.QualName
	if global, ok := lookupStdGlobalType(lang, tn); ok && layer == basetypes.SystemLayerStdlib {
		pkgName = global.PackagePath
		qualName = global.CanonicalName
	}
	toNode := basetypes.ToNode{
		NodeKind:    basetypes.KindType,
		Name:        name,
		PkgName:     pkgName,
		QualName:    qualName,
		SystemLayer: layer,
		Language:    lang,
		IsResolved:  true,
	}
	id := m.em.ToNodeID(toNode)
	if !m.seen[id] {
		id = m.addParserOwnedTypeNode(id, name, lang, pkgName, qualName, layer)
	}
	return id
}

func (m *parserOwnedNodeMaterializer) addParserOwnedTypeNode(id, name, lang, pkgName, qualName string, layer basetypes.SystemLayer) string {
	node := m.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
		ID: id, Kind: basetypes.KindType, Name: name, Language: lang,
		PkgName: pkgName, SystemLayer: layer, ModuleClass: basetypes.ModuleStandardLibrary,
		ResolutionState: basetypes.ResolutionExternal, DeclarationOrigin: basetypes.DeclarationSynthetic,
	})
	// Parser-owned identities are intentionally file-less; NodeEmitter fills the
	// parser file for ordinary declarations, which must not leak into this ID.
	node.FilePath = ""
	node.QualName = qualName
	if node.QualName == "" && pkgName != "" {
		node.QualName = system.CanonicalName(lang, pkgName, name)
	}
	node.PkgName = pkgName
	node.InitNodeID()
	m.em.Result.AddNode(node)
	m.seen[node.ID] = true
	return node.ID
}

func (m *parserOwnedNodeMaterializer) parserOwnedFunctionNodeID(tn basetypes.ToNode) string {
	lang := nonEmptyString(tn.Language, m.em.Language)
	name := callsutils.BuiltinFunctionName(nonEmptyString(tn.Method, tn.Name))
	layer := parserOwnedFunctionLayer(lang, tn, name)
	pkgName := ""
	qualName := ""
	if tn.SystemLayer == basetypes.SystemLayerStdlib {
		pkgName = tn.PkgName
		qualName = tn.QualName
	} else {
		pkgName = parserOwnedPackageName(tn.PkgName, layer)
	}
	if global, ok := lookupVisibleStdGlobal(lang, tn, name, basetypes.KindFunction); ok && layer == basetypes.SystemLayerStdlib {
		pkgName = global.PackagePath
	}
	toNode := basetypes.ToNode{
		NodeKind:    basetypes.KindFunction,
		Name:        name,
		PkgName:     pkgName,
		QualName:    qualName,
		SystemLayer: layer,
		Language:    lang,
		IsResolved:  true,
	}
	if layer == basetypes.SystemLayerBuiltin {
		toNode.ArgCount, _ = builtin.LookupArity(lang, name, basetypes.KindFunction)
	}
	id := m.em.ToNodeID(toNode)
	if !m.seen[id] {
		id = m.addParserOwnedFunctionNode(id, name, lang, pkgName, qualName, layer)
	}
	return id
}

func (m *parserOwnedNodeMaterializer) addParserOwnedFunctionNode(id, name, lang, pkgName, qualName string, layer basetypes.SystemLayer) string {
	node := m.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
		ID: id, Kind: basetypes.KindFunction, Name: name, Language: lang,
		PkgName: pkgName, SystemLayer: layer, ModuleClass: basetypes.ModuleStandardLibrary,
		ResolutionState: basetypes.ResolutionExternal, DeclarationOrigin: basetypes.DeclarationSynthetic,
		ArgCount: basetypes.ToNodeFromID(id).ArgCount,
	})
	node.FilePath = ""
	node.QualName = qualName
	node.PkgName = pkgName
	node.InitNodeID()
	m.em.Result.AddNode(node)
	m.seen[node.ID] = true
	return node.ID
}

func parserOwnedFunctionLayer(language string, tn basetypes.ToNode, name string) basetypes.SystemLayer {
	if isBuiltinFunctionName(language, tn, name) {
		return basetypes.SystemLayerBuiltin
	}
	return basetypes.SystemLayerStdlib
}

func parserOwnedPackageName(pkgName string, layer basetypes.SystemLayer) string {
	if layer != basetypes.SystemLayerStdlib {
		return ""
	}
	return pkgName
}

func isBuiltinTypeEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || tn.Name == "" || !isTypeContextEdge(edge.Kind) {
		return false
	}
	if tn.NodeKind != basetypes.KindType {
		return false
	}
	lang := nonEmptyString(tn.Language, fallbackLang)
	return isParserOwnedTypeName(lang, tn.Name) || isStdTypeName(lang, tn)
}

func isBuiltinFunctionEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || !isCallContextEdge(edge.Kind) {
		return false
	}
	if tn.NodeKind != basetypes.KindFunction {
		return false
	}
	tn.Language = nonEmptyString(tn.Language, fallbackLang)
	return system.ResolveBuiltinCall(tn, edge, false).Resolved()
}

func isBuiltinFunctionName(lang string, tn basetypes.ToNode, name string) bool {
	candidates := []string{name}
	if tn.Method != "" {
		if tn.TypeName != "" {
			candidates = append(candidates, tn.TypeName+"."+tn.Method)
		}
		if tn.PkgName != "" && tn.PkgName != "*" {
			candidates = append(candidates, tn.PkgName+"."+tn.Method)
		}
		candidates = append(candidates, "*."+tn.Method)
	}
	for _, candidate := range candidates {
		decision := system.Resolve(system.ResolveRequest{Language: lang, Name: candidate, Kind: basetypes.KindFunction})
		if decision.Resolved() && decision.Result.Layer == basetypes.SystemLayerBuiltin {
			return true
		}
		decision = system.Resolve(system.ResolveRequest{Language: lang, Name: candidate, Kind: basetypes.KindMethod})
		if decision.Resolved() && decision.Result.Layer == basetypes.SystemLayerBuiltin {
			return true
		}
	}
	return false
}

func isBuiltinConstructorEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || !isCallContextEdge(edge.Kind) {
		return false
	}
	if tn.NodeKind != basetypes.KindType && tn.NodeKind != basetypes.KindFunction {
		return false
	}
	lang := nonEmptyString(tn.Language, fallbackLang)
	return isParserOwnedTypeName(lang, tn.Name)
}

func isStdTypeName(lang string, tn basetypes.ToNode) bool {
	// An explicitly package-qualified type is parser-owned even when the
	// catalog does not enumerate every standard-library declaration.
	if tn.PkgName != "" && system.ClassifyPackage(lang, tn.PkgName) == basetypes.SystemLayerStdlib {
		return true
	}
	_, ok := lookupStdGlobalType(lang, tn)
	return ok
}

func parserOwnedTypeName(lang string, tn basetypes.ToNode) string {
	if tn.PkgName != "" {
		if system.Resolve(system.ResolveRequest{Language: lang, Name: catalogTypeBase(tn.Name), Kind: basetypes.KindType, Qualifier: tn.PkgName}).Resolved() {
			return strings.TrimPrefix(tn.Name, "*")
		}
	}
	if tn.PkgName != "" && tn.Name != "" && !strings.Contains(tn.Name, ".") && !strings.Contains(tn.Name, "::") {
		return tn.PkgName + "." + tn.Name
	}
	name := strings.TrimPrefix(tn.Name, "*")
	if normalized, ok := normalizedParserOwnedTypeName(lang, name); ok {
		return normalized
	}
	return name
}

func isParserOwnedTypeName(lang, name string) bool {
	_, ok := normalizedParserOwnedTypeName(lang, name)
	return ok
}

func normalizedParserOwnedTypeName(lang, name string) (string, bool) {
	name = strings.TrimSpace(strings.TrimPrefix(name, "*"))
	if isCataloguedBuiltinType(lang, name) {
		return name, true
	}
	if normalized, ok := normalizedSequenceTypeName(lang, name); ok {
		return normalized, true
	}
	if normalized, ok := normalizedGenericTypeName(lang, name); ok {
		return normalized, true
	}
	if normalized, ok := normalizedTypeSequence(lang, name); ok {
		return normalized, true
	}
	if idx := strings.LastIndexByte(name, ' '); idx >= 0 {
		base := strings.TrimSpace(name[idx+1:])
		if isCataloguedBuiltinType(lang, base) {
			return base, true
		}
	}
	if lang == basetypes.LanguageGo && strings.HasPrefix(name, "chan ") {
		base := strings.TrimSpace(strings.TrimPrefix(name, "chan "))
		if isCataloguedBuiltinType(lang, base) {
			return name, true
		}
	}
	return "", false
}

// isCataloguedBuiltinType queries the authoritative context-free type catalog.
func isCataloguedBuiltinType(lang, name string) bool {
	return system.Resolve(system.ResolveRequest{Language: lang, Name: name, Kind: basetypes.KindType}).Resolved()
}

// isStdGlobal reports whether source evidence makes a standard-library symbol visible.
func isStdGlobal(lang string, tn basetypes.ToNode, name string, kind basetypes.NodeKind) bool {
	_, ok := lookupVisibleStdGlobal(lang, tn, name, kind)
	return ok
}

// parserOwnedTypeLayer determines the system layer from exact catalog evidence.
func parserOwnedTypeLayer(lang string, tn basetypes.ToNode) basetypes.SystemLayer {
	if isStdTypeName(lang, tn) {
		return basetypes.SystemLayerStdlib
	}
	if _, ok := lookupStdGlobalType(lang, tn); ok {
		return basetypes.SystemLayerStdlib
	}
	if isParserOwnedTypeName(lang, tn.Name) {
		return basetypes.SystemLayerBuiltin
	}
	return basetypes.SystemLayerStdlib
}

// lookupStdGlobalType resolves the catalog identity for a normalized type shape.
func lookupStdGlobalType(lang string, tn basetypes.ToNode) (system.ResolveResult, bool) {
	return lookupVisibleStdGlobal(lang, tn, catalogTypeBase(tn.Name), basetypes.KindType)
}

// lookupVisibleStdGlobal applies qualifier and import evidence from the target.
func lookupVisibleStdGlobal(lang string, tn basetypes.ToNode, name string, kind basetypes.NodeKind) (system.ResolveResult, bool) {
	qualifier := tn.PkgName
	if qualifier == "" {
		if index := strings.LastIndex(name, "::"); index > 0 {
			qualifier = name[:index]
		}
	}
	if qualifier != "" {
		name = strings.TrimPrefix(name, qualifier+"::")
		name = strings.TrimPrefix(name, qualifier+".")
	}
	decision := system.Resolve(system.ResolveRequest{Language: lang, Name: name, Kind: kind, Qualifier: qualifier})
	return decision.Result, decision.Resolved() && decision.Result.Layer == basetypes.SystemLayerStdlib
}

// catalogTypeBase removes source-level wrappers before exact catalog lookup.
func catalogTypeBase(name string) string {
	name = strings.TrimSpace(strings.TrimPrefix(name, "*"))
	name = strings.TrimPrefix(name, "chan ")
	name = strings.TrimPrefix(name, "[]")
	name = strings.TrimSuffix(name, "[]")
	if index := strings.IndexByte(name, '<'); index > 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, ' '); index >= 0 {
		name = name[index+1:]
	}
	return strings.TrimSpace(name)
}

func normalizedTypeSequence(lang, name string) (string, bool) {
	parts := strings.Fields(name)
	if len(parts) < 2 {
		return "", false
	}
	for _, part := range parts {
		if !isCataloguedBuiltinType(lang, part) {
			return "", false
		}
	}
	return strings.Join(parts, " "), true
}

func normalizedGenericTypeName(lang, name string) (string, bool) {
	idx := strings.IndexByte(name, '<')
	if idx <= 0 || !strings.HasSuffix(name, ">") {
		return "", false
	}
	base := strings.TrimSpace(name[:idx])
	if isCataloguedBuiltinType(lang, base) {
		return name, true
	}
	return "", false
}

func normalizedSequenceTypeName(lang, name string) (string, bool) {
	if strings.HasSuffix(name, "[]") {
		base := strings.TrimSuffix(name, "[]")
		return name, isCataloguedBuiltinType(lang, base)
	}
	if strings.HasPrefix(name, "[]") {
		base := strings.TrimPrefix(name, "[]")
		return name, isCataloguedBuiltinType(lang, base)
	}
	return "", false
}
