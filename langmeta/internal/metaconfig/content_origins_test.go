package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestContentOriginSchema rejects unbounded, malformed and undeclared provenance conditions.
func TestContentOriginSchema(t *testing.T) {
	for _, name := range []string{"valid", "names", "alternatives", "mixed alternatives", "invalid alternative", "argument", "empty name set", "duplicate names", "spaced name", "conflicting names", "missing package", "missing name", "receiver spaces", "missing arity", "negative arity", "field", "parameter", "result port", "argument overflow", "receiver on function", "default function", "depth", "conditional fresh state", "conditional receiver state"} {
		t.Run(name, func(t *testing.T) {
			zero := 0
			origin := basetypes.ContentOrigin{Port: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}, Package: "example.http", Receiver: "Client", Name: "receive", Arity: &zero}
			symbol := SymbolSpec{Kind: string(CallableMethod), ReturnTypes: []string{"Body"}, ContentModel: &basetypes.ContentModel{ID: "test.origins", Version: 1, Effects: []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortExternal}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn}}}}}
			switch name {
			case "alternatives":
				origin = basetypes.ContentOrigin{AnyOf: []basetypes.ContentOrigin{origin}}
			case "mixed alternatives":
				origin.AnyOf = []basetypes.ContentOrigin{origin}
			case "invalid alternative":
				origin = basetypes.ContentOrigin{AnyOf: []basetypes.ContentOrigin{{}}}
			case "names":
				origin.Name, origin.Names = "", []string{"receive", "read"}
			case "empty name set":
				origin.Name, origin.Names = "", []string{""}
			case "duplicate names":
				origin.Name, origin.Names = "", []string{"read", "read"}
			case "spaced name":
				origin.Name, origin.Names = "", []string{" read"}
			case "conflicting names":
				origin.Names = []string{"read"}
			case "argument":
				origin.Port = basetypes.ContentPort{Kind: basetypes.ContentPortArgument, Position: 1}
			case "missing package":
				origin.Package = " "
			case "missing name":
				origin.Name = ""
			case "receiver spaces":
				origin.Receiver = " Client"
			case "missing arity":
				origin.Arity = nil
			case "negative arity":
				negative := -1
				origin.Arity = &negative
			case "field":
				origin.Port.Field = "body"
			case "parameter":
				origin.Port.Parameter = 1
			case "result port":
				origin.Port.Kind = basetypes.ContentPortReturn
			case "argument overflow":
				origin.Port = basetypes.ContentPort{Kind: basetypes.ContentPortArgument, Position: 2}
			case "receiver on function":
				symbol.Kind = string(CallableFunction)
			case "default function":
				origin.Receiver, origin.RequiresDefaultReceiver = "", true
			case "depth":
				for range basetypes.MaxContentOriginDepth {
					origin.Inputs = []basetypes.ContentOrigin{origin}
				}
			case "conditional fresh state":
				symbol.ContentModel.DefaultReturnState = basetypes.ContentStateFresh
			case "conditional receiver state":
				symbol.ContentModel.DefaultReturnState = basetypes.ContentStateReceiver
				symbol.ContentModel.RequiresDefaultReceiver = true
			}
			symbol.ContentModel.RequiredOrigins = []basetypes.ContentOrigin{origin}
			arity := basetypes.ExactArity(1)
			err := validateContentModel(symbol, &arity, name)
			if name == "valid" || name == "argument" || name == "names" || name == "alternatives" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

// TestStateOnlyFactoryContract permits metadata-only factories without declaring complete content.
func TestStateOnlyFactoryContract(t *testing.T) {
	for _, kind := range []CallableKind{CallableFunction, CallableMethod} {
		t.Run(string(kind), func(t *testing.T) {
			symbol := SymbolSpec{Kind: string(kind), ReturnTypes: []string{"Client"}, ContentModel: &basetypes.ContentModel{ID: "test.factory", Version: 1, DefaultReturnState: basetypes.ContentStateFresh}}
			arity := basetypes.ExactArity(0)
			require.NoError(t, validateContentModel(symbol, &arity, "factory"))
			symbol.ContentModel.CompleteReturns = []int{0}
			require.Error(t, validateContentModel(symbol, &arity, "factory"))
		})
	}
}

// TestStateOnlyPreservation cannot declare complete content or conditional state proof.
func TestStateOnlyPreservation(t *testing.T) {
	for _, name := range []string{"valid", "function", "complete", "conditional", "default receiver"} {
		t.Run(name, func(t *testing.T) {
			model := &basetypes.ContentModel{ID: "test.state", Version: 1, PreservesReceiverState: true}
			symbol := SymbolSpec{Kind: string(CallableMethod), ReturnTypes: []string{"Call"}, ContentModel: model}
			switch name {
			case "function":
				symbol.Kind = string(CallableFunction)
			case "complete":
				model.CompleteReturns = []int{0}
			case "conditional":
				model.RequiredOrigins = []basetypes.ContentOrigin{{}}
			case "default receiver":
				model.RequiresDefaultReceiver = true
			}
			arity := basetypes.ExactArity(1)
			err := validateContentModel(symbol, &arity, name)
			if name == "valid" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
