package metaconfig

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestContentModelSignature rejects malformed identities and undeclared ports before catalog publication.
func TestContentModelSignature(t *testing.T) {
	max := 2
	arity := &basetypes.ArityRange{Min: 2, Max: &max}
	for _, test := range []struct {
		name    string
		change  func(*SymbolSpec)
		invalid bool
	}{
		{"valid", func(*SymbolSpec) {}, false},
		{"absent", func(s *SymbolSpec) { s.ContentModel = nil }, false},
		{"identity", func(s *SymbolSpec) { s.ContentModel.ID = " " }, true},
		{"version", func(s *SymbolSpec) { s.ContentModel.Version = 0 }, true},
		{"effects", func(s *SymbolSpec) { s.ContentModel.Effects = nil }, true},
		{"receiver state on function", func(s *SymbolSpec) { s.ContentModel.RequiresDefaultReceiver = true }, true},
		{"preserve state on function", func(s *SymbolSpec) { s.ContentModel.PreservesReceiverState = true }, true},
		{"zero receiver on function", func(s *SymbolSpec) { s.ContentModel.AcceptsZeroReceiver = true }, true},
		{"zero receiver without guard", func(s *SymbolSpec) {
			s.Kind = string(CallableMethod)
			s.ContentModel.AcceptsZeroReceiver = true
		}, true},
		{"guarded zero receiver", func(s *SymbolSpec) {
			s.Kind = string(CallableMethod)
			s.ContentModel.RequiresDefaultReceiver = true
			s.ContentModel.AcceptsZeroReceiver = true
		}, false},
		{"unknown state", func(s *SymbolSpec) { s.ContentModel.DefaultReturnState = "unknown" }, true},
		{"fresh state", func(s *SymbolSpec) { s.ContentModel.DefaultReturnState = basetypes.ContentStateFresh }, false},
		{"receiver state without guard", func(s *SymbolSpec) {
			s.Kind = string(CallableMethod)
			s.ContentModel.DefaultReturnState = basetypes.ContentStateReceiver
		}, true},
		{"receiver state with guard", func(s *SymbolSpec) {
			s.Kind = string(CallableMethod)
			s.ContentModel.DefaultReturnState = basetypes.ContentStateReceiver
			s.ContentModel.RequiresDefaultReceiver = true
		}, false},
		{"duplicate return", func(s *SymbolSpec) { s.ContentModel.CompleteReturns = []int{0, 0} }, true},
		{"unknown return", func(s *SymbolSpec) { s.ContentModel.CompleteReturns = []int{2} }, true},
		{"negative port", func(s *SymbolSpec) { s.ContentModel.Effects[0].From.Position = -1 }, true},
		{"unknown argument", func(s *SymbolSpec) { s.ContentModel.Effects[0].From.Position = 3 }, true},
		{"all arguments", func(s *SymbolSpec) {
			s.ContentModel.Effects[0].From = basetypes.ContentPort{Kind: basetypes.ContentPortArgument, AllArguments: true}
		}, false},
		{"all arguments with position", func(s *SymbolSpec) {
			s.ContentModel.Effects[0].From = basetypes.ContentPort{Kind: basetypes.ContentPortArgument, Position: 1, AllArguments: true}
		}, true},
		{"all arguments destination", func(s *SymbolSpec) { s.ContentModel.Effects[0].To.AllArguments = true }, true},
		{"external destination", func(s *SymbolSpec) { s.ContentModel.Effects[0].To.Kind = basetypes.ContentPortExternal }, true},
		{"receiver function", func(s *SymbolSpec) {
			s.ContentModel.Effects[0].From = basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}
		}, true},
		{"unknown kind", func(s *SymbolSpec) { s.ContentModel.Effects[0].From.Kind = "wildcard" }, true},
		{"callback source", func(s *SymbolSpec) { s.ContentModel.Effects[0].From.Kind = basetypes.ContentPortCallback }, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			symbol := SymbolSpec{Kind: string(CallableFunction), ReturnTypes: []string{"[]byte", "error"}, ContentModel: &basetypes.ContentModel{
				ID: "go.io.ReadAll", Version: 1, CompleteReturns: []int{0, 1}, Effects: []basetypes.ContentEffect{{
					From: basetypes.ContentPort{Kind: basetypes.ContentPortArgument, Position: 1}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn},
				}},
			}}
			test.change(&symbol)
			if err := validateContentModel(symbol, arity, test.name); (err != nil) != test.invalid {
				t.Fatalf("error=%v, invalid=%v", err, test.invalid)
			}
		})
	}
}
