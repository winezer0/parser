package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoGRPC_StubVarDetection(t *testing.T) {
	src := []byte(`package foo

import "google.golang.org/grpc"

func Connect(conn *grpc.ClientConn) {
	userClient := pb.NewUserClient(conn)
	userClient.GetUser(ctx, &pb.GetUserRequest{})
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Verify gRPC stub call edge generation
	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	found := false
	for _, e := range calls {
		if e.Meta != nil {
			if len(e.Vias) == 1 && e.Vias[0] == basetypes.ViaGRPCStub {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("expected gRPC stub call edge with via=grpc.stub")
	}
}

func TestGoGRPC_ServiceNameExtraction(t *testing.T) {
	// Test grpcServiceFromClientCtor
	tests := []struct {
		input    string
		expected string
		ok       bool
	}{
		{"NewUserClient", "User", true},
		{"NewOrderServiceClient", "OrderService", true},
		{"Client", "", false},
		{"New", "", false},
		{"getUser", "", false},
	}
	for _, tt := range tests {
		result, ok := grpcServiceFromClientCtor(tt.input)
		if result != tt.expected || ok != tt.ok {
			t.Errorf("grpcServiceFromClientCtor(%q) = (%q, %v), want (%q, %v)", tt.input, result, ok, tt.expected, tt.ok)
		}
	}
}

func TestGoGRPC_RegisterNameExtraction(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		ok       bool
	}{
		{"RegisterUserServer", "User", true},
		{"RegisterOrderServiceServer", "OrderService", true},
		{"Server", "", false},
		{"Register", "", false},
	}
	for _, tt := range tests {
		result, ok := grpcServiceFromRegister(tt.input)
		if result != tt.expected || ok != tt.ok {
			t.Errorf("grpcServiceFromRegister(%q) = (%q, %v), want (%q, %v)", tt.input, result, ok, tt.expected, tt.ok)
		}
	}
}

func TestGoGRPC_InlineChainDetection(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		ok       bool
	}{
		{"pkg.NewUserClient(conn)", "User", true},
		{"NewUserClient(conn)", "User", true},
		{"pkg.NewUserClient(conn).GetUser(ctx)", "", false},
		{"getUser()", "", false},
	}
	for _, tt := range tests {
		result, ok := grpcServiceFromInlineChain(tt.input)
		if result != tt.expected || ok != tt.ok {
			t.Errorf("grpcServiceFromInlineChain(%q) = (%q, %v), want (%q, %v)", tt.input, result, ok, tt.expected, tt.ok)
		}
	}
}

func TestGoGRPC_MetadataOnEdge(t *testing.T) {
	src := []byte(`package foo

import pb "example.com/proto"

func Handler(conn interface{}) {
	client := pb.NewUserServiceClient(conn)
	client.GetUser(ctx, &pb.GetUserRequest{})
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	for _, e := range calls {
		if e.Meta != nil {
			if len(e.Vias) == 1 && e.Vias[0] == basetypes.ViaGRPCStub {
				// Verify grpc_service and grpc_method metadata
				if _, ok := e.Meta[basetypes.MetaGRPCService]; !ok {
					t.Error("expected grpc_service meta on gRPC stub edge")
				}
				if _, ok := e.Meta[basetypes.MetaGRPCMethod]; !ok {
					t.Error("expected grpc_method meta on gRPC stub edge")
				}
				return
			}
		}
	}
	t.Error("expected gRPC stub call edge not found")
}

func TestGoGRPC_NonGRPCNotDetected(t *testing.T) {
	src := []byte(`package foo

func Process(data []byte) {
	userClient := NewProcessor(data)
	userClient.Process()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	for _, e := range calls {
		if e.Meta != nil {
			if len(e.Vias) == 1 && e.Vias[0] == basetypes.ViaGRPCStub {
				t.Error("non-gRPC call should not be detected as gRPC stub")
			}
		}
	}
}

func TestGoGRPC_ServiceMeta(t *testing.T) {
	src := []byte(`package foo

import pb "example.com/proto"

func Handler(conn interface{}) {
	client := pb.NewOrderServiceClient(conn)
	client.GetOrder(ctx, &pb.GetOrderRequest{})
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	for _, e := range calls {
		if e.Meta != nil {
			if svc, ok := e.Meta[basetypes.MetaGRPCService].(string); ok && svc == "OrderService" {
				if method, ok := e.Meta[basetypes.MetaGRPCMethod].(string); ok && method == "GetOrder" {
					return
				}
			}
		}
	}
	t.Error("expected gRPC stub call with service=OrderService, method=GetOrder")
}

// TestGoGRPCRegisterCallRetainsServiceAndImplementation verifies server registration metadata.
func TestGoGRPCRegisterCallRetainsServiceAndImplementation(t *testing.T) {
	src := []byte(`package foo

import pb "example.com/proto"

func Register(server any, implementation any) {
	pb.RegisterUserServer(server, implementation)
}
`)
	result, err := NewGoExtractor().Extract("grpc-register.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 6 || edge.Meta[basetypes.MetaGRPCRegisterService] != "User" {
			continue
		}
		if edge.Meta[basetypes.MetaGRPCRegisterImpl] != "implementation" {
			t.Fatalf("gRPC registration metadata=%v", edge.Meta)
		}
		return
	}
	t.Fatal("missing gRPC registration call metadata")
}
