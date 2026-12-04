package parserowned

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/system"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/tsemitter"
)

const (
	goPkgNetURL      = "net/url"
	goPkgTime        = "time"
	goTypeURLVals    = "Values"
	goMethodGet      = "Get"
	goVarUTC         = "UTC"
	semanticQueryGet = "query_get"
)

type knownStdSymbol struct {
	Lang     string
	Pkg      string
	TypeName string
	Name     string
	Kind     basetypes.NodeKind
}

// lookupGoQueryGetSymbol resolves the query getter from standard-library metadata.
func lookupGoQueryGetSymbol() (knownStdSymbol, bool) {
	decision := system.Resolve(system.ResolveRequest{
		Language: basetypes.LanguageGo, Package: goPkgNetURL, Receiver: goTypeURLVals,
		Name: goMethodGet, Kind: basetypes.KindMethod,
	})
	if !decision.Resolved() {
		return knownStdSymbol{}, false
	}
	method := decision.Result
	return knownStdSymbol{Lang: basetypes.LanguageGo, Pkg: method.PackagePath, TypeName: method.ReceiverType, Name: method.Name, Kind: method.Kind}, true
}

func (m *parserOwnedNodeMaterializer) knownStdSymbolNodeID(sym knownStdSymbol) string {
	toNode := basetypes.ToNode{
		NodeKind:    sym.Kind,
		Name:        sym.Name,
		PkgName:     sym.Pkg,
		SystemLayer: basetypes.SystemLayerStdlib,
		TypeName:    sym.TypeName,
		Language:    sym.Lang,
		IsResolved:  true,
	}
	// A catalog proof must produce the same qualified identity used by graph
	// persistence, including package variables without receiver types. Clearing
	// it rejects the entire file (TestStdGlobalEndpointsKeepCanonicalIdentity).
	toNode = basetypes.CanonicalExternalTarget(toNode)
	id := m.em.ToNodeID(toNode)
	if !m.seen[id] {
		id = m.addStdSymbolNode(id, toNode)
	}
	return id
}

func (m *parserOwnedNodeMaterializer) stdPackageSymbolNodeID(tn basetypes.ToNode) string {
	lang := nonEmptyString(tn.Language, m.em.Language)
	name := callsutils.BuiltinFunctionName(nonEmptyString(tn.Method, tn.Name))
	sym := knownStdSymbol{Lang: lang, Pkg: tn.PkgName, TypeName: tn.TypeName, Name: name, Kind: stdPackageSymbolKind(tn.NodeKind)}
	if known, ok := lookupKnownStdSymbol(tn); ok {
		sym = known
	}
	return m.knownStdSymbolNodeID(sym)
}

// addStdSymbolNode retains the proven catalog identity instead of rebuilding it from partial fields.
func (m *parserOwnedNodeMaterializer) addStdSymbolNode(id string, target basetypes.ToNode) string {
	node := m.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
		ID: id, Kind: target.NodeKind, Name: target.Name, Language: target.Language, PkgName: target.PkgName,
		SystemLayer: target.SystemLayer, TypeName: target.TypeName, QualName: target.QualName,
		ModuleClass: basetypes.ModuleStandardLibrary, ResolutionState: basetypes.ResolutionExternal,
		DeclarationOrigin: basetypes.DeclarationSynthetic,
	})
	node.FilePath = ""
	node.QualName = target.QualName
	node.InitNodeID()
	m.em.Result.AddNode(node)
	m.seen[node.ID] = true
	return node.ID
}

func isKnownStdSymbolEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || edge.Kind != basetypes.EdgeArgOf {
		return false
	}
	return knownStdSymbolExists(tn, fallbackLang)
}

func isGoQueryGetEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
		return false
	}
	if nonEmptyString(tn.Language, fallbackLang) != basetypes.LanguageGo {
		return false
	}
	if tn.NodeKind != basetypes.KindMethod || tn.Name != goMethodGet {
		return false
	}
	return metaString(edge.Meta, basetypes.MetaSemanticCategory) == semanticQueryGet
}

func lookupKnownStdSymbol(tn basetypes.ToNode) (knownStdSymbol, bool) {
	lang := tn.Language
	name := callsutils.BuiltinFunctionName(nonEmptyString(tn.Method, tn.Name))
	decision := system.Resolve(system.ResolveRequest{Language: lang, Name: name, Kind: basetypes.KindVariable, Qualifier: tn.PkgName})
	if !decision.Resolved() || decision.Result.Layer != basetypes.SystemLayerStdlib {
		return knownStdSymbol{}, false
	}
	variable := decision.Result
	return knownStdSymbol{Lang: lang, Pkg: variable.PackagePath, Name: variable.Name, Kind: basetypes.KindVariable}, true
}

func knownStdSymbolExists(tn basetypes.ToNode, fallbackLang string) bool {
	tn.Language = nonEmptyString(tn.Language, fallbackLang)
	_, ok := lookupKnownStdSymbol(tn)
	return ok
}

func stdPackageSymbolKind(fallback basetypes.NodeKind) basetypes.NodeKind {
	if fallback == basetypes.KindMethod {
		return basetypes.KindMethod
	}
	return basetypes.KindFunction
}

func metaString(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	value, _ := meta[key].(string)
	return value
}
