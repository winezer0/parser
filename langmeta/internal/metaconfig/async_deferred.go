package metaconfig

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
)

const invalidAsyncDeferred = "%s deferred async callbacks require an exclusive factory argument or receiver lifecycle method"

// validateAsyncDeferred separates callback storage from actual activation and return consumption.
func validateAsyncDeferred(symbol SymbolSpec, arity *basetypes.ArityRange, context string) error {
	if err := ValidateAsyncPayloadArgument(symbol.AsyncDeferredCallbackArgument, arity, context); err != nil {
		return err
	}
	if symbol.AsyncDeferredCallbackArgument == 0 && !symbol.AsyncStartsReceiver && !symbol.AsyncReturnsReceiverCallback {
		return nil
	}
	if symbol.AsyncPayloadArgument != 0 || symbol.AsyncPayloadReceiver || symbol.AsyncCallbackArgument != 0 || symbol.AsyncCommunication != (basetypes.AsyncCommunicationProtocol{}) {
		return fmt.Errorf(invalidAsyncDeferred, context)
	}
	if symbol.AsyncDeferredCallbackArgument > 0 {
		if CallableKind(symbol.Kind) != CallableFactory || symbol.AsyncStartsReceiver || symbol.AsyncReturnsReceiverCallback {
			return fmt.Errorf(invalidAsyncDeferred, context)
		}
		return nil
	}
	if CallableKind(symbol.Kind) != CallableMethod || symbol.AsyncStartsReceiver && symbol.AsyncReturnsReceiverCallback {
		return fmt.Errorf(invalidAsyncDeferred, context)
	}
	return nil
}
