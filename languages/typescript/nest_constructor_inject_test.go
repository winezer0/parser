package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSNestConstructorInjectKeepsTokenAndReceiver checks parameter property DI facts.
func TestTSNestConstructorInjectKeepsTokenAndReceiver(t *testing.T) {
	src := []byte(`import { Inject } from '@nestjs/common';
class Service { run(): void {} }
class Controller {
  constructor(@Inject('SERVICE') private readonly service: Service) {}
  handle() { this.service.run(); }
}`)
	result, err := NewTypeScriptExtractor().Extract("nest-constructor.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var owner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Controller" {
			owner = node.ID
		}
	}
	if owner == "" {
		t.Fatal("missing Controller node")
	}
	var consumed, called bool
	for _, edge := range result.Edges {
		if edge.From == owner && edge.Kind == basetypes.EdgeConsumes && edge.Meta[basetypes.MetaDIToken] == "SERVICE" {
			consumed = true
		}
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 5 && basetypes.ToNodeFromID(edge.To).Method == "run" {
			if edge.Meta[basetypes.MetaReceiverType] == "Service" {
				called = true
			}
		}
	}
	if !consumed || !called {
		t.Fatalf("constructor DI token or typed call missing: consumes=%v calls=%v", consumed, called)
	}
}

// TestTSNestEmptyInjectDecoratorDoesNotInventToken checks absent DI evidence.
func TestTSNestEmptyInjectDecoratorDoesNotInventToken(t *testing.T) {
	src := []byte(`import { Inject } from '@nestjs/common';
class Service { run(): void {} }
class Controller {
  constructor(@Inject() private service: Service) {}
  handle() { this.service.run(); }
}`)
	result, err := NewTypeScriptExtractor().Extract("nest-empty-inject.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	typedCall := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeConsumes {
			t.Fatalf("empty Inject produced a consumer: %#v", edge)
		}
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 5 && basetypes.ToNodeFromID(edge.To).Method == "run" && edge.Meta[basetypes.MetaReceiverType] == "Service" {
			typedCall = true
		}
	}
	if !typedCall {
		t.Fatal("declared parameter property lost Service receiver type")
	}
}

// TestTSNestUnionParameterPropertyKeepsCallUnresolved checks non-unique DI types.
func TestTSNestUnionParameterPropertyKeepsCallUnresolved(t *testing.T) {
	src := []byte(`import { Inject } from '@nestjs/common';
class Alpha { run(): void {} }
class Beta { run(): void {} }
class Controller {
  constructor(@Inject('SERVICE') private readonly service: Alpha | Beta) {}
  handle() { this.service.run(); }
}`)
	result, err := NewTypeScriptExtractor().Extract("nest-union.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 6 || basetypes.ToNodeFromID(edge.To).Method != "run" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceNone {
			t.Fatalf("union parameter property claimed one receiver: %#v", edge)
		}
		seen = true
	}
	if !seen {
		t.Fatal("missing union parameter property call")
	}
}

// TestTSNestConstructorInjectIdentifierAndOptionalProperty checks DI token forms.
func TestTSNestConstructorInjectIdentifierAndOptionalProperty(t *testing.T) {
	src := []byte(`import { Inject } from '@nestjs/common';
class Service { run(): void {} }
class Controller {
  constructor(@Inject(Service) public service: Service, @Inject('TOKEN') readonly token?: string) {}
  handle() { this.service.run(); }
}`)
	result, err := NewTypeScriptExtractor().Extract("nest-options.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantTokens := map[string]bool{"Service": false, "TOKEN": false}
	wantFields := map[string]string{"service": "Service", "token": "string"}
	fieldCounts := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeConsumes {
			if token, ok := edge.Meta[basetypes.MetaDIToken].(string); ok {
				if _, exists := wantTokens[token]; exists {
					wantTokens[token] = true
				}
			}
		}
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField || node.Meta[basetypes.MetaReceiver] != "Controller" {
			continue
		}
		fieldCounts[node.Name]++
		if want, ok := wantFields[node.Name]; ok {
			if node.Meta[basetypes.MetaFieldType] != want {
				t.Fatalf("%s field type=%v, want %s", node.Name, node.Meta[basetypes.MetaFieldType], want)
			}
			delete(wantFields, node.Name)
		}
	}
	for token, found := range wantTokens {
		if !found {
			t.Errorf("missing DI token %s", token)
		}
	}
	if len(wantFields) != 0 {
		t.Fatalf("missing constructor fields: %v", wantFields)
	}
	if fieldCounts["service"] != 1 || fieldCounts["token"] != 1 {
		t.Fatalf("parameter property counts=%v, want one of each", fieldCounts)
	}
}

// TestTSNestInjectImportAlias keeps DI facts for a named import alias.
func TestTSNestInjectImportAlias(t *testing.T) {
	src := []byte(`import { Inject as NestInject } from '@nestjs/common';
class Controller {
  constructor(@NestInject('SERVICE') private service: object) {}
}`)
	for _, mode := range []string{"default", "full"} {
		t.Run(mode, func(t *testing.T) {
			var extractor = NewTypeScriptExtractor()
			if mode == "full" {
				extractor = NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
			}
			result, err := extractor.Extract("nest-alias.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeConsumes && edge.Meta[basetypes.MetaDIToken] == "SERVICE" {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("consumes SERVICE = %d, want 1", count)
			}
		})
	}
}

// TestTSNestInjectImportAliasRequiresNestSource rejects an unrelated decorator.
func TestTSNestInjectImportAliasRequiresNestSource(t *testing.T) {
	src := []byte(`import { Inject as NestInject } from './other';
class Controller {
  constructor(@NestInject('SERVICE') private service: object) {}
}`)
	result, err := NewTypeScriptExtractor().Extract("nest-other.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeConsumes && edge.Meta[basetypes.MetaDIToken] == "SERVICE" {
			t.Fatal("unrelated decorator produced NestJS DI consumer")
		}
	}
}

// TestTSNestDirectInjectRequiresNestSource rejects an unrelated same-name decorator.
func TestTSNestDirectInjectRequiresNestSource(t *testing.T) {
	src := []byte(`function Inject(_token: string) { return (_target: unknown) => {}; }
class Controller {
  constructor(@Inject('LOCAL') private service: object) {}
}`)
	result, err := NewTypeScriptExtractor().Extract("local-inject-decorator.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeConsumes && edge.Meta[basetypes.MetaDIToken] == "LOCAL" {
			t.Fatalf("local decorator produced NestJS DI consumer: %#v", edge)
		}
	}
}

// TestTSNestInjectShadowedByParameterDoesNotConsume checks visible binding.
func TestTSNestInjectShadowedByParameterDoesNotConsume(t *testing.T) {
	src := []byte(`import { Inject } from '@nestjs/common';
function build(Inject: (token: string) => unknown) {
  class Controller {
    constructor(@Inject('LOCAL') private service: object) {}
  }
  return Controller;
}`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-inject-decorator.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeConsumes && edge.Meta[basetypes.MetaDIToken] == "LOCAL" {
			t.Fatalf("shadowed Inject produced NestJS DI consumer: %#v", edge)
		}
	}
}
