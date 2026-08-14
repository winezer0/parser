package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// typeEnv type environment
type typeEnv = map[string]string

// ResolveChainType resolves the receiver type of the chain call
func ResolveChainType(expr string, tenv typeEnv, result *basetypes.ExtractionResult) string {
	cleaned := stripCallArgs(expr)
	cleaned = strings.ReplaceAll(cleaned, "::", ".")

	parts := strings.Split(cleaned, ".")
	if len(parts) == 0 || parts[0] == "" {
		return ""
	}

	currentType, ok := tenv[parts[0]]
	if !ok || currentType == "" {
		if baseIsCall(expr, parts[0]) {
			currentType = findFactoryReturnType(parts[0], result)
		} else if len(parts) > 1 && isKnownType(parts[0], result) {
			currentType = parts[0]
		}
	}
	if currentType == "" {
		return ""
	}

	for i := 1; i < len(parts); i++ {
		methodName := parts[i]
		returnType := findMethodReturnType(currentType, methodName, result)
		if returnType == "" {
			return ""
		}
		currentType = returnType
	}

	return currentType
}

func baseIsCall(expr, base string) bool {
	return strings.HasPrefix(strings.TrimSpace(expr), base+"(")
}

func findFactoryReturnType(name string, result *basetypes.ExtractionResult) string {
	if result == nil {
		return ""
	}
	var fallback string
	nodes := result.Nodes
	if result.FileAnalysisIndex != nil {
		nodes = result.FileAnalysisIndex.FunctionsNamed(name)
	}
	for _, n := range nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.Name != name {
			continue
		}
		rt, ok := n.Meta[basetypes.MetaReturnType].(string)
		if !ok || rt == "" {
			continue
		}
		if _, hasRecv := n.Meta[basetypes.MetaReceiver]; !hasRecv {
			return rt
		}
		if fallback == "" {
			fallback = rt
		}
	}
	return fallback
}

func isKnownType(name string, result *basetypes.ExtractionResult) bool {
	if result == nil {
		return false
	}
	nodes := result.Nodes
	if result.FileAnalysisIndex != nil {
		nodes = result.FileAnalysisIndex.TypesNamed(name)
	}
	for _, n := range nodes {
		if n != nil && n.Name == name && (n.Kind == basetypes.KindType || n.Kind == basetypes.KindInterface) {
			return true
		}
	}
	return false
}

func stripCallArgs(expr string) string {
	var b strings.Builder
	depth := 0
	for _, ch := range expr {
		switch ch {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 {
				b.WriteRune(ch)
			}
		}
	}
	return b.String()
}

func findMethodReturnType(receiverType, methodName string, result *basetypes.ExtractionResult) string {
	if result == nil {
		return ""
	}
	nodes := result.Nodes
	if result.FileAnalysisIndex != nil {
		nodes = result.FileAnalysisIndex.FunctionsNamed(methodName)
	}
	for _, n := range nodes {
		if n.Kind != basetypes.KindMethod && n.Kind != basetypes.KindFunction {
			continue
		}
		if n.Name != methodName {
			continue
		}
		if recv, ok := n.Meta[basetypes.MetaReceiver].(string); ok && recv == receiverType {
			if rt, ok := n.Meta[basetypes.MetaReturnType].(string); ok {
				return rt
			}
		}
	}
	return ""
}
