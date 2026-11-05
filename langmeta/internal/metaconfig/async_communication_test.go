package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestAsyncCommunication validates independent creation and consumption slots without guessing signatures.
func TestAsyncCommunication(t *testing.T) {
	creation := basetypes.AsyncCommunicationProtocol{CallbackArgument: 3, InputArgument: 4, InputParameter: 1, HandleArgument: 1}
	consumption := basetypes.AsyncCommunicationProtocol{HandleArgument: 1, ResultArgument: 2}
	for _, name := range []string{"absent", "create", "consume", "duplicate", "outside", "negative", "missing handle", "missing parameter", "mixed", "unknown signature", "payload conflict", "method"} {
		t.Run(name, func(t *testing.T) {
			max := 4
			arity := &basetypes.ArityRange{Min: 4, Max: &max}
			spec := SymbolSpec{Package: "fixture", Name: "communicate", Kind: "function", AsyncCommunication: creation}
			switch name {
			case "absent":
				spec.AsyncCommunication = basetypes.AsyncCommunicationProtocol{}
			case "consume":
				spec.AsyncCommunication = consumption
			case "duplicate":
				spec.AsyncCommunication.InputArgument = 3
			case "outside":
				spec.AsyncCommunication.InputArgument = 5
			case "negative":
				spec.AsyncCommunication.InputArgument = -1
			case "missing handle":
				spec.AsyncCommunication.HandleArgument = 0
			case "missing parameter":
				spec.AsyncCommunication.InputParameter = 0
			case "mixed":
				spec.AsyncCommunication.ResultArgument = 2
			case "unknown signature":
				arity = nil
			case "payload conflict":
				spec.AsyncPayloadArgument = 1
			case "method":
				spec.Kind = "method"
			}
			err := validateAsyncCommunication(spec, arity, "fixture")
			require.Equal(t, name == "absent" || name == "create" || name == "consume", err == nil)
		})
	}
}
