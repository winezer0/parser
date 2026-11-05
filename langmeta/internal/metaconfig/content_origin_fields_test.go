package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestContentOriginResultFieldSchema permits one explicit property without weakening input-port guards.
func TestContentOriginResultFieldSchema(t *testing.T) {
	for _, field := range []string{"", "body", " body", "body ", "body.name", "*", "body[0]", "body/name", "body?", basetypes.ContentStorageField} {
		t.Run(field, func(t *testing.T) {
			zero := 0
			origin := basetypes.ContentOrigin{Port: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}, Package: "example.http", Receiver: "Call", Name: "execute", Arity: &zero, ResultField: field}
			symbol := SymbolSpec{Kind: string(CallableMethod)}
			arity := basetypes.ExactArity(0)
			require.Equal(t, field == "" || field == "body", contentOriginsValid(symbol, &arity, []basetypes.ContentOrigin{origin}))
			origin.AnyOf = []basetypes.ContentOrigin{origin}
			require.False(t, contentOriginAlternativeValid(origin))
		})
	}
}
