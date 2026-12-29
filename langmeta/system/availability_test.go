package system

import (
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestCallableAvailabilitySharesCatalogContracts checks builtins, standard methods and platform functions.
func TestCallableAvailabilitySharesCatalogContracts(t *testing.T) {
	for _, tc := range []struct {
		language, pkg, receiver, name, version, platform string
		layer                                            basetypes.SystemLayer
		want                                             bool
	}{
		{"python", "", "str", "removeprefix", "3.9", "", basetypes.SystemLayerBuiltin, true},
		{"python", "", "str", "removeprefix", "3.8", "", basetypes.SystemLayerBuiltin, false},
		{"python", "", "str", "removeprefix", "", "", basetypes.SystemLayerBuiltin, false},
		{"java", "java.lang", "String", "strip", "11", "", basetypes.SystemLayerStdlib, true},
		{"java", "java.lang", "String", "strip", "8", "", basetypes.SystemLayerStdlib, false},
		{"java", "java.lang", "Character", "toChars", "1.4", "", basetypes.SystemLayerStdlib, false},
		{"java", "java.lang", "Character", "toChars", "1.5", "", basetypes.SystemLayerStdlib, true},
		{"java", "java.lang", "Character", "toChars", "", "", basetypes.SystemLayerStdlib, false},
		{"c", "windows.h", "", "GetCurrentProcessId", "", "windows", basetypes.SystemLayerStdlib, true},
		{"c", "windows.h", "", "GetCurrentProcessId", "", "linux", basetypes.SystemLayerStdlib, false},
		{"c", "windows.h", "", "GetCurrentProcessId", "", "", basetypes.SystemLayerStdlib, false},
	} {
		kind := basetypes.KindFunction
		if tc.receiver != "" {
			kind = basetypes.KindMethod
		}
		identity := SymbolIdentity{Language: tc.language, Package: tc.pkg, Receiver: tc.receiver, Name: tc.name, Kind: kind, Layer: tc.layer, Environment: basetypes.SystemEnvironment{Version: tc.version, Platform: tc.platform}}
		require.Equal(t, tc.want, CallableAvailability(identity).Allows(identity.Environment), "%+v", tc)
		if tc.layer == basetypes.SystemLayerStdlib {
			require.True(t, ValidateIdentity(identity).Resolved())
		}
	}
}

// TestAvailabilityAnnotationIsIndependentAndDetached preserves conditions without source-name inference.
func TestAvailabilityAnnotationIsIndependentAndDetached(t *testing.T) {
	AnnotateNodeAvailability(nil)
	for _, tc := range []struct {
		name, file string
		layer      basetypes.SystemLayer
		want       string
	}{
		{"removeprefix", "", basetypes.SystemLayerBuiltin, `{"since":"3.9"}`},
		{"strip", "", basetypes.SystemLayerBuiltin, ""},
		{"removeprefix", "app.py", basetypes.SystemLayerBuiltin, ""},
		{"removeprefix", "", "", ""},
	} {
		t.Run(tc.name+tc.file+string(tc.layer), func(t *testing.T) {
			node := &basetypes.Node{Name: tc.name, FilePath: tc.file, Language: basetypes.LanguagePython,
				Kind: basetypes.KindMethod, TypeName: "str", SystemLayer: tc.layer}
			AnnotateNodeAvailability(node)
			if tc.want == "" {
				require.Empty(t, node.Meta)
			} else {
				require.Equal(t, tc.want, node.Meta[basetypes.MetaCallableAvailability])
			}
		})
	}
	identity := SymbolIdentity{Language: basetypes.LanguageC, Layer: basetypes.SystemLayerStdlib,
		Package: "windows.h", Name: "GetCurrentProcessId", Kind: basetypes.KindFunction}
	availability := CallableAvailability(identity)
	availability.Platforms[0] = "linux"
	require.Equal(t, []string{"windows"}, CallableAvailability(identity).Platforms)
}
