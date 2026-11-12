package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta"
	"github.com/winezer0/parser/langmeta/externalapi"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/tsemitter"
)

type goChainType struct {
	packagePath string
	name        string
}

// applyGoReceiverType supplements receiver_type metadata for selector calls.
func applyGoReceiverType(spec *tsemitter.EdgeSpec, call goDeferredCall, context goAdvancedCallCtx) {
	if !call.isSelector {
		return
	}
	if stampGoKnownReceiverType(spec, call.receiverType, context) {
		return
	}
	if receiverType := goMethodExpressionType(call, context); receiverType != "" && stampGoKnownReceiverType(spec, receiverType, context) {
		return
	}
	if receiverType, ok := context.lookupRecvType(context.callerID, call.receiver); ok && stampGoKnownReceiverType(spec, receiverType, context) {
		return
	}
	if fieldType := goReceiverFieldCallType(call.receiver, context); fieldType != "" {
		basetypes.StampReceiverTypeEvidence(ensureGoEdgeSpecMeta(spec), context.em.Result, fieldType, basetypes.ReceiverEvidenceTyped)
		return
	}
	if !strings.Contains(call.receiver, ".") && !strings.Contains(call.receiver, "(") {
		return
	}
	if factory, ok := goStdlibChainFactory(call.receiver, context.imports); ok {
		meta := ensureGoEdgeSpecMeta(spec)
		resultPackage, resultName := langmeta.ReceiverIdentity(basetypes.LanguageGo, factory.PackagePath, langmeta.ReturnTypeAt(factory.ReturnTypes, 0))
		basetypes.StampReceiverTypeEvidence(meta, context.em.Result, resultName, basetypes.ReceiverEvidenceTyped)
		meta[basetypes.MetaImportPath] = resultPackage
		return
	}
	composed := composeGoCallTypeEnv(context.tenv, context.paramsByFunc[context.callerID])
	if chain, ok := resolveGoStdlibChainType(call.receiver, composed, context.imports); ok {
		meta := ensureGoEdgeSpecMeta(spec)
		basetypes.StampReceiverTypeEvidence(meta, context.em.Result, chain.name, basetypes.ReceiverEvidenceTyped)
		if chain.packagePath != "" {
			meta[basetypes.MetaImportPath] = chain.packagePath
		}
		return
	}
	if asserted, suffix, ok := goAssertedChainPrefix(call.receiver, context.imports); ok && suffix != "" {
		if chainType := callsutils.ResolveChainType(asserted.name+suffix, composed, context.em.Result); chainType != "" {
			basetypes.StampReceiverTypeEvidence(ensureGoEdgeSpecMeta(spec), context.em.Result, chainType, basetypes.ReceiverEvidenceNone)
			return
		}
	}
	if chainType := callsutils.ResolveChainType(call.receiver, composed, context.em.Result); chainType != "" {
		basetypes.StampReceiverTypeEvidence(ensureGoEdgeSpecMeta(spec), context.em.Result, chainType, basetypes.ReceiverEvidenceNone)
	}
}

// goMethodExpressionType returns the type used by a Go method expression,
// preserving a visible value binding when it shadows the type name.
func goMethodExpressionType(call goDeferredCall, context goAdvancedCallCtx) string {
	if context.em == nil || context.em.Result == nil {
		return ""
	}
	raw := strings.TrimSpace(call.receiver)
	name := ""
	if strings.HasPrefix(raw, "(*") && strings.HasSuffix(raw, ")") {
		name = normalizeGoTypeName(strings.TrimSuffix(strings.TrimPrefix(raw, "(*"), ")"))
	} else if !strings.ContainsAny(raw, ".()[]") {
		name = normalizeGoTypeName(raw)
	}
	if name == "" {
		return ""
	}
	if boundType, bound := context.lookupRecvType(context.callerID, name); bound {
		return normalizeGoTypeName(boundType)
	}
	for _, node := range context.em.Result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == name {
			return name
		}
	}
	return ""
}

func stampGoKnownReceiverType(spec *tsemitter.EdgeSpec, receiverType string, context goAdvancedCallCtx) bool {
	if receiverType == "" {
		return false
	}
	rawType := strings.TrimSpace(receiverType)
	normalized := normalizeGoTypeName(receiverType)
	if normalized == "" {
		normalized = receiverType
	}
	meta := ensureGoEdgeSpecMeta(spec)
	basetypes.StampReceiverTypeEvidence(meta, context.em.Result, normalized, basetypes.ReceiverEvidenceTyped)
	if parsed, ok := parseGoDeclaredType(rawType, context.imports); ok && strings.Contains(parsed.packagePath, "/") {
		meta[basetypes.MetaImportPath] = parsed.packagePath
		return true
	}
	if dot := strings.IndexByte(rawType, '.'); dot > 0 {
		if packagePath := context.imports[strings.TrimSpace(rawType[:dot])]; packagePath != "" {
			meta[basetypes.MetaImportPath] = packagePath
			return true
		}
	}
	if packagePath := uniqueGoCatalogTypePackage(context.imports, normalized); packagePath != "" {
		meta[basetypes.MetaImportPath] = packagePath
	}
	return true
}

// resolveGoStdlibChainType resolves a selector receiver through typed locals
// and exact standard-library or dependency catalog members.
func resolveGoStdlibChainType(expression string, tenv typeEnv, imports map[string]string) (goChainType, bool) {
	if asserted, ok := goAssertedChainType(expression, imports); ok {
		return asserted, true
	}
	cleaned := stripGoChainArguments(expression)
	parts := strings.Split(cleaned, ".")
	if len(parts) == 0 || parts[0] == "" {
		return goChainType{}, false
	}
	current, next, ok := goChainBaseType(parts, expression, tenv, imports)
	if !ok {
		return goChainType{}, false
	}
	for _, member := range parts[next:] {
		if member == "" {
			return goChainType{}, false
		}
		if fieldType, found := lookupGoCatalogFieldType(current, member); found {
			current, ok = parseGoCatalogType(fieldType)
			if !ok {
				return goChainType{}, false
			}
			continue
		}
		returnType, found := lookupGoCatalogMethodReturn(current, member)
		if !found || returnType == "" {
			return goChainType{}, false
		}
		resultPackage, resultName := langmeta.ReceiverIdentity(basetypes.LanguageGo, current.packagePath, returnType)
		if resultName == "" {
			return goChainType{}, false
		}
		current = goChainType{packagePath: resultPackage, name: resultName}
	}
	return current, true
}

// goAssertedChainType extracts the concrete type from the final Go type assertion in a receiver expression.
func goAssertedChainType(expression string, imports map[string]string) (goChainType, bool) {
	asserted, suffix, ok := goAssertedChainPrefix(expression, imports)
	return asserted, ok && suffix == ""
}

// goAssertedChainPrefix separates a pointer assertion from subsequent calls.
func goAssertedChainPrefix(expression string, imports map[string]string) (goChainType, string, bool) {
	start := strings.LastIndex(expression, ".(*")
	if start < 0 {
		return goChainType{}, "", false
	}
	tail := expression[start+3:]
	end := strings.IndexByte(tail, ')')
	if end < 0 {
		return goChainType{}, "", false
	}
	asserted, ok := parseGoDeclaredType(tail[:end], imports)
	return asserted, strings.TrimSpace(tail[end+1:]), ok
}

// lookupGoCatalogFieldType returns an exact field type from either catalog.
func lookupGoCatalogFieldType(receiver goChainType, name string) (string, bool) {
	if fieldType, ok := stdlib.LookupFieldType(basetypes.LanguageGo, receiver.packagePath, receiver.name, name); ok {
		return fieldType, true
	}
	return externalapi.LookupFieldType(basetypes.LanguageGo, receiver.packagePath, receiver.name, name)
}

// lookupGoCatalogMethodReturn returns the primary exact method result.
func lookupGoCatalogMethodReturn(receiver goChainType, name string) (string, bool) {
	if method, ok := stdlib.LookupReceiverMethod(basetypes.LanguageGo, receiver.packagePath, receiver.name, name); ok {
		return langmeta.ReturnTypeAt(method.ReturnTypes, 0), true
	}
	if method, ok := externalapi.LookupReceiverMethod(basetypes.LanguageGo, receiver.packagePath, receiver.name, name); ok {
		return langmeta.ReturnTypeAt(method.ReturnTypes, 0), true
	}
	return "", false
}

// goChainBaseType returns the base type and the first unconsumed chain segment.
func goChainBaseType(parts []string, expression string, tenv typeEnv, imports map[string]string) (goChainType, int, bool) {
	if declared := strings.TrimSpace(tenv[parts[0]]); declared != "" {
		value, ok := parseGoDeclaredType(declared, imports)
		return value, 1, ok
	}
	if len(parts) < 2 || imports == nil {
		return goChainType{}, 0, false
	}
	packagePath := strings.TrimSpace(imports[parts[0]])
	if packagePath == "" || !strings.HasPrefix(strings.TrimSpace(expression), parts[0]+".") {
		return goChainType{}, 0, false
	}
	factory, ok := stdlib.LookupFactoryReturn(basetypes.LanguageGo, packagePath, parts[1])
	returnType := langmeta.ReturnTypeAt(factory.ReturnTypes, 0)
	if !ok {
		dependency, found := externalapi.LookupFactoryReturn(basetypes.LanguageGo, packagePath, parts[1])
		if !found {
			return goChainType{}, 0, false
		}
		returnType = langmeta.ReturnTypeAt(dependency.ReturnTypes, 0)
	}
	resultPackage, resultName := langmeta.ReceiverIdentity(basetypes.LanguageGo, packagePath, returnType)
	return goChainType{packagePath: resultPackage, name: resultName}, 2, resultName != ""
}

// parseGoDeclaredType separates a declared type into package and simple identity.
func parseGoDeclaredType(raw string, imports map[string]string) (goChainType, bool) {
	raw = strings.TrimSpace(strings.TrimPrefix(raw, "*"))
	if raw == "" {
		return goChainType{}, false
	}
	if dot := strings.LastIndexByte(raw, '.'); dot > 0 {
		prefix, name := raw[:dot], raw[dot+1:]
		if packagePath := imports[prefix]; packagePath != "" {
			return goChainType{packagePath: packagePath, name: name}, true
		}
		if strings.Contains(prefix, "/") {
			return goChainType{packagePath: prefix, name: name}, true
		}
	}
	if packagePath := uniqueGoCatalogTypePackage(imports, raw); packagePath != "" {
		return goChainType{packagePath: packagePath, name: raw}, true
	}
	return goChainType{name: raw}, true
}

// uniqueGoCatalogTypePackage returns an imported package only for one exact catalogued type.
func uniqueGoCatalogTypePackage(imports map[string]string, name string) string {
	selected := ""
	for _, packagePath := range imports {
		_, standard := stdlib.LookupType(basetypes.LanguageGo, packagePath, name)
		_, dependency := externalapi.LookupType(basetypes.LanguageGo, packagePath, name)
		if !standard && !dependency {
			continue
		}
		if selected != "" && selected != packagePath {
			return ""
		}
		selected = packagePath
	}
	return selected
}

// parseGoCatalogType separates a catalog type into package and simple identity.
func parseGoCatalogType(raw string) (goChainType, bool) {
	packagePath, name := langmeta.ReceiverIdentity(basetypes.LanguageGo, "", raw)
	return goChainType{packagePath: packagePath, name: name}, name != ""
}

func stripGoChainArguments(expression string) string {
	var builder strings.Builder
	depth := 0
	for _, char := range expression {
		switch char {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 {
				builder.WriteRune(char)
			}
		}
	}
	return builder.String()
}
