package basetypes

import "fmt"

// TypeAnnotationState identifies whether a declaration carries usable type syntax.
type TypeAnnotationState string

const (
	TypeAnnotationExplicit   TypeAnnotationState = "explicit"
	TypeAnnotationComposite  TypeAnnotationState = "composite"
	TypeAnnotationUnresolved TypeAnnotationState = "unresolved"
	TypeAnnotationAbsent     TypeAnnotationState = "absent"
)

// DeclaredTypeShape classifies the outer AST shape of a declared type.
type DeclaredTypeShape string

const (
	DeclaredTypeShapeNamed              DeclaredTypeShape = "named"
	DeclaredTypeShapeDecoratedNamed     DeclaredTypeShape = "decorated_named"
	DeclaredTypeShapeNamedGeneric       DeclaredTypeShape = "named_generic"
	DeclaredTypeShapeAnonymousContainer DeclaredTypeShape = "anonymous_container"
	DeclaredTypeShapeUnion              DeclaredTypeShape = "union"
	DeclaredTypeShapeIntersection       DeclaredTypeShape = "intersection"
	DeclaredTypeShapeAnonymousComposite DeclaredTypeShape = "anonymous_composite"
	DeclaredTypeShapeFunction           DeclaredTypeShape = "function"
	DeclaredTypeShapeUnknown            DeclaredTypeShape = "unknown"
)

// TypeDecisionReason explains why a declared type is unresolved or suppressed.
type TypeDecisionReason string

const (
	TypeDecisionNone              TypeDecisionReason = "none"
	TypeDecisionMissingAnnotation TypeDecisionReason = "missing_annotation"
	TypeDecisionCompositeType     TypeDecisionReason = "composite_type"
	TypeDecisionParseFailure      TypeDecisionReason = "parse_failure"
	TypeDecisionUnresolvedTarget  TypeDecisionReason = "unresolved_target"
	TypeDecisionUnsupportedShape  TypeDecisionReason = "unsupported_shape"
	TypeDecisionUnboundedGeneric  TypeDecisionReason = "unbounded_generic"
	TypeDecisionValueFlowLimit    TypeDecisionReason = "value_flow_limit"
)

// DeclaredTypeRef is the language-neutral hand-off for one declared type slot.
type DeclaredTypeRef struct {
	Raw            string
	Target         ToNode
	Classification TargetClassification
	Shape          DeclaredTypeShape
	Modifiers      []string
	PointerDepth   int
	Annotation     TypeAnnotationState
	Evidence       TypeEvidence
	EmitEdge       bool
	Reason         TypeDecisionReason
}

// ValidateDeclaredTypeRef checks the cross-language declared type invariants.
func ValidateDeclaredTypeRef(ref DeclaredTypeRef) error {
	if ref.PointerDepth < 0 {
		return fmt.Errorf("pointer depth cannot be negative")
	}
	if ref.PointerDepth > 0 && !containsTypeModifier(ref.Modifiers, "pointer") {
		return fmt.Errorf("positive pointer depth requires pointer modifier")
	}
	if !ref.EmitEdge {
		return validateSuppressedDeclaredType(ref)
	}
	if ref.Raw == "" {
		return fmt.Errorf("emitted declared type requires raw declaration")
	}
	if !declaredTypeShapeEmitsEdge(ref.Shape) {
		return fmt.Errorf("declared type shape %q cannot emit an edge", ref.Shape)
	}
	if ref.Annotation != TypeAnnotationExplicit && ref.Annotation != TypeAnnotationUnresolved {
		return fmt.Errorf("annotation state %q cannot emit an edge", ref.Annotation)
	}
	if ref.Evidence.Level != TypeEvidenceDeclared && ref.Evidence.Level != TypeEvidenceAnnotated {
		return fmt.Errorf("type evidence level %q cannot emit a declaration edge", ref.Evidence.Level)
	}
	targetKind := ref.Target.NodeKind
	if targetKind == "" && ref.Target.ID != "" {
		targetKind = ToNodeFromID(ref.Target.ID).NodeKind
	}
	if !isDeclaredTypeTargetKind(targetKind) {
		return fmt.Errorf("declared type target kind %q is not allowed", targetKind)
	}
	if ref.Target.ID == "" && ref.Target.SymbolName() == "" && ref.Target.QualName == "" {
		return fmt.Errorf("emitted declared type requires target identity")
	}
	if ref.Classification.State == ResolutionUnspecified {
		return fmt.Errorf("emitted declared type requires resolution state")
	}
	if ref.Classification.State == ResolutionResolved && !ref.Target.IsResolved {
		return fmt.Errorf("resolved classification requires resolved target")
	}
	return nil
}

func validateSuppressedDeclaredType(ref DeclaredTypeRef) error {
	if ref.Annotation == TypeAnnotationAbsent && ref.Raw != "" {
		return fmt.Errorf("absent annotation cannot carry raw declaration")
	}
	if ref.Annotation == TypeAnnotationAbsent {
		if ref.Reason != TypeDecisionMissingAnnotation && ref.Reason != TypeDecisionUnboundedGeneric {
			return fmt.Errorf("absent annotation requires missing or unbounded reason")
		}
		if ref.Evidence.Level != TypeEvidenceUnavailable || ref.Evidence.Source != TypeEvidenceSourceFallback {
			return fmt.Errorf("absent annotation requires fallback evidence")
		}
	}
	return nil
}

func declaredTypeShapeEmitsEdge(shape DeclaredTypeShape) bool {
	switch shape {
	case DeclaredTypeShapeNamed, DeclaredTypeShapeDecoratedNamed, DeclaredTypeShapeNamedGeneric:
		return true
	default:
		return false
	}
}

func isDeclaredTypeTargetKind(kind NodeKind) bool {
	return kind == KindType || kind == KindInterface || kind == KindGenericParam
}

func containsTypeModifier(modifiers []string, target string) bool {
	for _, modifier := range modifiers {
		if modifier == target {
			return true
		}
	}
	return false
}
