package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSNestDynamicModuleProviderVariants checks distinct provider binding facts.
func TestTSNestDynamicModuleProviderVariants(t *testing.T) {
	src := []byte(`class Service {}
class Module {
  static forRoot() {
    return { providers: [
      { provide: 'VALUE', useValue: 42 },
      { provide: 'FACTORY', useFactory: createService },
      { provide: 'EXISTING', useExisting: Service },
    ] };
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("module.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"VALUE": "useValue", "FACTORY": "useFactory", "EXISTING": "useExisting"}
	var owner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Module" {
			owner = node.ID
		}
	}
	if owner == "" {
		t.Fatal("missing module type")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeProvides || edge.From != owner {
			continue
		}
		token, _ := edge.Meta[basetypes.MetaDIToken].(string)
		if binding, ok := want[token]; ok {
			if edge.Meta[basetypes.MetaBinding] != binding {
				t.Fatalf("%s binding=%v, want %s", token, edge.Meta[basetypes.MetaBinding], binding)
			}
			delete(want, token)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing provider variants: %v", want)
	}
}

// TestTSNestDynamicModuleRequiresStaticReturnedConfig checks factory ownership.
func TestTSNestDynamicModuleRequiresStaticReturnedConfig(t *testing.T) {
	src := []byte(`class Service {}
class InstanceModule {
  forRoot() { return {providers: [{provide: 'INSTANCE', useClass: Service}]}; }
}
class NoReturnModule {
  static forRoot() { const config = {providers: [{provide: 'NO_RETURN', useClass: Service}]}; }
}
class ValidModule {
  static forRoot() { return {providers: [{provide: 'VALID', useClass: Service}]}; }
}`)
	result, err := NewTypeScriptExtractor().Extract("module-factories.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType {
			owners[node.ID] = node.Name
		}
	}
	tokens := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeProvides {
			if token, ok := edge.Meta[basetypes.MetaProvidesFor].(string); ok {
				tokens[token] = owners[edge.From]
			}
		}
	}
	if len(tokens) != 1 || tokens["VALID"] != "ValidModule" {
		t.Fatalf("dynamic module providers=%v, want only VALID from ValidModule", tokens)
	}
}

// TestTSNestIdentifierProviderTokenKeepsBinding checks symbol token evidence.
func TestTSNestIdentifierProviderTokenKeepsBinding(t *testing.T) {
	src := []byte(`const TOKEN = Symbol('SERVICE');
class Service {}
class Module {
  static forRoot() { return {providers: [{provide: TOKEN, useClass: Service}]}; }
}`)
	result, err := NewTypeScriptExtractor().Extract("provider-token.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeProvides && edge.Meta[basetypes.MetaProvidesFor] == "TOKEN" && edge.Meta[basetypes.MetaBinding] == "useClass" && basetypes.ToNodeFromID(edge.To).Name == "Service" {
			return
		}
	}
	t.Fatal("missing identifier-token provider binding to Service")
}

// TestTSNestDynamicModuleQuotedProviderKeys checks literal object keys.
func TestTSNestDynamicModuleQuotedProviderKeys(t *testing.T) {
	src := []byte(`class Service {}
class Module {
  static forRoot() {
    return { 'providers': [{ 'provide': 'TOKEN', 'useClass': Service }] };
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("quoted-provider.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeProvides && edge.Meta[basetypes.MetaProvidesFor] == "TOKEN" && edge.Meta[basetypes.MetaBinding] == "useClass" {
			return
		}
	}
	t.Fatal("missing quoted-key provider binding")
}

// TestTSNestDynamicProviderObjectOverrides checks ordered provider evidence.
func TestTSNestDynamicProviderObjectOverrides(t *testing.T) {
	src := []byte(`class Service {}
declare const override: {provide: string};
declare const config: {providers: unknown[]};
class Module {
  static forRoot() {
    return {providers: [
      {provide: 'WRONG', useClass: Service, ...override},
      {...override, provide: 'RIGHT', useClass: Service},
    ]};
  }
  static forOther() {
    return {providers: [{provide: 'WRONG_OUTER', useClass: Service}], ...config};
  }
}`)
	result, err := NewTypeScriptExtractor().Extract("provider-spread.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	tokens := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeProvides {
			if token, ok := edge.Meta[basetypes.MetaProvidesFor].(string); ok {
				tokens[token]++
			}
		}
	}
	if len(tokens) != 1 || tokens["RIGHT"] != 1 {
		t.Fatalf("provider tokens = %v, want only RIGHT", tokens)
	}
}
