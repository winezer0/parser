package cpp

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppMethodCandidatesRequireUniqueSignature preserves uncertainty for ambiguous overloads.
func TestCppMethodCandidatesRequireUniqueSignature(t *testing.T) {
	first := cppMethodInfo{id: "first", arity: 1, signature: "(int)", returnType: "Value"}
	duplicate := cppMethodInfo{id: "declaration", arity: 1, signature: "(int)", returnType: "Value"}
	other := cppMethodInfo{id: "other", arity: 1, signature: "(string)", returnType: "Other"}
	for _, tc := range []struct {
		name       string
		candidates []cppMethodInfo
		arity      int
		want       string
	}{
		{"none", nil, -1, ""}, {"unknown unique", []cppMethodInfo{first}, -1, "first"},
		{"known unique", []cppMethodInfo{first}, 1, "first"}, {"wrong arity", []cppMethodInfo{first}, 2, ""},
		{"declaration and definition", []cppMethodInfo{first, duplicate}, -1, "first"},
		{"same arity ambiguity", []cppMethodInfo{first, other}, 1, ""},
		{"unknown arity ambiguity", []cppMethodInfo{first, other}, -1, ""},
		{"missing signature", []cppMethodInfo{{id: "unknown", arity: 1}, first}, -1, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := findCppMethodInfo(cppMethodIndex{"Box::read": tc.candidates}, "Box", "read", tc.arity)
			if got.id != tc.want {
				t.Fatalf("method=%#v want id=%q", got, tc.want)
			}
		})
	}
}

// TestCppTypeIndexAndOwnerFallbackMatchesIndexedFacts compares direct and indexed declaration evidence.
func TestCppTypeIndexAndOwnerFallbackMatchesIndexedFacts(t *testing.T) {
	h := &CppHandler{}
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		nil,
		{ID: "type", Name: "space::Box", Kind: basetypes.KindType},
		{ID: "method", Name: "read", Kind: basetypes.KindMethod, Meta: map[string]any{basetypes.MetaReceiver: "space::Box"}},
		{ID: "plain", Name: "run", Kind: basetypes.KindFunction},
	}}
	for _, tc := range []struct{ id, want string }{{"method", "space::Box"}, {"plain", ""}, {"absent", ""}} {
		if got := h.findCppOwnerReceiver(result, tc.id); got != tc.want {
			t.Fatalf("receiver=%q want=%q", got, tc.want)
		}
	}
	want := map[string]bool{"space::Box": true, "Box": true}
	if got := h.buildCppTypeIndex(result, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("types=%v", got)
	}
	result.FileFactIndex = basetypes.NewFileFactIndexBuilder(result, nil, nil).View()
	if got := h.buildCppTypeIndex(result, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("indexed types=%v", got)
	}
	if got := h.findCppOwnerReceiver(result, "method"); got != "space::Box" {
		t.Fatalf("indexed receiver=%q", got)
	}
}

// TestCppHandlerCloseReleasesQueries allows cleanup after partial initialization.
func TestCppHandlerCloseReleasesQueries(t *testing.T) {
	for _, handler := range []*CppHandler{nil, {}, NewCppHandler()} {
		if err := handler.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
