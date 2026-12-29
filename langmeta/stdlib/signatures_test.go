package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
)

// TestJavaPathAndRuntimeContracts checks observed static APIs without a JDK.
func TestJavaPathAndRuntimeContracts(t *testing.T) {
	paths, ok := LookupReceiverMethod(basetypes.LanguageJava, "java.nio.file", "Paths", "get")
	require.True(t, ok)
	require.Len(t, paths.Signatures, 2)
	require.Equal(t, []string{"String", "String[]"}, paths.Signatures[0].ParamTypes)
	require.Equal(t, []string{"java.net.URI"}, paths.Signatures[1].ParamTypes)
	for _, count := range []int{0, 1, 2, 8} {
		matched, ok := MatchMethod(paths, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(count))})
		require.Equal(t, count > 0, ok)
		if ok {
			require.Equal(t, []string{"Path"}, matched.ReturnTypes)
			require.Equal(t, "java.paths.get", matched.ContentModel.ID)
		}
	}
	_, ok = LookupReceiverMethod(basetypes.LanguageJava, "vendor.nio.file", "Paths", "get")
	require.False(t, ok)
	runtime, ok := LookupReceiverMethod(basetypes.LanguageJava, "java.lang", "Runtime", "getRuntime")
	require.True(t, ok)
	require.Equal(t, []string{"Runtime"}, runtime.ReturnTypes)
	for _, count := range []int{0, 1} {
		_, ok = MatchMethod(runtime, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(count))})
		require.Equal(t, count == 0, ok)
	}
}

// TestJavaOverloadCatalogChecksAlternatives rejects arity holes without inventing overload resolution.
func TestJavaOverloadCatalogChecksAlternatives(t *testing.T) {
	for _, tc := range []struct {
		receiver, name string
		counts         []int
		signatures     int
	}{
		{"Runtime", "exec", []int{1, 2, 3}, 6}, {"StringBuilder", "append", []int{1, 3}, 13},
	} {
		t.Run(tc.receiver, func(t *testing.T) {
			method, ok := LookupReceiverMethod("java", "java.lang", tc.receiver, tc.name)
			require.True(t, ok)
			require.Len(t, method.Signatures, tc.signatures)
			for count := 0; count <= 6; count++ {
				want := false
				for _, accepted := range tc.counts {
					want = want || count == accepted
				}
				shape := callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(count))}
				selected, found := MatchMethod(method, shape)
				require.Equal(t, want, found, "argument count %d", count)
				if found {
					require.Equal(t, method.ReturnTypes, selected.ReturnTypes)
				}
			}
		})
	}
}

// TestMatchingKeepsAmbiguousEffectsConservative preserves only shared facts across unresolved alternatives.
func TestMatchingKeepsAmbiguousEffectsConservative(t *testing.T) {
	one := basetypes.ExactArity(1)
	first, second := &basetypes.ContentModel{ID: "first", Version: 1}, &basetypes.ContentModel{ID: "second", Version: 1}
	method := Method{Language: "go", Signatures: []callshape.Signature{
		{ArgCount: &one, ParamTypes: []string{"string"}, ReturnTypes: []string{"string"}, ContentModel: first},
		{ArgCount: &one, ParamTypes: []string{"int"}, ReturnTypes: []string{"string"}, ContentModel: second},
	}}
	got, ok := MatchMethod(method, callshape.Call{Arity: &one})
	require.True(t, ok)
	require.Nil(t, got.ContentModel)
	require.Equal(t, []string{"string"}, got.ReturnTypes)
	got, ok = MatchMethod(method, callshape.Call{Arity: &one, ArgumentTypes: []string{"string"}})
	require.True(t, ok)
	require.Equal(t, "first", got.ContentModel.ID)
	function, ok := MatchFunction(Function{Language: "go", Signatures: method.Signatures}, callshape.Call{Arity: &one, ArgumentTypes: []string{"int"}})
	require.True(t, ok)
	require.Equal(t, "second", function.ContentModel.ID)
	_, ok = MatchFunction(Function{Language: "go", ArgCount: &one, ParamTypes: []string{"string"}}, callshape.Call{Arity: &one, ArgumentTypes: []string{"int"}})
	require.False(t, ok)
	got, ok = MatchMethod(Method{Language: "java", ArgCount: &one, ContentModel: first}, callshape.Call{Arity: &one})
	require.True(t, ok)
	require.Equal(t, first, got.ContentModel)
}

// TestPythonJoinDoesNotInventStringReturn preserves input-dependent bytes and PathLike behavior as unknown type facts.
func TestPythonJoinDoesNotInventStringReturn(t *testing.T) {
	function, found := LookupFunction("python", "os.path", "join")
	require.True(t, found)
	require.Empty(t, function.ReturnTypes)
	require.Len(t, function.Signatures, 2)
	require.Equal(t, []string{"str"}, function.Signatures[0].ReturnTypes)
	require.Equal(t, []string{"bytes"}, function.Signatures[1].ReturnTypes)
	require.Equal(t, "python.ospath.join", function.ContentModel.ID)
	for _, count := range []int{1, 2, 3} {
		selected, ok := MatchFunction(function, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(count))})
		require.True(t, ok)
		require.Empty(t, selected.ReturnTypes)
		require.Equal(t, function.ContentModel, selected.ContentModel)
	}
}

// TestObservedPathConversions checks exact catalog ownership, arity and content dependence.
func TestObservedPathConversions(t *testing.T) {
	for _, tc := range []struct{ pkg, receiver, method, result, model, since string }{
		{"java.nio.file", "Path", "toAbsolutePath", "java.nio.file.Path", "java.path.to_absolute_path", "1.7"},
		{"java.nio.file", "Path", "toUri", "java.net.URI", "java.path.to_uri", "1.7"},
		{"java.net", "URI", "toURL", "java.net.URL", "java.uri.to_url", "1.4"},
	} {
		t.Run(tc.method, func(t *testing.T) {
			method, ok := LookupReceiverMethod("java", tc.pkg, tc.receiver, tc.method)
			require.True(t, ok)
			selected, ok := MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(0))})
			require.True(t, ok)
			require.Equal(t, []string{tc.result}, selected.ReturnTypes)
			require.Equal(t, tc.since, selected.Availability.Since)
			require.Equal(t, tc.model, selected.ContentModel.ID)
			require.Equal(t, []int{0}, selected.ContentModel.CompleteReturns)
			require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn, Position: 0}}}, selected.ContentModel.Effects)
			_, ok = MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(1))})
			require.False(t, ok)
			_, ok = LookupReceiverMethod("java", "vendor.path", tc.receiver, tc.method)
			require.False(t, ok)
		})
	}
}

// TestURLStringContract retains receiver dependence without closing customizable handler output.
func TestURLStringContract(t *testing.T) {
	method, ok := LookupReceiverMethod("java", "java.net", "URL", "toString")
	require.True(t, ok)
	selected, ok := MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(0))})
	require.True(t, ok)
	require.Equal(t, []string{"java.lang.String"}, selected.ReturnTypes)
	require.Equal(t, "1.0", selected.Availability.Since)
	require.Equal(t, "java.url.to_string", selected.ContentModel.ID)
	require.Empty(t, selected.ContentModel.CompleteReturns)
	require.Empty(t, selected.ContentModel.DefaultReturnState)
	require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn, Position: 0}}}, selected.ContentModel.Effects)
	_, ok = MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(1))})
	require.False(t, ok)
	_, ok = LookupReceiverMethod("java", "vendor.net", "URL", "toString")
	require.False(t, ok)
}
