package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonOptionalTypeReferenceKeepsInnerType checks annotated receiver evidence.
func TestPythonOptionalTypeReferenceKeepsInnerType(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{"optional", "Optional[User]", "User"},
		{"qualified optional", "typing.Optional[User]", "User"},
		{"union", "Union[None, User]", "User"},
		{"qualified union", "typing.Union[None, User]", "User"},
		{"pep604", "pkg.User | None", "User"},
		{"ambiguous union", "Union[User, Other]", ""},
		{"ambiguous pep604", "User | Other", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := canonicalizePyTypeRef(tc.raw); got != tc.want {
				t.Errorf("type %q => %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

// TestPythonDeclaredTypeReferenceStates checks explicit, composite, and invalid annotations.
func TestPythonDeclaredTypeReferenceStates(t *testing.T) {
	cases := []struct {
		raw    string
		state  basetypes.TypeAnnotationState
		target string
	}{
		{"pkg.User", basetypes.TypeAnnotationExplicit, "User"},
		{"pkg.Box[User]", basetypes.TypeAnnotationExplicit, "Box"},
		{"User | Other", basetypes.TypeAnnotationComposite, ""},
		{".", basetypes.TypeAnnotationUnresolved, ""},
		{"", basetypes.TypeAnnotationAbsent, ""},
	}
	for _, tc := range cases {
		ref := pyDeclaredTypeRef(tc.raw)
		if ref.Annotation != tc.state || ref.Target.Name != tc.target {
			t.Errorf("annotation %q state=%s target=%q", tc.raw, ref.Annotation, ref.Target.Name)
		}
	}
}
