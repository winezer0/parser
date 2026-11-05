package metaconfig

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
)

const invalidAsyncCommunication = "%s async communication requires distinct declared handle/input/callback or handle/result positions"

// validateAsyncCommunication rejects ambiguous creation and consumption contracts.
func validateAsyncCommunication(symbol SymbolSpec, arity *basetypes.ArityRange, context string) error {
	protocol := symbol.AsyncCommunication
	if protocol == (basetypes.AsyncCommunicationProtocol{}) {
		return nil
	}
	if symbol.AsyncPayloadArgument != 0 || symbol.AsyncPayloadReceiver || symbol.AsyncCallbackArgument != 0 || CallableKind(symbol.Kind) != CallableFunction {
		return fmt.Errorf(invalidAsyncCommunication, context)
	}
	positions := []int{protocol.CallbackArgument, protocol.InputArgument, protocol.HandleArgument, protocol.ResultArgument}
	seen := map[int]bool{}
	for _, position := range positions {
		if err := ValidateAsyncPayloadArgument(position, arity, context); err != nil {
			return err
		}
		if position > 0 && seen[position] {
			return fmt.Errorf(invalidAsyncCommunication, context)
		}
		seen[position] = position > 0
	}
	creation := protocol.CallbackArgument > 0 && protocol.InputArgument > 0 && protocol.InputParameter > 0 && protocol.ResultArgument == 0
	consumption := protocol.CallbackArgument == 0 && protocol.InputArgument == 0 && protocol.InputParameter == 0 && protocol.ResultArgument > 0
	if protocol.HandleArgument <= 0 || !creation && !consumption {
		return fmt.Errorf(invalidAsyncCommunication, context)
	}
	return nil
}
