package jsts

import "testing"

func TestJSStoreFactoryCallNames(t *testing.T) {
	expected := []string{"create", "createStore", "configureStore", "createSlice", "defineStore", "makeAutoObservable", "makeObservable", "observable"}
	for _, name := range expected {
		if !jsStoreFactoryCallNames[name] {
			t.Errorf("expected %q to be a store factory call name", name)
		}
	}
}

func TestJSIsStoreOptionKey(t *testing.T) {
	if !JSIsStoreOptionKey("actions") {
		t.Error("expected 'actions' to be a store option key")
	}
	if !JSIsStoreOptionKey("reducers") {
		t.Error("expected 'reducers' to be a store option key")
	}
	if JSIsStoreOptionKey("data") {
		t.Error("expected 'data' not to be a store option key")
	}
}

func TestJSParseGetStateChain(t *testing.T) {
	binding, ok := JSParseGetStateChain("useStore.getState()")
	if !ok || binding != "useStore" {
		t.Fatalf("expected useStore, got %q", binding)
	}

	_, ok = JSParseGetStateChain("foo.bar()")
	if ok {
		t.Fatal("expected false for non-getState chain")
	}
}
