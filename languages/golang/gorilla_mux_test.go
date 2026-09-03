package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoGorillaMuxRoutes(t *testing.T) {
	source := []byte(`package p
import "github.com/gorilla/mux"
func list() {}
func create() {}
func setup() {
 r := mux.NewRouter()
 api := r.PathPrefix("/api").Subrouter()
 api.HandleFunc("/users", list).Methods("GET")
 api.HandleFunc("/users", create).Methods("POST", "PUT")
}`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"GET:/api/users": false, "POST:/api/users": false, "PUT:/api/users": false}
	for _, node := range result.Nodes {
		if node == nil || node.Meta == nil || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkGorillaMux || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		key := node.Meta[basetypes.MetaHTTPMethod].(string) + ":" + node.Meta[basetypes.MetaPath].(string)
		if _, ok := want[key]; ok {
			want[key] = true
		}
	}
	for key, found := range want {
		if !found {
			t.Fatalf("missing Gorilla mux route %s", key)
		}
	}
}

func TestGoGorillaMuxRouteWithoutMethodsIsAny(t *testing.T) {
	source := []byte(`package p
import "github.com/gorilla/mux"
func handler() {}
func setup() { r := mux.NewRouter(); r.HandleFunc("/health", handler) }`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkGorillaMux && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			if node.Meta[basetypes.MetaHTTPMethod] != "ANY" {
				t.Fatalf("method = %v, want ANY", node.Meta[basetypes.MetaHTTPMethod])
			}
			return
		}
	}
	t.Fatal("missing Gorilla mux route")
}

func TestGoGorillaMuxTypedRouterParameter(t *testing.T) {
	source := []byte(`package p
import "github.com/gorilla/mux"
func handler() {}
func setup(r *mux.Router) { r.HandleFunc("/health", handler).Methods("GET") }`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkGorillaMux && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			return
		}
	}
	t.Fatal("missing typed Gorilla mux route")
}
