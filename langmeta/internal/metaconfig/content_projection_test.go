package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestContentProjectionSchema rejects unknown projection predicates and mixed alternatives.
func TestContentProjectionSchema(t *testing.T) {
	for _, projection := range []string{"", basetypes.ContentProjectionAwaited, basetypes.ContentProjectionSuccess, basetypes.ContentProjectionAwaitedSuccess, "unknown", " awaited"} {
		t.Run(projection, func(t *testing.T) {
			valid := projection != "unknown" && projection != " awaited"
			require.Equal(t, valid, contentProjectionValid(projection))
			zero := 0
			origin := basetypes.ContentOrigin{Port: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}, Package: "example", Name: "receive", Arity: &zero, ResultProjection: projection}
			require.Equal(t, valid, contentOriginInputsValid([]basetypes.ContentOrigin{origin}, true, 0, 1))
			if projection != "" {
				require.False(t, contentOriginAlternativeValid(basetypes.ContentOrigin{ResultProjection: projection}))
			}
		})
	}
}
