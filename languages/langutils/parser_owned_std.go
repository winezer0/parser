package langutils

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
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

type knownStdSymbolKey struct {
	lang string
	pkg  string
	name string
}

var goQueryGetSymbol = knownStdSymbol{
	Lang:     basetypes.LanguageGo,
	Pkg:      goPkgNetURL,
	TypeName: goTypeURLVals,
	Name:     goMethodGet,
	Kind:     basetypes.KindMethod,
}

var knownStdSymbols = map[knownStdSymbolKey]knownStdSymbol{
	{lang: basetypes.LanguageGo, pkg: goPkgTime, name: goVarUTC}: {
		Lang: basetypes.LanguageGo,
		Pkg:  goPkgTime,
		Name: goVarUTC,
		Kind: basetypes.KindVariable,
	},
}

func (m *parserOwnedNodeMaterializer) knownStdSymbolNodeID(sym knownStdSymbol) string {
	toNode := basetypes.ToNode{
		NodeKind:   sym.Kind,
		Name:       sym.Name,
		PkgName:    sym.Pkg,
		TypeName:   sym.TypeName,
		Language:   sym.Lang,
		IsResolved: true,
	}
	basetypes.ApplyParserContextToToNode(&toNode, m.em.Context)
	id := toNode.ToNodeID()
	if !m.seen[id] {
		m.addStdSymbolNode(id, sym)
	}
	return id
}

func (m *parserOwnedNodeMaterializer) stdPackageSymbolNodeID(tn basetypes.ToNode) string {
	lang := nonEmptyString(tn.Language, m.em.Language)
	name := builtinFunctionName(nonEmptyString(tn.Method, tn.Name))
	sym := knownStdSymbol{Lang: lang, Pkg: tn.PkgName, TypeName: tn.TypeName, Name: name, Kind: stdPackageSymbolKind(tn.NodeKind)}
	if known, ok := lookupKnownStdSymbol(tn); ok {
		sym = known
	}
	return m.knownStdSymbolNodeID(sym)
}

func (m *parserOwnedNodeMaterializer) addStdSymbolNode(id string, sym knownStdSymbol) {
	node := &basetypes.Node{
		ID:       id,
		Kind:     sym.Kind,
		Name:     sym.Name,
		Language: sym.Lang,
		PkgName:  sym.Pkg,
		TypeName: sym.TypeName,
		Meta: map[string]any{
			basetypes.MetaSource:        basetypes.SourceStd,
			basetypes.MetaResolverScope: basetypes.ResolverScopeBuiltin,
		},
	}
	basetypes.ApplyParserContextToNode(node, m.em.Context)
	node.UpdateQualName(sym.Name, sym.Kind)
	m.em.Result.AddNode(node)
	m.seen[id] = true
}

func isKnownStdSymbolEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || edge.Kind != basetypes.EdgeArgOf {
		return false
	}
	return knownStdSymbolExists(tn, fallbackLang)
}

func isStdPackageSymbolEndpoint(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool {
	if edge == nil || (edge.Kind != basetypes.EdgeCalls && edge.Kind != basetypes.EdgeReturnsTo) {
		return false
	}
	if tn.PkgName == "" || tn.Name == "" {
		return false
	}
	if tn.NodeKind != basetypes.KindFunction && tn.NodeKind != basetypes.KindMethod {
		return false
	}
	lang := nonEmptyString(tn.Language, fallbackLang)
	return stdlib.IsStdLib(lang, tn.PkgName)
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
	name := builtinFunctionName(nonEmptyString(tn.Method, tn.Name))
	sym, ok := knownStdSymbols[knownStdSymbolKey{lang: lang, pkg: tn.PkgName, name: name}]
	return sym, ok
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
