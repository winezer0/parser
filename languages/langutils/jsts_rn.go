package langutils

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// RNNativeVia is compatible with aliases. For new codes, please use basetypes.ViaRNNative directly.
const RNNativeVia = basetypes.ViaRNNative

var (
	rnVarNativeModulesRe    = regexp.MustCompile(`(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*NativeModules\.([A-Za-z_$][\w$]*)`)
	rnVarRequireRe          = regexp.MustCompile(`(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:requireNativeModule|TurboModuleRegistry\.(?:get|getEnforcing))\(\s*['"]([^'"]+)['"]`)
	rnDestructureRe         = regexp.MustCompile(`(?:const|let|var)\s*\{([^}]*)\}\s*=\s*NativeModules\b`)
	rnInlineNativeModulesRe = regexp.MustCompile(`^NativeModules\.([A-Za-z_$][\w$]*)$`)
	rnInlineRequireRe       = regexp.MustCompile(`^(?:requireNativeModule|TurboModuleRegistry\.(?:get|getEnforcing))\(\s*['"]([^'"]+)['"]\s*\)$`)
)

func RNNativeModuleVars(src []byte) map[string]string {
	s := string(src)
	out := map[string]string{}
	for _, m := range rnVarNativeModulesRe.FindAllStringSubmatch(s, -1) {
		out[m[1]] = m[2]
	}
	for _, m := range rnVarRequireRe.FindAllStringSubmatch(s, -1) {
		out[m[1]] = m[2]
	}
	for _, m := range rnDestructureRe.FindAllStringSubmatch(s, -1) {
		for _, raw := range strings.Split(m[1], ",") {
			name := strings.TrimSpace(raw)
			if name == "" {
				continue
			}
			if parts := strings.Fields(name); len(parts) == 3 && parts[1] == "as" {
				out[rnTrimIdent(parts[2])] = rnTrimIdent(parts[0])
				continue
			}
			if ident := rnTrimIdent(name); ident != "" {
				out[ident] = ident
			}
		}
	}
	return out
}

func DetectRNNativeModule(receiver string, varMap map[string]string) string {
	receiver = strings.TrimSpace(receiver)
	if m := rnInlineNativeModulesRe.FindStringSubmatch(receiver); m != nil {
		return m[1]
	}
	if m := rnInlineRequireRe.FindStringSubmatch(receiver); m != nil {
		return m[1]
	}
	if mod, ok := varMap[receiver]; ok {
		return mod
	}
	return ""
}

func RNNativePlaceholder(module, method string) string {
	return RNNativePlaceholderWithContext(module, method, nil)
}

// RNNativePlaceholderWithContext generates the React Native native method placeholder node ID with ParserContext.
func RNNativePlaceholderWithContext(module, method string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: method, PkgName: module, QualName: "rn", IsResolved: false},
		pc,
	)
}

func rnTrimIdent(s string) string {
	s = strings.TrimSpace(s)
	for i, r := range s {
		isIdent := r == '_' || r == '$' ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9' && i > 0)
		if !isIdent {
			return s[:i]
		}
	}
	return s
}
