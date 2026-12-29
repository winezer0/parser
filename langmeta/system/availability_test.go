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
		{"c", "windows.h", "", "GetCurrentProcessId", "", "windows", basetypes.SystemLayerStdlib, true},
		{"c", "windows.h", "", "GetCurrentProcessId", "", "linux", basetypes.SystemLayerStdlib, false},
		{"c", "windows.h", "", "GetCurrentProcessId", "", "", basetypes.SystemLayerStdlib, false},
	} {
		kind := basetypes.KindFunction
		if tc.receiver != "" {
			kind = basetypes.KindMethod
		}
		identity := SymbolIdentity{Language: tc.language, Package: tc.pkg, Receiver: tc.receiver, Name: tc.name, Kind: kind, Layer: tc.layer, Environment: basetypes.SystemEnvironment{Version: tc.version, Platform: tc.platform}}
		require.Equal(t, tc.want, CallableAvailable(identity), "%+v", tc)
		if tc.layer == basetypes.SystemLayerStdlib {
			require.Equal(t, tc.want, ValidateIdentity(identity).Resolved())
		}
	}
}
