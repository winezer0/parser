package golang

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoConfigCallsRejectMissingKeys prevents fallback arguments from becoming configuration keys.
func TestGoConfigCallsRejectMissingKeys(t *testing.T) {
	for _, expression := range []string{`os.Getenv()`, `os.Getenv("")`, `os.Getenv(key, "fallback")`} {
		t.Run(expression, func(t *testing.T) {
			call, src := callExprInFunc(t, expression)
			source, op, key, ok := detectGoConfigKey(call, "os", "Getenv", nil, src)
			if ok || source != "" || op != "" || key != "" {
				t.Fatalf("configuration=(%q,%q,%q,%t)", source, op, key, ok)
			}
		})
	}
}

// TestGoRouterCallbackBoundaries requires a declared callback parameter before creating a child router.
func TestGoRouterCallbackBoundaries(t *testing.T) {
	for _, tc := range []struct{ expression, want string }{
		{`router.Route()`, ""},
		{`router.Route("/x", callback)`, ""},
		{`router.Route("/x", func(){})`, ""},
		{`router.Route("/x", func(child chi.Router){})`, "child"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			call, src := callExprInFunc(t, tc.expression)
			if got := goRouterClosureParameter(call, src); got != tc.want {
				t.Fatalf("child router=%q, want %q", got, tc.want)
			}
		})
	}
}

// TestGoGinCallbackPositions distinguishes framework handler and middleware order.
func TestGoGinCallbackPositions(t *testing.T) {
	for _, tc := range []struct {
		expression, framework string
		handlers, middleware  []string
	}{
		{`router.GET("/x")`, basetypes.FrameworkGin, nil, nil},
		{`router.GET("/x", Auth, api.Handle)`, basetypes.FrameworkGin, []string{"api.Handle"}, []string{"Auth"}},
		{`router.GET("/x", api.Handle, Auth)`, basetypes.FrameworkEcho, []string{"api.Handle"}, []string{"Auth"}},
	} {
		t.Run(tc.expression+tc.framework, func(t *testing.T) {
			call, src := callExprInFunc(t, tc.expression)
			h, m := goRouteParticipants(call, src, tc.framework)
			if !reflect.DeepEqual(h, tc.handlers) || !reflect.DeepEqual(m, tc.middleware) {
				t.Fatalf("participants=%v,%v", h, m)
			}
		})
	}
}

// TestGoWebSocketCallsRejectDynamicPaths requires a nonempty literal upgrade path.
func TestGoWebSocketCallsRejectDynamicPaths(t *testing.T) {
	for _, expression := range []string{`router.Upgrade()`, `router.Upgrade("")`, `router.Upgrade(path)`, `router.Upgrade(makePath())`} {
		t.Run(expression, func(t *testing.T) {
			call, src := callExprInFunc(t, expression)
			if path, ok := detectGoWebSocket(call, "router", "Upgrade", src); ok || path != "" {
				t.Fatalf("path=%q, ok=%t", path, ok)
			}
		})
	}
}

// TestGoGinDispatcherFactKeepsOwner records the actual middleware dispatcher function.
func TestGoGinDispatcherFactKeepsOwner(t *testing.T) {
	result, err := NewGoExtractor().Extract("middleware.go", []byte(`package demo
func dispatch(handlers []func(), i int) { handlers[i]() }
func unrelated() {}
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction {
			continue
		}
		marked := node.Meta[basetypes.MetaGinDispatcher] == true
		if node.Name == "dispatch" {
			found = true
			if !marked {
				t.Fatal("missing dispatcher fact")
			}
		} else if marked {
			t.Fatalf("wrong dispatcher owner=%s", node.Name)
		}
	}
	if !found {
		t.Fatal("missing dispatcher function")
	}
}
