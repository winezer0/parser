package graphrelations

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestNormalizeRoutePath(t *testing.T) {
	cases := []struct {
		name      string
		rawPath   string
		wantPath  string
		wantNames []string
	}{
		{
			name:      "colon style",
			rawPath:   "/users/:id",
			wantPath:  "/users/{p1}",
			wantNames: []string{"id"},
		},
		{
			name:      "django style with type",
			rawPath:   "/users/<int:id>",
			wantPath:  "/users/{p1}",
			wantNames: []string{"id"},
		},
		{
			name:      "braced style already canonical",
			rawPath:   "/users/{id}",
			wantPath:  "/users/{p1}",
			wantNames: []string{"id"},
		},
		{
			name:      "multiple params",
			rawPath:   "/workspaces/:wid/tags/:id",
			wantPath:  "/workspaces/{p1}/tags/{p2}",
			wantNames: []string{"wid", "id"},
		},
		{
			name:      "leading slash ensured",
			rawPath:   "users/:id",
			wantPath:  "/users/{p1}",
			wantNames: []string{"id"},
		},
		{
			name:      "trailing slash removed",
			rawPath:   "/users/:id/",
			wantPath:  "/users/{p1}",
			wantNames: []string{"id"},
		},
		{
			name:      "root path preserved",
			rawPath:   "/",
			wantPath:  "/",
			wantNames: nil,
		},
		{
			name:      "no params",
			rawPath:   "/api/health",
			wantPath:  "/api/health",
			wantNames: nil,
		},
		{
			name:      "scheme plus host stripped",
			rawPath:   "http://api.example.com/v1/users",
			wantPath:  "/v1/users",
			wantNames: nil,
		},
		{
			name:      "template literal prefix stripped",
			rawPath:   "${API_URL}/users",
			wantPath:  "/users",
			wantNames: nil,
		},
		{
			name:      "inline template param",
			rawPath:   "/users/${id}",
			wantPath:  "/users/{p1}",
			wantNames: []string{"id"},
		},
		{
			name:      "dart style param",
			rawPath:   "/v1/tucks/$id",
			wantPath:  "/v1/tucks/{p1}",
			wantNames: []string{"id"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotPath, gotNames := NormalizeRoutePath(tc.rawPath)
			if gotPath != tc.wantPath {
				t.Errorf("path: want %q, got %q", tc.wantPath, gotPath)
			}
			if len(gotNames) != len(tc.wantNames) {
				t.Errorf("names: want %v, got %v", tc.wantNames, gotNames)
				return
			}
			for i, w := range tc.wantNames {
				if gotNames[i] != w {
					t.Errorf("names[%d]: want %q, got %q", i, w, gotNames[i])
				}
			}
		})
	}
}

func TestNormalizeRouteOwnerID(t *testing.T) {
	tests := []struct {
		name      string
		candidate string
		valid     bool
	}{
		{name: "file", candidate: basetypes.ToNode{NodeKind: basetypes.KindFile, Name: "routes.go", IsResolved: true}.ToNodeID(), valid: true},
		{name: "resolved function", candidate: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "setup", IsResolved: true}.ToNodeID(), valid: true},
		{name: "closure", candidate: basetypes.ToNode{NodeKind: basetypes.KindClosure, Name: "literal", IsResolved: true}.ToNodeID(), valid: true},
		{name: "unresolved method preserves precision", candidate: basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "external", IsResolved: false}.ToNodeID(), valid: true},
		{name: "empty", candidate: "", valid: false},
		{name: "raw path", candidate: "routes.go", valid: false},
		{name: "malformed unified id", candidate: "NODE::[function]::[setup]", valid: false},
		{name: "field", candidate: basetypes.ToNode{NodeKind: basetypes.KindField, Name: "value", IsResolved: true}.ToNodeID(), valid: false},
		{name: "type", candidate: basetypes.ToNode{NodeKind: basetypes.KindType, Name: "Controller", IsResolved: true}.ToNodeID(), valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := NormalizeRouteOwnerID(nil, test.candidate)
			if ok != test.valid || (test.valid && got != test.candidate) || (!test.valid && got != "") {
				t.Fatalf("owner = %q, %v; want %q, %v", got, ok, test.candidate, test.valid)
			}
		})
	}
}

// TestNormalizeNativeRouteOwner requires structured facts for opaque route owners.
func TestNormalizeNativeRouteOwner(t *testing.T) {
	owner := &basetypes.Node{Kind: basetypes.KindClosure, Name: "register", FilePath: "routes.go", StartLine: 2}
	owner.ID = owner.IdentityTarget().NativeNodeID()
	field := &basetypes.Node{Kind: basetypes.KindField, Name: "handler", FilePath: "routes.go", StartLine: 4}
	field.ID = field.IdentityTarget().NativeNodeID()
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{owner, field}}
	if id, ok := NormalizeRouteOwnerID(result, owner.ID); !ok || id != owner.ID {
		t.Fatalf("owner = %q, %v; want %q", id, ok, owner.ID)
	}
	for _, candidate := range []string{field.ID, (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "missing"}).NativeNodeID()} {
		if id, ok := NormalizeRouteOwnerID(result, candidate); ok || id != "" {
			t.Fatalf("invalid owner accepted: %q", candidate)
		}
	}
}

func TestBuildContractID(t *testing.T) {
	cases := []struct {
		name   string
		typ    string
		method string
		path   string
		want   string
	}{
		{
			name:   "http get",
			typ:    "http",
			method: "GET",
			path:   "/api/users/{p1}",
			want:   "http::GET::/api/users/{p1}",
		},
		{
			name:   "http post",
			typ:    "http",
			method: "POST",
			path:   "/api/users",
			want:   "http::POST::/api/users",
		},
		{
			name:   "no method",
			typ:    "pubsub",
			method: "",
			path:   "orders.created",
			want:   "pubsub::orders.created",
		},
		{
			name:   "grpc",
			typ:    "grpc",
			method: "",
			path:   "user.UserService.GetUser",
			want:   "grpc::user.UserService.GetUser",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildContractID(tc.typ, tc.method, tc.path)
			if got != tc.want {
				t.Errorf("want %q, got %q", tc.want, got)
			}
		})
	}
}

func TestBuildTopicContractID(t *testing.T) {
	tests := []struct {
		name, transport, namespace, topic, want string
	}{
		{"kafka topic", "Kafka", "", ` "Orders.Created" `, "topic::kafka::Orders.Created"},
		{"rabbit alias", "amqp", "billing", "orders", "topic::rabbitmq::billing::orders"},
		{"unknown transport", "pubsub", "", "events", "topic::unknown::events"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := BuildTopicContractID(test.transport, test.namespace, test.topic); got != test.want {
				t.Fatalf("BuildTopicContractID() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestPubSubRoleForMethod(t *testing.T) {
	tests := map[string]string{
		"PublishAsync":    basetypes.PubSubRolePublish,
		"consume":         basetypes.PubSubRoleSubscribe,
		"remove_listener": basetypes.PubSubRoleUnknown,
		"Flush":           basetypes.PubSubRoleUnknown,
		"unknown":         basetypes.PubSubRoleUnknown,
	}
	for method, want := range tests {
		if got := PubSubRoleForMethod(method); got != want {
			t.Fatalf("PubSubRoleForMethod(%q) = %q, want %q", method, got, want)
		}
	}
}
