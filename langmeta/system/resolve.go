package system

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"github.com/winezer0/parser/langmeta/internal/stdlibglobal"
	"github.com/winezer0/parser/langmeta/stdlib"
)

// ResolveRequest contains the evidence required to resolve one system symbol.
type ResolveRequest struct {
	Environment basetypes.SystemEnvironment
	Language    string
	Name        string
	Kind        basetypes.NodeKind
	Package     string
	Receiver    string
	Qualifier   string
	Imports     []basetypes.ImportBindingFact
	Runtime     basetypes.RuntimeEnvironment
	Shadowed    bool
}

// SymbolIdentity describes an already attributed system symbol.
type SymbolIdentity struct {
	Environment basetypes.SystemEnvironment
	Language    string
	Layer       basetypes.SystemLayer
	Package     string
	Receiver    string
	Name        string
	Kind        basetypes.NodeKind
}

// ResolveResult describes one uniquely visible system symbol.
type ResolveResult struct {
	Name          string
	CanonicalName string
	PackagePath   string
	Kind          basetypes.NodeKind
	Layer         basetypes.SystemLayer
	ReceiverType  string
	Evidence      EvidenceSource
}

// EvidenceSource identifies the proof used to attribute a system symbol.
type EvidenceSource string

const (
	EvidenceBuiltin          EvidenceSource = "builtin"
	EvidencePrelude          EvidenceSource = "prelude"
	EvidenceGlobal           EvidenceSource = "global"
	EvidenceImport           EvidenceSource = "import"
	EvidenceQualified        EvidenceSource = "qualified"
	EvidenceRuntime          EvidenceSource = "runtime"
	EvidenceIdentity         EvidenceSource = "identity"
	EvidenceTypeInference    EvidenceSource = "type_inference"
	EvidencePackageInference EvidenceSource = "package_inference"
)

// ResolveStatus describes the outcome of one system-symbol decision.
type ResolveStatus string

const (
	ResolveResolved        ResolveStatus = "resolved"
	ResolveNotFound        ResolveStatus = "not_found"
	ResolveShadowed        ResolveStatus = "shadowed"
	ResolveAmbiguous       ResolveStatus = "ambiguous"
	ResolveRuntimeMismatch ResolveStatus = "runtime_mismatch"
)

// ResolveDecision contains a structured system-symbol resolution outcome.
type ResolveDecision struct {
	Status ResolveStatus
	Result ResolveResult
}

// Resolved reports whether the decision selected one unique system identity.
func (decision ResolveDecision) Resolved() bool { return decision.Status == ResolveResolved }

// Resolve returns a structured decision for the supplied symbol evidence.
func Resolve(request ResolveRequest) ResolveDecision {
	decision := resolve(request)
	if decision.Resolved() && !CallableAvailable(SymbolIdentity{Language: request.Language, Layer: decision.Result.Layer, Package: decision.Result.PackagePath, Receiver: decision.Result.ReceiverType, Name: decision.Result.Name, Kind: decision.Result.Kind, Environment: request.Environment}) {
		return ResolveDecision{Status: ResolveRuntimeMismatch}
	}
	return decision
}

// resolve selects identity before applying target-environment admission.
func resolve(request ResolveRequest) ResolveDecision {
	request.Language = strings.TrimSpace(request.Language)
	request.Name = strings.TrimSpace(request.Name)
	request.Package = strings.TrimSpace(request.Package)
	request.Receiver = strings.TrimSpace(request.Receiver)
	request.Qualifier = strings.TrimSpace(request.Qualifier)
	if request.Shadowed {
		return ResolveDecision{Status: ResolveShadowed}
	}
	if request.Language == "" || request.Name == "" || request.Kind == "" {
		return ResolveDecision{Status: ResolveNotFound}
	}
	if request.Receiver != "" {
		method, ok := stdlib.LookupReceiverMethod(request.Language, request.Package, request.Receiver, request.Name)
		if !ok || method.Kind != request.Kind {
			return ResolveDecision{Status: ResolveNotFound}
		}
		return ResolveDecision{Status: ResolveResolved, Result: methodResult(method, EvidenceTypeInference)}
	}
	packageInferred := request.Package != "" && request.Qualifier == ""
	if request.Package != "" && request.Kind == basetypes.KindFunction {
		function, ok := stdlib.LookupFunction(request.Language, request.Package, request.Name)
		if ok {
			return ResolveDecision{Status: ResolveResolved, Result: functionResult(function, EvidencePackageInference)}
		}
		if request.Qualifier == "" {
			request.Qualifier = request.Package
		}
	}
	if request.Qualifier == "" && builtin.LookupKind(request.Language, request.Name, request.Kind) {
		return ResolveDecision{Status: ResolveResolved, Result: ResolveResult{Name: request.Name, Kind: request.Kind, Layer: basetypes.SystemLayerBuiltin, Evidence: EvidenceBuiltin}}
	}
	matches, runtimeMismatch := visibleGlobals(request)
	if len(matches) > 1 {
		return ResolveDecision{Status: ResolveAmbiguous}
	}
	if len(matches) == 0 {
		if runtimeMismatch {
			return ResolveDecision{Status: ResolveRuntimeMismatch}
		}
		return ResolveDecision{Status: ResolveNotFound}
	}
	match := matches[0]
	if packageInferred {
		match.Evidence = EvidencePackageInference
	}
	return ResolveDecision{Status: ResolveResolved, Result: globalResult(match.Global, match.Evidence)}
}

// ValidateIdentity verifies that an attributed symbol exists in its declared system layer.
func ValidateIdentity(identity SymbolIdentity) ResolveDecision {
	if !CallableAvailable(identity) {
		return ResolveDecision{Status: ResolveRuntimeMismatch}
	}
	identity.Language = strings.TrimSpace(identity.Language)
	identity.Package = stdlib.CanonicalPackagePath(identity.Language, strings.TrimSpace(identity.Package))
	identity.Receiver = strings.TrimSpace(identity.Receiver)
	identity.Name = strings.TrimSpace(identity.Name)
	if identity.Language == "" || identity.Name == "" || identity.Kind == "" {
		return ResolveDecision{Status: ResolveNotFound}
	}
	if identity.Layer == basetypes.SystemLayerBuiltin {
		if identity.Package == "" && identity.Receiver == "" && builtin.LookupKind(identity.Language, identity.Name, identity.Kind) {
			return ResolveDecision{Status: ResolveResolved, Result: ResolveResult{Name: identity.Name, Kind: identity.Kind, Layer: identity.Layer, Evidence: EvidenceIdentity}}
		}
		return ResolveDecision{Status: ResolveNotFound}
	}
	if identity.Layer != basetypes.SystemLayerStdlib {
		return ResolveDecision{Status: ResolveNotFound}
	}
	if identity.Receiver != "" {
		method, ok := stdlib.LookupReceiverMethod(identity.Language, identity.Package, identity.Receiver, identity.Name)
		if ok && method.Kind == identity.Kind {
			return ResolveDecision{Status: ResolveResolved, Result: identityEvidence(methodResult(method, EvidenceIdentity))}
		}
		return ResolveDecision{Status: ResolveNotFound}
	}
	if identity.Kind == basetypes.KindFunction {
		function, ok := stdlib.LookupFunction(identity.Language, identity.Package, identity.Name)
		if ok {
			return ResolveDecision{Status: ResolveResolved, Result: identityEvidence(functionResult(function, EvidenceIdentity))}
		}
	}
	for _, global := range stdlibglobal.Candidates(identity.Language, identity.Name, identity.Kind) {
		if global.PackagePath == identity.Package || global.Qualifier == identity.Package {
			return ResolveDecision{Status: ResolveResolved, Result: identityEvidence(globalResult(global, EvidenceIdentity))}
		}
	}
	return ResolveDecision{Status: ResolveNotFound}
}

func identityEvidence(result ResolveResult) ResolveResult {
	result.Evidence = EvidenceIdentity
	return result
}

func functionResult(function stdlib.Function, evidence EvidenceSource) ResolveResult {
	return ResolveResult{
		Name: function.Name, CanonicalName: CanonicalName(function.Language, function.PackagePath, function.Name),
		PackagePath: function.PackagePath, Kind: function.Kind, Layer: basetypes.SystemLayerStdlib,
		Evidence: evidence,
	}
}

func methodResult(method stdlib.Method, evidence EvidenceSource) ResolveResult {
	return ResolveResult{
		Name: method.Name, CanonicalName: canonicalMemberName(method.Language, method.PackagePath, method.ReceiverType, method.Name), PackagePath: method.PackagePath,
		Kind: method.Kind, Layer: basetypes.SystemLayerStdlib, ReceiverType: method.ReceiverType,
		Evidence: evidence,
	}
}

func canonicalMemberName(language, packagePath, receiver, name string) string {
	qualifiedReceiver := CanonicalName(language, packagePath, receiver)
	if qualifiedReceiver == "" {
		return name
	}
	separator := "."
	if language == basetypes.LanguageCpp || language == basetypes.LanguageRust {
		separator = "::"
	}
	return qualifiedReceiver + separator + name
}

// CanonicalName formats a resolved symbol name for source-facing identity fields.
func CanonicalName(language, packagePath, name string) string {
	packagePath = stdlib.CanonicalPackagePath(language, strings.TrimSpace(packagePath))
	name = strings.TrimSpace(name)
	if packagePath == "" || name == "" {
		return name
	}
	if strings.HasPrefix(name, packagePath+".") || strings.HasPrefix(name, packagePath+"::") {
		return name
	}
	if language == basetypes.LanguageCpp || language == basetypes.LanguageRust {
		return packagePath + "::" + name
	}
	return packagePath + "." + name
}

func globalResult(global stdlib.Global, evidence EvidenceSource) ResolveResult {
	return ResolveResult{
		Name: global.Name, CanonicalName: global.CanonicalName, PackagePath: global.PackagePath,
		Kind: global.Kind, Layer: basetypes.SystemLayerStdlib, Evidence: evidence,
	}
}

func defaultGlobalEvidence(global stdlib.Global) EvidenceSource {
	switch global.Visibility {
	case stdlib.VisibilityPrelude:
		return EvidencePrelude
	case stdlib.VisibilityGlobal:
		return EvidenceGlobal
	case stdlib.VisibilityImported:
		return EvidenceImport
	case stdlib.VisibilityQualified:
		return EvidenceQualified
	case stdlib.VisibilityRuntime:
		return EvidenceRuntime
	default:
		return ""
	}
}

type visibleGlobalMatch struct {
	Global   stdlib.Global
	Evidence EvidenceSource
}

func visibleGlobals(request ResolveRequest) ([]visibleGlobalMatch, bool) {
	matches := []visibleGlobalMatch{}
	seen := map[string]bool{}
	runtimeMismatch := false
	for _, name := range candidateNames(request) {
		for _, candidate := range stdlibglobal.Candidates(request.Language, name, request.Kind) {
			key := candidate.PackagePath + "\x00" + candidate.Name + "\x00" + string(candidate.Kind)
			if candidate.Visibility == stdlib.VisibilityRuntime && request.Qualifier == "" && !basetypes.SupportsRuntime(request.Runtime, candidate.Environment) {
				runtimeMismatch = true
			}
			evidence, visible := globalVisibilityEvidence(candidate, request)
			if !seen[key] && visible {
				seen[key] = true
				matches = append(matches, visibleGlobalMatch{Global: candidate, Evidence: evidence})
			}
		}
	}
	return matches, runtimeMismatch
}

func candidateNames(request ResolveRequest) []string {
	names := []string{request.Name}
	seen := map[string]bool{request.Name: true}
	for _, fact := range request.Imports {
		if fact.LocalName != request.Name || fact.ImportedName == "" || seen[fact.ImportedName] {
			continue
		}
		seen[fact.ImportedName] = true
		names = append(names, fact.ImportedName)
	}
	return names
}

func globalVisibilityEvidence(global stdlib.Global, request ResolveRequest) (EvidenceSource, bool) {
	switch global.Visibility {
	case stdlib.VisibilityGlobal, stdlib.VisibilityPrelude:
		if request.Qualifier != "" {
			return EvidenceQualified, request.Qualifier == global.Qualifier || request.Qualifier == global.PackagePath
		}
		return defaultGlobalEvidence(global), true
	case stdlib.VisibilityQualified:
		return EvidenceQualified, request.Qualifier != "" && (request.Qualifier == global.Qualifier || request.Qualifier == global.PackagePath)
	case stdlib.VisibilityRuntime:
		return EvidenceRuntime, request.Qualifier == "" && basetypes.SupportsRuntime(request.Runtime, global.Environment)
	case stdlib.VisibilityImported:
		if request.Qualifier != "" && (request.Qualifier == global.PackagePath || request.Qualifier == global.Qualifier) {
			return EvidenceQualified, true
		}
		for _, fact := range request.Imports {
			if matchesImportQualifier(fact, request.Qualifier) && matchesImportEvidence(fact, global) {
				return EvidenceImport, true
			}
		}
	}
	return "", false
}

func matchesImportQualifier(fact basetypes.ImportBindingFact, qualifier string) bool {
	return qualifier == "" || strings.TrimSpace(fact.LocalName) == qualifier
}

func matchesImportEvidence(fact basetypes.ImportBindingFact, global stdlib.Global) bool {
	path := strings.Trim(strings.TrimSpace(nonEmpty(fact.ImportPath, fact.RawImportPath)), "<>\"")
	if path == global.PackagePath && (fact.ImportedName == "" || fact.ImportedName == global.Name) {
		return true
	}
	return strings.ReplaceAll(path, "/", ".") == global.PackagePath+"."+global.Name
}

func nonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
