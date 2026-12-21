package externalapi

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta"
)

// TestCPRFieldCatalog retains partial response-field semantics for the finite unary API.
func TestCPRFieldCatalog(t *testing.T) {
	header, found := LookupHeader(basetypes.LanguageCpp, "cpr/cpr.h")
	require.True(t, found)
	require.Equal(t, Header{Language: basetypes.LanguageCpp, Path: "cpr/cpr.h", PackagePath: "cpr", Namespace: "cpr"}, header)
	_, found = LookupHeader(basetypes.LanguageCpp, "local/cpr.h")
	require.False(t, found)
	_, found = LookupHeader(basetypes.LanguageC, "cpr/cpr.h")
	require.False(t, found)
	factory, ok := LookupFactoryReturn(basetypes.LanguageCpp, "cpr", "Get")
	require.True(t, ok)
	require.Equal(t, "Response", langmeta.ReturnTypeAt(factory.ReturnTypes, 0))
	require.True(t, factory.ArgCount.Contains(1))
	require.False(t, factory.ArgCount.Contains(2))
	require.NotNil(t, factory.ContentModel)
	require.Equal(t, "cpp.cpr.fields", factory.ContentModel.ID)
	require.Empty(t, factory.ContentModel.CompleteReturns)
	require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortExternal}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn, Field: "text"}}}, factory.ContentModel.Effects)
	field, found := LookupFieldType(basetypes.LanguageCpp, "cpr", "Response", "text")
	require.True(t, found)
	require.Equal(t, "std::string", field)
	_, found = LookupFactoryReturn(basetypes.LanguageCpp, "local.cpr", "Get")
	require.False(t, found)
}

// TestCPRSessionFieldCatalog restricts the session model to its actual zero-argument operation.
func TestCPRSessionFieldCatalog(t *testing.T) {
	method, found := LookupReceiverMethod(basetypes.LanguageCpp, "cpr", "Session", "Get")
	require.True(t, found)
	require.True(t, method.ArgCount.Contains(0))
	require.False(t, method.ArgCount.Contains(1))
	require.NotNil(t, method.ContentModel)
	require.Equal(t, "cpp.cpr.session-fields", method.ContentModel.ID)
	require.Empty(t, method.ContentModel.CompleteReturns)
	require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortExternal}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn, Field: "text"}}}, method.ContentModel.Effects)
}

// TestRestSharpContentCatalog retains field precision without discharging request uncertainty.
func TestRestSharpContentCatalog(t *testing.T) {
	t.Parallel()
	method, ok := LookupReceiverMethod(basetypes.LanguageCSharp, "RestSharp", "RestClient", "ExecuteAsync")
	require.True(t, ok)
	require.Equal(t, "RestResponse", method.AwaitedReturnType)
	require.Equal(t, []string{"Task<RestResponse>"}, method.ReturnTypes)
	require.NotNil(t, method.ContentModel)
	require.Equal(t, "csharp.restsharp.fields", method.ContentModel.ID)
	require.Empty(t, method.ContentModel.CompleteReturns)
	require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortExternal}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn, Field: "Content"}}}, method.ContentModel.Effects)
	for _, pkg := range []string{"Other.RestSharp", "RestSharp.Extra"} {
		_, found := LookupReceiverMethod(basetypes.LanguageCSharp, pkg, "RestClient", "ExecuteAsync")
		require.False(t, found)
	}
}

// TestRestyContentCatalog retains model identity and complete return slots through the shared loader.
func TestRestyContentCatalog(t *testing.T) {
	for _, name := range []string{"Get", "Post", "Execute"} {
		method, ok := LookupReceiverMethod(basetypes.LanguageGo, "github.com/go-resty/resty/v2", "Request", name)
		require.True(t, ok)
		require.NotNil(t, method.ContentModel)
		require.Equal(t, "go.resty.v2.response", method.ContentModel.ID)
		require.Equal(t, []int{0}, method.ContentModel.CompleteReturns)
		require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortExternal}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn}}}, method.ContentModel.Effects)
	}
	for _, name := range []string{"Body", "String", "RawBody"} {
		method, ok := LookupReceiverMethod(basetypes.LanguageGo, "github.com/go-resty/resty/v2", "Response", name)
		require.True(t, ok)
		require.NotNil(t, method.ContentModel)
		require.Equal(t, []int{0}, method.ContentModel.CompleteReturns)
		require.Equal(t, basetypes.ContentPortReceiver, method.ContentModel.Effects[0].From.Kind)
	}
}

// TestFasthttpBodyBufferCatalog preserves caller bytes on pre-reset failures.
func TestFasthttpBodyBufferCatalog(t *testing.T) {
	expected := []basetypes.ContentEffect{
		{From: basetypes.ContentPort{Kind: basetypes.ContentPortExternal}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn, Position: 1}},
		{From: basetypes.ContentPort{Kind: basetypes.ContentPortArgument, Position: 1}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn, Position: 1}},
	}
	for _, name := range []string{"Get", "GetTimeout", "GetDeadline", "Post"} {
		t.Run(name, func(t *testing.T) {
			method, ok := LookupFunction(basetypes.LanguageGo, "github.com/valyala/fasthttp", name)
			require.True(t, ok)
			require.Equal(t, expected, method.ContentModel.Effects)
			require.Equal(t, []int{1}, method.ContentModel.CompleteReturns)
		})
	}
	for _, receiver := range []string{"Client", "HostClient"} {
		t.Run(receiver, func(t *testing.T) {
			method, ok := LookupReceiverMethod(basetypes.LanguageGo, "github.com/valyala/fasthttp", receiver, "Get")
			require.True(t, ok)
			require.Equal(t, expected, method.ContentModel.Effects)
		})
	}
}

func TestOkHttpRequestBuilderURLPreservesBuilderType(t *testing.T) {
	for _, language := range []string{basetypes.LanguageJava, basetypes.LanguageKotlin} {
		method, ok := LookupReceiverMethod(language, "okhttp3.Request", "Builder", "url")
		require.True(t, ok, "language=%s", language)
		require.Equal(t, "okhttp3.Request", method.PackagePath)
		require.Equal(t, []string{"Builder"}, method.ReturnTypes)
		require.True(t, method.ArgCount.IsExact())
		require.Equal(t, 1, method.ArgCount.Min)
		require.Nil(t, method.ContentModel, "setting a URL does not make it response content")
	}
}
