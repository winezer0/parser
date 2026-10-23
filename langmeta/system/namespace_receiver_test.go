package system

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
)

// TestNamespaceReceiverProof keeps catalog attribution separate from uncertain or shadowed import lookup.
func TestNamespaceReceiverProof(t *testing.T) {
	for _, mode := range []string{"unique", "irrelevant fact", "sibling import", "two imports", "alias", "local value", "local type", "incomplete", "unknown member", "missing namespace", "missing query", "wrong language"} {
		t.Run(mode, func(t *testing.T) {
			start, end := basetypes.LexicalPosition{Line: 1, Column: 1}, basetypes.LexicalPosition{Line: 10, Column: 1}
			facts := &basetypes.LexicalSnapshot{Version: basetypes.LexicalVersion, Complete: mode != "incomplete", Scopes: []basetypes.LexicalScopeFact{
				{ID: 1, Kind: basetypes.LexicalFile, Start: start, End: end},
				{ID: 2, ParentID: 1, Kind: basetypes.LexicalBlock, Dynamic: true, Start: start, End: end},
				{ID: 3, ParentID: 2, Kind: basetypes.LexicalBlock, Start: start, End: end},
				{ID: 4, ParentID: 3, Kind: basetypes.LexicalBlock, Start: start, End: end},
			}, Bindings: []basetypes.LexicalBindingFact{{Name: "System.Diagnostics", TypeName: "System.Diagnostics", Namespace: basetypes.LexicalNamespaceType, Kind: basetypes.LexicalImport, ScopeID: 3, Declaration: start, VisibleFrom: start, InitializedAt: &start}}}
			request := NamespaceReceiverRequest{Language: basetypes.LanguageCSharp, Receiver: "Process", Method: "Start", Position: basetypes.LexicalPosition{Line: 5, Column: 1}}
			switch mode {
			case "irrelevant fact":
				facts.Bindings = append(facts.Bindings, basetypes.LexicalBindingFact{Name: "other", Kind: basetypes.LexicalVariable, ScopeID: 4, Declaration: start, VisibleFrom: start, InitializedAt: &start})
			case "sibling import":
				at := basetypes.LexicalPosition{Line: 8, Column: 1}
				facts.Scopes[3].End = basetypes.LexicalPosition{Line: 7, Column: 1}
				facts.Scopes = append(facts.Scopes, basetypes.LexicalScopeFact{ID: 5, ParentID: 3, Kind: basetypes.LexicalBlock, Start: at, End: end})
				facts.Bindings = append(facts.Bindings, basetypes.LexicalBindingFact{Name: "Other", TypeName: "Other", Namespace: basetypes.LexicalNamespaceType, Kind: basetypes.LexicalImport, ScopeID: 5, Declaration: at, VisibleFrom: at, InitializedAt: &at})
			case "two imports":
				other := facts.Bindings[0]
				other.Name, other.TypeName = "Other", "Other"
				facts.Bindings = append(facts.Bindings, other)
			case "alias":
				facts.Bindings[0].Name = "Alias"
			case "local value", "local type":
				binding := basetypes.LexicalBindingFact{Name: "Process", Kind: basetypes.LexicalVariable, ScopeID: 4, Declaration: start, VisibleFrom: start, InitializedAt: &start}
				if mode == "local type" {
					binding.Namespace, binding.Kind = basetypes.LexicalNamespaceType, basetypes.LexicalType
				}
				facts.Bindings = append(facts.Bindings, binding)
			case "unknown member":
				request.Method = "Unknown"
			case "missing namespace":
				facts.Bindings = nil
			case "wrong language":
				request.Language = basetypes.LanguageJava
			}
			index, err := lexical.New(facts)
			require.NoError(t, err)
			var query basetypes.LexicalNamespaceQuery = index
			if mode == "missing query" {
				query = nil
			}
			decision := ResolveNamespaceReceiver(query, facts.Bindings, request)
			require.Equal(t, mode == "unique" || mode == "irrelevant fact" || mode == "sibling import", decision.Resolved())
			if decision.Resolved() {
				require.Equal(t, "System.Diagnostics", decision.Result.PackagePath)
				require.Equal(t, "Process", decision.Result.ReceiverType)
				require.Equal(t, "Start", decision.Result.Name)
			}
		})
	}
}
