package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta"
)

// TestJDKHTTPReturnContracts retains actual carriers without assuming a BodyHandler's content semantics.
func TestJDKHTTPReturnContracts(t *testing.T) {
	for _, test := range []struct {
		pkg, receiver, name, result, resultPackage string
		arity                                      int
	}{
		{"java.net.http", "HttpClient", "newHttpClient", "HttpClient", "", 0},
		{"java.net.http", "HttpClient", "send", "HttpResponse<T>", "", 2},
		{"java.net.http", "HttpClient", "sendAsync", "CompletableFuture<HttpResponse<T>>", "java.util.concurrent", 2},
		{"java.net.http", "HttpRequest", "newBuilder", "Builder", "java.net.http.HttpRequest", 1},
		{"java.net.http.HttpRequest", "Builder", "build", "HttpRequest", "java.net.http", 0},
		{"java.net.http", "HttpResponse", "body", "T", "java.lang", 0},
		{"java.net.http.HttpResponse", "BodyHandlers", "ofString", "BodyHandler<String>", "", 0},
		{"java.net.http.HttpResponse", "BodyHandlers", "ofByteArray", "BodyHandler<byte[]>", "", 0},
		{"java.net.http.HttpResponse", "BodyHandlers", "ofInputStream", "BodyHandler<InputStream>", "", 0},
		{"java.net.http.HttpResponse", "BodyHandlers", "replacing", "BodyHandler<U>", "", 1},
		{"java.net.http.HttpResponse", "BodyHandlers", "discarding", "BodyHandler<Void>", "", 0},
		{"java.io", "InputStream", "readAllBytes", "byte[]", "", 0},
	} {
		t.Run(test.receiver+"/"+test.name, func(t *testing.T) {
			method, found := LookupReceiverMethod(basetypes.LanguageJava, test.pkg, test.receiver, test.name)
			require.True(t, found)
			require.Equal(t, test.result, langmeta.ReturnTypeAt(method.ReturnTypes, 0))
			require.Equal(t, test.resultPackage, method.ReturnPackage)
			require.True(t, method.ArgCount.Contains(test.arity))
			switch test.name {
			case "newHttpClient":
				require.NotNil(t, method.ContentModel)
				require.Equal(t, basetypes.ContentStateFresh, method.ContentModel.DefaultReturnState)
				require.Empty(t, method.ContentModel.CompleteReturns)
				require.Empty(t, method.ContentModel.Effects)
			case "body":
				require.NotNil(t, method.ContentModel)
				require.Equal(t, "java.httpresponse.body", method.ContentModel.ID)
				require.Len(t, method.ContentModel.RequiredOrigins, 1)
				require.Len(t, method.ContentModel.RequiredOrigins[0].AnyOf, 2)
				require.True(t, method.ContentModel.RequiredOrigins[0].AnyOf[0].RequiresDefaultReceiver)
				require.Equal(t, []string{"ofString", "ofByteArray", "ofInputStream"}, method.ContentModel.RequiredOrigins[0].AnyOf[0].Inputs[0].Names)
			case "readAllBytes":
				require.NotNil(t, method.ContentModel)
				require.Equal(t, "java.httpstream.readall", method.ContentModel.ID)
				require.Equal(t, "body", method.ContentModel.RequiredOrigins[0].Name)
				require.Equal(t, "send", method.ContentModel.RequiredOrigins[0].Inputs[0].AnyOf[0].Name)
			default:
				require.Nil(t, method.ContentModel)
			}
			_, wrongPackage := LookupReceiverMethod(basetypes.LanguageJava, "example.http", test.receiver, test.name)
			require.False(t, wrongPackage)
		})
	}
}
