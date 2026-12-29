package callshape

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// pythonLiteralCompatibility compares exact literal identities with finite declared builtin alternatives.
func pythonLiteralCompatibility(expected, actual string) basetypes.EvidenceVerdict {
	const builtinPrefix = "builtins."
	if !strings.HasPrefix(actual, builtinPrefix) {
		return basetypes.EvidenceUnknown
	}
	actual = strings.TrimPrefix(actual, builtinPrefix)
	known := true
	for _, alternative := range strings.Split(expected, "|") {
		alternative = strings.TrimSpace(alternative)
		if strings.TrimPrefix(alternative, builtinPrefix) == actual {
			return basetypes.EvidenceMatch
		}
		if strings.HasPrefix(alternative, "os.PathLike[") && strings.HasSuffix(alternative, "]") {
			continue
		}
		switch strings.TrimPrefix(alternative, builtinPrefix) {
		case "str", "bytes":
		default:
			known = false
		}
	}
	if known {
		return basetypes.EvidenceConflict
	}
	return basetypes.EvidenceUnknown
}

// signatureArguments delegates packing and uses only proven argument contradictions.
func signatureArguments(language string, signature Signature, call Call) basetypes.EvidenceVerdict {
	fixed := signature.ArgCount == nil || signature.ArgCount.Max != nil
	if !fixed && (language == basetypes.LanguageJava || language == basetypes.LanguageGo) {
		return packedSignatureArguments(language, signature.ParamTypes, call)
	}
	if language != basetypes.LanguagePython && fixed {
		return Evaluate(language, signature.ParamTypes, call.ArgumentTypes)
	}
	if language != basetypes.LanguagePython || len(signature.ParamTypes) == 0 || len(call.ArgumentTypes) == 0 || len(call.ArgumentTypes) < len(signature.ParamTypes)-1 {
		return basetypes.EvidenceUnknown
	}
	if fixed && len(signature.ParamTypes) != len(call.ArgumentTypes) {
		return basetypes.EvidenceUnknown
	}
	expected := make([]string, len(call.ArgumentTypes))
	for i := range expected {
		expected[i] = signature.ParamTypes[min(i, len(signature.ParamTypes)-1)]
	}
	complete := true
	for i, wanted := range expected {
		verdict := pythonLiteralCompatibility(wanted, call.ArgumentTypes[i])
		if verdict == basetypes.EvidenceConflict {
			return verdict
		}
		complete = complete && verdict == basetypes.EvidenceMatch
	}
	if complete {
		return basetypes.EvidenceMatch
	}
	return basetypes.EvidenceUnknown
}
