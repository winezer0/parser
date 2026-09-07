package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
)

type goChainType struct {
	packagePath string
	name        string
}

// resolveGoStdlibChainType resolves a selector receiver through typed locals,
// standard-library fields, and standard-library method return types.
func resolveGoStdlibChainType(expression string, tenv typeEnv, imports map[string]string) (goChainType, bool) {
	cleaned := stripGoChainArguments(expression)
	parts := strings.Split(cleaned, ".")
	if len(parts) == 0 || parts[0] == "" {
		return goChainType{}, false
	}
	current, ok := goChainBaseType(parts, expression, tenv, imports)
	if !ok {
		return goChainType{}, false
	}
	for _, member := range parts[1:] {
		if member == "" {
			return goChainType{}, false
		}
		if fieldType, found := stdlib.LookupFieldType(basetypes.LanguageGo, current.packagePath, current.name, member); found {
			current, ok = parseGoCatalogType(fieldType)
			if !ok {
				return goChainType{}, false
			}
			continue
		}
		method, found := stdlib.LookupReceiverMethod(basetypes.LanguageGo, current.packagePath, current.name, member)
		if !found || method.ReturnType == "" {
			return goChainType{}, false
		}
		current, ok = parseGoCatalogType(method.ReturnType)
		if !ok {
			return goChainType{}, false
		}
	}
	return current, true
}

func goChainBaseType(parts []string, expression string, tenv typeEnv, imports map[string]string) (goChainType, bool) {
	if declared := strings.TrimSpace(tenv[parts[0]]); declared != "" {
		return parseGoDeclaredType(declared, imports)
	}
	if len(parts) < 2 || imports == nil {
		return goChainType{}, false
	}
	packagePath := strings.TrimSpace(imports[parts[0]])
	if packagePath == "" || !strings.HasPrefix(strings.TrimSpace(expression), parts[0]+".") {
		return goChainType{}, false
	}
	factory, ok := stdlib.LookupFactoryReturn(basetypes.LanguageGo, packagePath, parts[1])
	if !ok {
		return goChainType{}, false
	}
	return parseGoCatalogType(packagePath + "." + factory.ReturnType)
}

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
	return goChainType{name: raw}, true
}

func parseGoCatalogType(raw string) (goChainType, bool) {
	raw = strings.TrimSpace(strings.TrimPrefix(raw, "*"))
	if raw == "" {
		return goChainType{}, false
	}
	dot := strings.LastIndexByte(raw, '.')
	if dot <= 0 || dot == len(raw)-1 {
		return goChainType{name: raw}, true
	}
	return goChainType{packagePath: raw[:dot], name: raw[dot+1:]}, true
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
