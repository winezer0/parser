package system

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
	"github.com/winezer0/parser/langmeta/stdlib"
)

// TestSignatureMetadataRetainsDeclarationsOnly checks public metadata without exposing or mutating executable models.
func TestSignatureMetadataRetainsDeclarationsOnly(t *testing.T) {
	for _, file := range []string{"", "Service.java"} {
		t.Run(file, func(t *testing.T) {
			node := &basetypes.Node{Name: "append", TypeName: "StringBuilder", PkgName: "java.lang", Kind: basetypes.KindMethod,
				Language: basetypes.LanguageJava, ModuleClass: basetypes.ModuleStandardLibrary, FilePath: file}
			AnnotateNodeAvailability(node)
			if file != "" {
				require.Empty(t, node.Meta, "a source homonym must not receive catalog declarations")
				return
			}
			wire, ok := node.Meta[basetypes.MetaCallableSignatures].(string)
			require.True(t, ok)
			var actual []callshape.Signature
			require.NoError(t, json.Unmarshal([]byte(wire), &actual))
			method, found := stdlib.LookupReceiverMethod(basetypes.LanguageJava, "java.lang", "StringBuilder", "append")
			require.True(t, found)
			require.Len(t, actual, len(method.Signatures))
			for i, signature := range actual {
				require.Equal(t, method.Signatures[i].ArgCount, signature.ArgCount)
				require.Equal(t, method.Signatures[i].ParamTypes, signature.ParamTypes)
				require.Equal(t, method.Signatures[i].ReturnTypes, signature.ReturnTypes)
				require.Nil(t, signature.ContentModel)
				require.NotNil(t, method.Signatures[i].ContentModel, "public projection must not mutate the shared catalog")
			}
		})
	}
}
