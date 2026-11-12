// Package langmeta provides shared interpretation of language catalog metadata.
package langmeta

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

const rustResultCarrier = "Result"

// ReturnSignature supplies the positional result types and their explicit projection metadata.
type ReturnSignature struct {
	ReturnTypes       []string
	AwaitedReturnType string
	ReturnPackage     string
	ResultProjection  string
}

// ReceiverAt derives one result's receiver identity without applying primary-result metadata to later slots.
func (signature ReturnSignature) ReceiverAt(language, packagePath string, position int, awaited, succeeded bool) (string, string) {
	raw := ReturnTypeAt(signature.ReturnTypes, position)
	if position == 0 {
		raw = ProjectedReturnType(signature.ReturnTypes, signature.AwaitedReturnType, signature.ResultProjection, awaited, succeeded)
		if signature.ReturnPackage != "" && (signature.AwaitedReturnType == "" || awaited) {
			packagePath = signature.ReturnPackage
		}
	}
	return ReceiverIdentity(language, packagePath, raw)
}

// ReturnTypeAt returns the declared type at a zero-based result slot, or empty for an unknown slot.
func ReturnTypeAt(returnTypes []string, position int) string {
	if position < 0 || position >= len(returnTypes) {
		return ""
	}
	return strings.TrimSpace(returnTypes[position])
}

// ProjectedReturnType selects the primary result only when the required await and success evidence exists.
func ProjectedReturnType(returnTypes []string, awaitedType, projection string, awaited, succeeded bool) string {
	raw := ReturnTypeAt(returnTypes, 0)
	if raw == "" || !basetypes.ContentResultProjectionSatisfied(projection, awaited, succeeded) {
		return ""
	}
	if awaited && awaitedType != "" {
		raw = strings.TrimSpace(awaitedType)
	}
	if projection == basetypes.ContentProjectionSuccess || projection == basetypes.ContentProjectionAwaitedSuccess {
		if carrier, argument, ok := firstGenericArgument(raw); ok && (carrier == rustResultCarrier || strings.HasSuffix(carrier, "::"+rustResultCarrier)) {
			return argument
		}
	}
	return raw
}

// ReceiverIdentity derives a receiver name and its package without changing the stored return signature.
func ReceiverIdentity(language, packagePath, raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if language == basetypes.LanguageGo {
		raw = strings.TrimLeft(raw, "*")
		if strings.HasPrefix(raw, "[") || strings.HasPrefix(raw, "map[") || strings.HasPrefix(raw, "chan ") || strings.HasPrefix(raw, "func(") {
			return "", ""
		}
	}
	if raw == "" {
		return "", ""
	}
	if generic := strings.IndexByte(raw, '<'); generic >= 0 {
		raw = strings.TrimSpace(raw[:generic])
	}
	separator, offset := ".", strings.LastIndex(raw, ".")
	if language == basetypes.LanguageRust || language == basetypes.LanguageCpp {
		if scoped := strings.LastIndex(raw, "::"); scoped > offset {
			separator, offset = "::", scoped
		}
	}
	if offset > 0 {
		return raw[:offset], raw[offset+len(separator):]
	}
	return packagePath, raw
}

// firstGenericArgument reads one complete generic argument, preserving nested containers and commas.
func firstGenericArgument(raw string) (string, string, bool) {
	start := strings.IndexByte(raw, '<')
	if start <= 0 || !strings.HasSuffix(raw, ">") {
		return "", "", false
	}
	depth := 0
	for index := start + 1; index < len(raw); index++ {
		switch raw[index] {
		case '<':
			depth++
		case '>':
			if depth == 0 {
				return strings.TrimSpace(raw[:start]), strings.TrimSpace(raw[start+1 : index]), index == len(raw)-1
			}
			depth--
		case ',':
			if depth == 0 {
				return strings.TrimSpace(raw[:start]), strings.TrimSpace(raw[start+1 : index]), true
			}
		}
	}
	return "", "", false
}
