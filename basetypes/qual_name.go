package basetypes

import "strings"

// BuildCanonicalQualName constructs a deterministic graph-qualified name.
// Extractors should keep an explicit language-native name when they have one;
// this function is the fallback for nodes assembled from structured fields.
func BuildCanonicalQualName(language, packageName, typeName, name string, kind NodeKind) string {
	if kind == KindModule || kind == KindPackage {
		if packageName != "" {
			return packageName
		}
		return name
	}
	parts := nonEmptyQualNameParts(packageName, typeNameForQualName(kind, typeName), name)
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, qualNameSeparator(language))
}

// CanonicalExternalTarget fills derivable external identity fields while
// preserving an explicit qualified name supplied by an extractor or catalog.
func CanonicalExternalTarget(target ToNode) ToNode {
	if target.QualName == "" {
		target.QualName = BuildCanonicalQualName(target.Language, target.PkgName, target.TypeName, target.Name, target.NodeKind)
	}
	return target
}

func typeNameForQualName(kind NodeKind, typeName string) string {
	switch kind {
	case KindMethod, KindField, KindEnumMember:
		return typeName
	default:
		return ""
	}
}

func nonEmptyQualNameParts(parts ...string) []string {
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func qualNameSeparator(language string) string {
	// Qualified names use one graph-wide separator; package paths retain their
	// native spelling, such as std::process or net/http.
	switch language {
	default:
		return "."
	}
}
