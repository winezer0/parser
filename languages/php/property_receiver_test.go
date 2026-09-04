package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractPropertyReceiverType verifies supported PHP property type evidence.
func TestExtractPropertyReceiverType(t *testing.T) {
	tests := []struct {
		name              string
		propertySource    string
		constructorSource string
		wantReceiver      string
		wantFieldType     string
		wantTypedAs       string
		wantPromoted      bool
	}{
		{
			name:           "native typed property",
			propertySource: "private Service $service;",
			wantReceiver:   "Service",
			wantFieldType:  "Service",
			wantTypedAs:    "Service",
		},
		{
			name:           "nullable native property",
			propertySource: "private ?Service $service;",
			wantReceiver:   "Service",
			wantFieldType:  "Service",
			wantTypedAs:    "Service",
		},
		{
			name:              "constructor promoted property",
			constructorSource: "public function __construct(private Service $service) {}",
			wantReceiver:      "Service",
			wantFieldType:     "Service",
			wantTypedAs:       "Service",
			wantPromoted:      true,
		},
		{
			name:              "typed constructor assignment",
			propertySource:    "private $service;",
			constructorSource: "public function __construct(Service $service) { $this->service = $service; }",
			wantReceiver:      "Service",
			wantFieldType:     "Service",
			wantTypedAs:       "Service",
		},
		{
			name: "phpdoc property",
			propertySource: `/** @var Service */
    private $service;`,
			wantReceiver:  "Service",
			wantFieldType: "Service",
			wantTypedAs:   "Service",
		},
		{
			name:           "ambiguous union remains untyped",
			propertySource: "private Service|OtherService $service;",
		},
		{
			name:           "same method name does not imply current class",
			propertySource: "private $service;",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<?php
class Service {
    public function execute(): void {}
}
class Subject {
    ` + tt.propertySource + `
    ` + tt.constructorSource + `
    public function execute(): void {}
    public function run(): void {
        $this->service->execute();
    }
}
`)
			result, err := NewPHPExtractor().Extract("test.php", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			assertPHPPropertyCallReceiver(t, result, tt.wantReceiver)
			assertPHPPropertyField(t, result, tt.wantFieldType, tt.wantPromoted)
			assertPHPPropertyTypedAs(t, result, tt.wantTypedAs)
		})
	}
}

// TestExtractUnknownPropertyReceiverPreservesBoundary verifies unknown members remain unresolved.
func TestExtractUnknownPropertyReceiverPreservesBoundary(t *testing.T) {
	src := []byte(`<?php
class Subject {
    private $service;
    public function upload(): void {
        $this->service->upload();
    }
}
`)
	result, err := NewPHPExtractor().Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Method != "upload" && target.Name != "upload" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiver] != "$this->service" {
			t.Fatalf("receiver hint = %#v, want $this->service", edge.Meta[basetypes.MetaReceiver])
		}
		if edge.Meta[basetypes.MetaReceiverType] != nil {
			t.Fatalf("unknown property receiver type = %#v, want nil", edge.Meta[basetypes.MetaReceiverType])
		}
		if target.TypeName == "Subject" {
			t.Fatal("unknown property call must not resolve to the current class method")
		}
		return
	}
	t.Fatal("unknown property upload call edge not found")
}

// TestExtractPropertyReceiverTypeIsClassScoped verifies same-name properties stay isolated.
func TestExtractPropertyReceiverTypeIsClassScoped(t *testing.T) {
	src := []byte(`<?php
class First {
    private AlphaService $service;
    public function run(): void { $this->service->execute(); }
}
class Second {
    private BetaService $service;
    public function run(): void { $this->service->execute(); }
}
`)
	result, err := NewPHPExtractor().Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{4: "AlphaService", 8: "BetaService"}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		wantType, ok := want[edge.Line]
		if !ok {
			continue
		}
		if got := edge.Meta[basetypes.MetaReceiverType]; got != wantType {
			t.Fatalf("line %d receiver type = %#v, want %s", edge.Line, got, wantType)
		}
		delete(want, edge.Line)
	}
	if len(want) != 0 {
		t.Fatalf("missing class-scoped receiver assertions: %#v", want)
	}
}

// assertPHPPropertyCallReceiver checks the execute call's receiver evidence.
func assertPHPPropertyCallReceiver(t *testing.T, result *basetypes.ExtractionResult, want string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Method != "execute" && target.Name != "execute" {
			continue
		}
		got, _ := edge.Meta[basetypes.MetaReceiverType].(string)
		if got != want {
			t.Fatalf("receiver type = %q, want %q", got, want)
		}
		if want == "" && target.TypeName != "*" {
			t.Fatalf("untyped property target type = %q, want wildcard", target.TypeName)
		}
		if want != "" && target.TypeName != want {
			t.Fatalf("property target type = %q, want %q", target.TypeName, want)
		}
		return
	}
	t.Fatal("property execute call edge not found")
}

// assertPHPPropertyField checks the extracted Subject.service field facts.
func assertPHPPropertyField(t *testing.T, result *basetypes.ExtractionResult, wantType string, wantPromoted bool) {
	t.Helper()
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindField || node.TypeName != "Subject" || node.Name != "service" {
			continue
		}
		gotType, _ := node.Meta[basetypes.MetaFieldType].(string)
		if gotType != wantType {
			t.Fatalf("field type = %q, want %q", gotType, wantType)
		}
		gotPromoted, _ := node.Meta[basetypes.MetaIsConstructorParam].(bool)
		if gotPromoted != wantPromoted {
			t.Fatalf("promoted field = %t, want %t", gotPromoted, wantPromoted)
		}
		return
	}
	t.Fatal("Subject.service field not found")
}

// assertPHPPropertyTypedAs checks the property type relation or its absence.
func assertPHPPropertyTypedAs(t *testing.T, result *basetypes.ExtractionResult, want string) {
	t.Helper()
	fieldID := ""
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindField && node.TypeName == "Subject" && node.Name == "service" {
			fieldID = node.ID
			break
		}
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeTypedAs || edge.From != fieldID {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != want {
			t.Fatalf("typed_as target = %q, want %q", target.Name, want)
		}
		return
	}
	if want != "" {
		t.Fatalf("field typed_as edge to %q not found", want)
	}
}
