package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSInjectInitializerTypesMemberCall checks typed receiver evidence from inject().
func TestTSInjectInitializerTypesMemberCall(t *testing.T) {
	src := []byte(`import { inject } from '@angular/core';
class Service { run() {} }
class Controller {
  private service = inject(Service);
  execute() { this.service.run(); }
}`)
	result, err := NewTypeScriptExtractor().Extract("inject.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Method == "run" {
			if edge.Meta[basetypes.MetaReceiverType] != "Service" {
				t.Fatalf("receiver evidence=%v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing service.run call")
}

// TestTSInjectWithoutTokenKeepsReceiverUnknown checks missing Angular type evidence.
func TestTSInjectWithoutTokenKeepsReceiverUnknown(t *testing.T) {
	src := []byte(`import { inject } from '@angular/core';
class Service { run() {} }
class Controller {
  private service = inject();
  execute() { this.service.run(); }
}`)
	result, err := NewTypeScriptExtractor().Extract("inject-no-token.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 5 && basetypes.ToNodeFromID(edge.To).Method == "run" {
			if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceNone {
				t.Fatalf("tokenless inject claimed a receiver: %#v", edge)
			}
			return
		}
	}
	t.Fatal("missing service.run call")
}

// TestTSLocalInjectInitializerDoesNotClaimServiceType checks unrelated helpers.
func TestTSLocalInjectInitializerDoesNotClaimServiceType(t *testing.T) {
	src := []byte(`class Service { run() {} }
class Other { run() {} }
function inject(_token: unknown): Other { return new Other(); }
class Controller {
  private service = inject(Service);
  execute() { this.service.run(); }
}`)
	result, err := NewTypeScriptExtractor().Extract("local-inject.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && basetypes.ToNodeFromID(edge.To).Method == "run" {
			if edge.Meta[basetypes.MetaReceiverType] == "Service" {
				t.Fatalf("local inject claimed Service from its argument: %#v", edge)
			}
			return
		}
	}
	t.Fatal("missing service.run call")
}

// TestTSShadowedAngularInjectDoesNotClaimServiceType checks lexical import visibility.
func TestTSShadowedAngularInjectDoesNotClaimServiceType(t *testing.T) {
	src := []byte(`import { inject } from '@angular/core';
class Service { run() {} }
function build(inject: (token: unknown) => unknown) {
  class Controller {
    private service = inject(Service);
    execute() { this.service.run(); }
  }
  return Controller;
}`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-inject.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && basetypes.ToNodeFromID(edge.To).Method == "run" {
			if edge.Meta[basetypes.MetaReceiverType] == "Service" {
				t.Fatalf("shadowed Angular inject claimed Service: %#v", edge)
			}
			return
		}
	}
	t.Fatal("missing service.run call")
}
