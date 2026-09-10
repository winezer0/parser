package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTypeScriptDataflow_ConstructorTypeFeedsCallableResolution(t *testing.T) {
	src := []byte(`class ServiceConfig {
  getHost(): string {
    return "localhost";
  }
}
function useConfig() {
  const cfg = new ServiceConfig();
  const h = cfg.getHost();
  return h;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg := tsFindNode(result, basetypes.KindLocal, "cfg")
	hostMethod := tsFindNode(result, basetypes.KindMethod, "getHost")
	serviceType := tsFindNode(result, basetypes.KindType, "ServiceConfig")
	if cfg == nil || hostMethod == nil || serviceType == nil {
		t.Fatal("expected cfg local, getHost method and ServiceConfig type")
	}
	var hasCandidate, hasResolvedReturn bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeTypeCandidate && edge.From == cfg.ID && edge.To == serviceType.ID {
			hasCandidate = true
		}
		if edge.Kind == basetypes.EdgeReturnsTo && edge.From == hostMethod.ID {
			hasResolvedReturn = true
		}
	}
	if !hasCandidate {
		t.Fatal("expected cfg inferred type candidate ServiceConfig")
	}
	if !hasResolvedReturn {
		t.Fatal("expected cfg.getHost returns_to from resolved method")
	}
}

func TestTypeScriptCalls_MemberCallCarriesReceiverMeta(t *testing.T) {
	src := []byte(`class Service {
  run(cmd: string): void {}
}
function main(cmd: string): void {
  const svc = new Service();
  svc.run(cmd);
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 6 {
			continue
		}
		if edge.Meta[basetypes.MetaReceiver] == "svc" {
			return
		}
	}
	t.Fatal("expected member call receiver meta")
}

func TestTypeScriptMethods_PreserveSameNameAcrossClasses(t *testing.T) {
	src := []byte(`class ConsoleService {
  run(value: string): void {}
}
class AuditService {
  run(value: string): void {}
}
`)
	result, err := NewTypeScriptExtractor().Extract("same-name.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			types = append(types, node.TypeName)
		}
	}
	if len(types) != 2 {
		t.Fatalf("same-name methods = %#v, want two methods", types)
	}
	if !containsString(types, "ConsoleService") || !containsString(types, "AuditService") {
		t.Fatalf("same-name method owners = %#v", types)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func tsFindNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range result.Nodes {
		if node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}
