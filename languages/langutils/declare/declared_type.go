package declare

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgevalidation"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// DeclaredTypeEdgeSpec describes one declaration type edge occurrence.
type DeclaredTypeEdgeSpec struct {
	From           string
	Kind           basetypes.EdgeKind
	Ref            basetypes.DeclaredTypeRef
	SourceFile     string
	SourceNode     *sitter.Node
	Line           int
	SourceCol      int
	ReturnPosition *int
	Origin         string
}

// DeclaredTypeReferenceSpec describes named constituents of a composite type.
type DeclaredTypeReferenceSpec struct {
	From           string
	Names          []string
	Raw            string
	Language       string
	SourceFile     string
	SourceNode     *sitter.Node
	Line           int
	SourceCol      int
	ReturnPosition *int
}

const maxDeclaredTypeReferences = 16

// EmitDeclaredTypeEdge validates and emits one typed_as or returns edge.
func EmitDeclaredTypeEdge(em *tsemitter.NodeEmitter, spec DeclaredTypeEdgeSpec) (*basetypes.Edge, error) {
	if em == nil || em.Result == nil {
		return nil, fmt.Errorf("declared type emitter is nil")
	}
	if spec.Kind != basetypes.EdgeTypedAs && spec.Kind != basetypes.EdgeReturns {
		return nil, fmt.Errorf("declared type edge kind %q is not allowed", spec.Kind)
	}
	if err := basetypes.ValidateDeclaredTypeRef(spec.Ref); err != nil {
		return nil, err
	}
	if !spec.Ref.EmitEdge {
		recordDeclaredTypeSlot(em, spec)
		return nil, nil
	}
	meta := DeclaredTypeMetadata(spec.Ref)
	if spec.ReturnPosition != nil {
		meta[basetypes.MetaReturnPosition] = *spec.ReturnPosition
	}
	edge := em.Edge(tsemitter.EdgeSpec{
		From: spec.From, To: spec.Ref.Target, Kind: spec.Kind,
		Classification: spec.Ref.Classification, SourceFile: spec.SourceFile,
		SourceNode: spec.SourceNode, Line: spec.Line, SourceCol: spec.SourceCol,
		Origin: spec.Origin, Meta: meta,
	})
	if err := edgevalidation.Validate(em.Result, edge); err != nil {
		return nil, err
	}
	em.Result.AddEdge(edge)
	return edge, nil
}

func recordDeclaredTypeSlot(em *tsemitter.NodeEmitter, spec DeclaredTypeEdgeSpec) {
	role := basetypes.TypeCandidateValue
	position := 0
	if spec.Kind == basetypes.EdgeReturns {
		role = basetypes.TypeCandidateReturn
		if spec.ReturnPosition != nil {
			position = *spec.ReturnPosition
		}
	}
	node := em.Result.NodeByID(spec.From)
	if node == nil {
		return
	}
	if spec.Kind == basetypes.EdgeTypedAs && node.Kind == basetypes.KindParam {
		role = basetypes.TypeCandidateParameter
	}
	fact := basetypes.TypeSlotFact{
		Role: role, ReturnPosition: position, Raw: spec.Ref.Raw, Annotation: spec.Ref.Annotation,
		Shape: spec.Ref.Shape, Evidence: spec.Ref.Evidence, Reason: spec.Ref.Reason,
	}
	if basetypes.ValidateTypeSlotFact(fact) != nil {
		return
	}
	if node.Meta == nil {
		node.Meta = make(map[string]any)
	}
	slots, _ := node.Meta[basetypes.MetaTypeSlots].([]basetypes.TypeSlotFact)
	for _, existing := range slots {
		if existing.Role == fact.Role && existing.ReturnPosition == fact.ReturnPosition && existing.Raw == fact.Raw && existing.Annotation == fact.Annotation && existing.Evidence == fact.Evidence {
			return
		}
	}
	node.Meta[basetypes.MetaTypeSlots] = append(slots, fact)
}

// MustEmitDeclaredTypeEdge emits a declaration edge or panics on a contract violation.
func MustEmitDeclaredTypeEdge(em *tsemitter.NodeEmitter, spec DeclaredTypeEdgeSpec) *basetypes.Edge {
	edge, err := EmitDeclaredTypeEdge(em, spec)
	if err != nil {
		panic(fmt.Sprintf("invalid declared type edge: %v", err))
	}
	return edge
}

// EmitDeclaredTypeReferences emits bounded references to named composite constituents.
func EmitDeclaredTypeReferences(em *tsemitter.NodeEmitter, spec DeclaredTypeReferenceSpec) ([]*basetypes.Edge, error) {
	if em == nil || em.Result == nil {
		return nil, fmt.Errorf("declared type emitter is nil")
	}
	if spec.From == "" {
		return nil, fmt.Errorf("declared type reference source is empty")
	}
	names := uniqueTypeModifiers(spec.Names)
	if len(names) > maxDeclaredTypeReferences {
		names = names[:maxDeclaredTypeReferences]
	}
	edges := make([]*basetypes.Edge, 0, len(names))
	for _, name := range names {
		target := basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: spec.Language}
		meta := map[string]any{
			basetypes.MetaRefContext:   basetypes.RefContextType,
			basetypes.MetaDeclaredType: spec.Raw,
		}
		if spec.ReturnPosition != nil {
			meta[basetypes.MetaReturnPosition] = *spec.ReturnPosition
		}
		edge := em.Edge(tsemitter.EdgeSpec{
			From: spec.From, To: target, Kind: basetypes.EdgeReferences,
			Classification: basetypes.UnresolvedTargetClassification(), SourceFile: spec.SourceFile,
			SourceNode: spec.SourceNode, Line: spec.Line, SourceCol: spec.SourceCol,
			Origin: basetypes.OriginASTInferred,
			Meta:   meta,
		})
		if err := edgevalidation.Validate(em.Result, edge); err != nil {
			return nil, err
		}
		em.Result.AddEdge(edge)
		edges = append(edges, edge)
	}
	return edges, nil
}

// DeclaredTypeMetadata returns canonical metadata for one declared type slot.
func DeclaredTypeMetadata(ref basetypes.DeclaredTypeRef) map[string]any {
	meta := map[string]any{
		basetypes.MetaTypeAnnotationState: string(ref.Annotation),
	}
	if ref.Raw != "" {
		meta[basetypes.MetaDeclaredType] = ref.Raw
	}
	if ref.Shape != "" {
		meta[basetypes.MetaTypeShape] = string(ref.Shape)
	}
	if ref.Evidence.Level != "" {
		meta[basetypes.MetaTypeEvidence] = string(ref.Evidence.Level)
	}
	if ref.Evidence.Source != "" {
		meta[basetypes.MetaTypeEvidenceSource] = ref.Evidence.Source
	}
	if ref.Reason != "" && ref.Reason != basetypes.TypeDecisionNone {
		meta[basetypes.MetaTypeDecisionReason] = string(ref.Reason)
	}
	if modifiers := uniqueTypeModifiers(ref.Modifiers); len(modifiers) == 1 {
		meta[basetypes.MetaTypeModifier] = modifiers[0]
	} else if len(modifiers) > 1 {
		meta[basetypes.MetaTypeModifier] = modifiers
	}
	if ref.PointerDepth > 0 {
		meta[basetypes.MetaPointerDepth] = ref.PointerDepth
	}
	return meta
}

func uniqueTypeModifiers(modifiers []string) []string {
	seen := make(map[string]struct{}, len(modifiers))
	result := make([]string, 0, len(modifiers))
	for _, modifier := range modifiers {
		if modifier == "" {
			continue
		}
		if _, ok := seen[modifier]; ok {
			continue
		}
		seen[modifier] = struct{}{}
		result = append(result, modifier)
	}
	return result
}
