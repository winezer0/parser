package rust

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustTypeNormalizationPreservesMemberReceiverEvidence verifies wrappers and generic arguments.
func TestRustTypeNormalizationPreservesMemberReceiverEvidence(t *testing.T) {
	for _, test := range []struct {
		raw  string
		want string
	}{
		{"&mut User", "User"},
		{"impl Service where Service: Send", "Service"},
		{"Option<Box<crate::model::User>>", "crate::model::User"},
		{"Vec<Result<Item, Error>>", "Result"},
		{"Custom<Item>", "Custom"},
	} {
		t.Run(test.raw, func(t *testing.T) {
			if got := resolveRustTypeForMembers(test.raw); got != test.want {
				t.Fatalf("type=%q, want %q", got, test.want)
			}
		})
	}
	base, args := splitRustGeneric("Result<Vec<Item>, Option<Error>>")
	if base != "Result" || !reflect.DeepEqual(args, []string{"Vec<Item>", "Option<Error>"}) {
		t.Fatalf("base=%q args=%v", base, args)
	}
	for _, test := range []struct {
		raw        string
		shape      basetypes.DeclaredTypeShape
		annotation basetypes.TypeAnnotationState
	}{
		{"&User", basetypes.DeclaredTypeShapeDecoratedNamed, basetypes.TypeAnnotationExplicit},
		{"User<T>", basetypes.DeclaredTypeShapeNamedGeneric, basetypes.TypeAnnotationExplicit},
		{"(User, String)", basetypes.DeclaredTypeShapeAnonymousComposite, basetypes.TypeAnnotationComposite},
	} {
		t.Run(test.raw, func(t *testing.T) {
			ref := rustDeclaredTypeRef(test.raw)
			if ref.Shape != test.shape || ref.Annotation != test.annotation {
				t.Fatalf("ref=%+v", ref)
			}
		})
	}
}
