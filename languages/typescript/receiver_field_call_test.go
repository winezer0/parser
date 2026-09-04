package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTypeScriptCallUsesConstructorParameterPropertyType verifies this.field calls retain hard receiver evidence.
func TestTypeScriptCallUsesConstructorParameterPropertyType(t *testing.T) {
	src := []byte(`import { UserService } from "./service";
export class UserController {
  constructor(private readonly service: UserService) {}
  create(name: string): void {
    this.service.create(name);
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("controller.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Method != "create" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != "UserService" {
			t.Fatalf("receiver type = %#v, want UserService", edge.Meta[basetypes.MetaReceiverType])
		}
		if edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceTyped {
			t.Fatalf("receiver evidence = %#v, want typed", edge.Meta[basetypes.MetaReceiverEvidence])
		}
		return
	}
	t.Fatal("missing this.service.create call edge")
}

// TestTypeScriptOptionalFieldCallUsesOptionalParameterPropertyType verifies optional syntax preserves receiver evidence.
func TestTypeScriptOptionalFieldCallUsesOptionalParameterPropertyType(t *testing.T) {
	src := []byte(`import { UserService } from "./service";
export class UserController {
  constructor(private readonly service?: UserService) {}
  create(name: string): void {
    this.service?.create(name);
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("controller.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Method != "create" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != "UserService" {
			t.Fatalf("receiver type = %#v, want UserService", edge.Meta[basetypes.MetaReceiverType])
		}
		if edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceTyped {
			t.Fatalf("receiver evidence = %#v, want typed", edge.Meta[basetypes.MetaReceiverEvidence])
		}
		return
	}
	t.Fatal("missing this.service?.create call edge")
}
