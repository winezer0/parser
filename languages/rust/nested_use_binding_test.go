package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustNestedUseGroupProducesLeafBindings checks precise import leaves.
func TestRustNestedUseGroupProducesLeafBindings(t *testing.T) {
	const source = `use crate::{model::{User, Order}, service::Repo};`
	result, err := NewRustExtractor().Extract("nested_use.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, fact := range result.ImportBindingFacts {
		if fact.ModuleClass != basetypes.ModuleLocalProject {
			t.Errorf("%s module class=%v", fact.LocalName, fact.ModuleClass)
		}
		got[fact.LocalName] = fact.RawImportPath
	}
	for name, want := range map[string]string{"User": "crate::model::User", "Order": "crate::model::Order", "Repo": "crate::service::Repo"} {
		if got[name] != want {
			t.Errorf("%s path=%q, want %q", name, got[name], want)
		}
	}
	if len(got) != 3 {
		t.Errorf("binding count=%d, want 3: %v", len(got), got)
	}
}

// TestRustUseSelfBindsModuleName checks the namespace leaf of a use group.
func TestRustUseSelfBindsModuleName(t *testing.T) {
	const source = `use crate::model::{self, User};`
	result, err := NewRustExtractor().Extract("self_use.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]basetypes.ImportBindingFact{}
	for _, fact := range result.ImportBindingFacts {
		got[fact.LocalName] = fact
	}
	if _, invalid := got["self"]; invalid {
		t.Fatalf("invalid self binding: %+v", got["self"])
	}
	module, ok := got["model"]
	if !ok || module.ImportPath != "crate::model" || module.BindingKind != basetypes.ImportBindingKindNamespace {
		t.Errorf("model binding=%+v found=%v", module, ok)
	}
	user, ok := got["User"]
	if !ok || user.ImportPath != "crate::model" || user.BindingKind != basetypes.ImportBindingKindNamed {
		t.Errorf("User binding=%+v found=%v", user, ok)
	}
}
