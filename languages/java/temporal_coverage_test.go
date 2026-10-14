package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaTemporalStubCallFacts checks start, signal, and query edges.
func TestJavaTemporalStubCallFacts(t *testing.T) {
	const source = `class Use {
 WorkflowStub stub;
 void run(Object client) {
  client.newWorkflowStub(OrderWorkflow.class);
  stub.signal("ready", 1);
  stub.query("status", String.class);
 }
}`
	result, err := NewJavaExtractor().Extract("temporal-stub.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{basetypes.ViaTemporalStart: "OrderWorkflow", basetypes.ViaTemporalSignalSend: "ready", basetypes.ViaTemporalQueryCall: "status"}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		for via, name := range want {
			if !containsJavaVia(edge.Vias, via) {
				continue
			}
			if edge.Meta[basetypes.MetaTemporalName] != name {
				t.Errorf("%s name=%v, want %q", via, edge.Meta[basetypes.MetaTemporalName], name)
			}
			seen[via] = true
		}
	}
	for via := range want {
		if !seen[via] {
			t.Errorf("missing %s edge", via)
		}
	}
}

// TestJavaTemporalUnqualifiedClassAndUnknownNames checks direct class evidence and rejection.
func TestJavaTemporalUnqualifiedClassAndUnknownNames(t *testing.T) {
	const source = `class LocalWorkflow {}
class Use {
 void run(Object client, WorkflowStub stub) {
  client.newWorkflowStub(LocalWorkflow.class);
  client.newUntypedWorkflowStub(123);
  stub.cancel("ready");
  stub.signal(topic);
 }
}`
	result, err := NewJavaExtractor().Extract("temporal-names.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	starts := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		if containsJavaVia(edge.Vias, basetypes.ViaTemporalStart) {
			starts++
			if edge.Line != 4 || edge.Meta[basetypes.MetaTemporalName] != "LocalWorkflow" {
				t.Errorf("unexpected Temporal start: %#v", edge)
			}
		}
		if edge.Line > 4 && (containsJavaVia(edge.Vias, basetypes.ViaTemporalSignalSend) || containsJavaVia(edge.Vias, basetypes.ViaTemporalQueryCall)) {
			t.Errorf("dynamic or unrelated method confirmed Temporal name: %#v", edge)
		}
	}
	if starts != 1 {
		t.Errorf("Temporal starts=%d, want one", starts)
	}
}

// TestJavaTemporalFieldAndEnvironmentNames preserves nonliteral dispatch evidence.
func TestJavaTemporalFieldAndEnvironmentNames(t *testing.T) {
	const source = `class Names { static final String WORKFLOW = "Checkout"; }
class Use {
 Invoker invoker;
 void run() {
  invoker.invokeAsync(Names.WORKFLOW);
  invoker.invokeAsync(env.getRequiredProperty("wf.name"));
 }
}`
	handler := NewJavaHandler()
	defer handler.Close()
	handler.SetTemporalInvokers([]string{"Invoker"}, nil)
	result, err := pipeline.NewExtractPipeline(handler).Extract("temporal-names.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]struct{ name, source string }{5: {"WORKFLOW", "const_ref"}, 6: {"wf.name", "heuristic"}}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || !containsJavaVia(edge.Vias, basetypes.ViaTemporalStub) {
			continue
		}
		if expected, ok := want[edge.Line]; ok {
			if edge.Meta[basetypes.MetaTemporalName] != expected.name || edge.Meta[basetypes.MetaTemporalEnvSource] != expected.source {
				t.Errorf("line %d Temporal evidence=%#v", edge.Line, edge.Meta)
			}
			seen[edge.Line] = true
		}
	}
	for line := range want {
		if !seen[line] {
			t.Errorf("missing dispatch at line %d", line)
		}
	}
}

// TestJavaTemporalInvokerDispatch verifies configured workflow dispatch evidence.
func TestJavaTemporalInvokerDispatch(t *testing.T) {
	const source = `class Use {
 Invoker invoker;
 @Value("${wf.name:Configured}") String configured;
 void run() {
  invoker.invokeAsync("Checkout");
  invoker.invokeSync(WORKFLOW);
  invoker.signalWithStart("ready", 1, "Submit");
  invoker.invokeAsync(configured);
  invoker.invokeAsync(env.getProperty("wf.name", "EnvFlow"));
 }
}`
	handler := NewJavaHandler()
	defer handler.Close()
	handler.SetTemporalInvokers([]string{"Invoker"}, nil)
	result, err := pipeline.NewExtractPipeline(handler).Extract("temporal-dispatch.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	run := javaCallableTestID(t, result, basetypes.KindMethod, "run")
	want := map[string]string{"Checkout": "", "WORKFLOW": "const_ref", "Submit": "", "Configured": "heuristic", "EnvFlow": "heuristic"}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.From != run || !containsJavaVia(edge.Vias, basetypes.ViaTemporalStub) {
			continue
		}
		name, _ := edge.Meta[basetypes.MetaTemporalName].(string)
		origin, _ := edge.Meta[basetypes.MetaTemporalEnvSource].(string)
		if expectedOrigin, ok := want[name]; !ok || origin != expectedOrigin {
			t.Errorf("unexpected Temporal dispatch: name=%q origin=%q edge=%#v", name, origin, edge)
		}
		if name == "EnvFlow" && edge.Meta[basetypes.MetaTemporalEnvKey] != "wf.name" {
			t.Errorf("environment key = %#v, want wf.name", edge.Meta[basetypes.MetaTemporalEnvKey])
		}
		if name == "Submit" && edge.Meta[basetypes.MetaTemporalSignalName] != "ready" {
			t.Errorf("signal name = %#v, want ready", edge.Meta[basetypes.MetaTemporalSignalName])
		}
		seen[name] = true
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("missing Temporal dispatch %q", name)
		}
	}
}

// TestJavaTemporalCustomInvokerPreservesVariableEvidence checks configured dispatch names.
func TestJavaTemporalCustomInvokerPreservesVariableEvidence(t *testing.T) {
	const source = `class Use {
 Invoker invoker;
 void run(String workflowName) { invoker.dispatch(workflowName); }
}`
	handler := NewJavaHandler()
	defer handler.Close()
	handler.SetTemporalInvokers([]string{"Invoker"}, []string{"dispatch"})
	result, err := pipeline.NewExtractPipeline(handler).Extract("custom-temporal.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || !containsJavaVia(edge.Vias, basetypes.ViaTemporalStub) {
			continue
		}
		if edge.Meta[basetypes.MetaTemporalName] != "workflowName" || edge.Meta[basetypes.MetaTemporalKind] != "workflow" {
			t.Fatalf("custom invoker fact=%v", edge.Meta)
		}
		return
	}
	t.Fatal("missing configured Temporal dispatch")
}

// TestJavaTemporalNameSyntax verifies class, literal, and signal/query dispatch names.
func TestJavaTemporalNameSyntax(t *testing.T) {
	const source = `class Use {
 void run() {
  client.newWorkflowStub(com.example.OrderWorkflow.class);
  client.newUntypedWorkflowStub("NamedWorkflow");
  stub.signal("ready", 1);
  stub.query("status", String.class);
 }
}`
	result, err := NewJavaExtractor().Extract("temporal-syntax.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"OrderWorkflow": false, "NamedWorkflow": false}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		if name, ok := edge.Meta[basetypes.MetaTemporalName].(string); ok {
			if _, expected := want[name]; expected {
				want[name] = true
			}
		}
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("missing Temporal stub name %q", name)
		}
	}
}

// TestJavaTemporalConfigurationHelpers checks dispatch defaults and bounded syntax.
func TestJavaTemporalConfigurationHelpers(t *testing.T) {
	for _, tc := range []struct {
		method, kind       string
		namePos, signalPos int
		valid              bool
	}{
		{"invokeAsync", "workflow", 0, -1, true},
		{"invokeSync", "workflow", 0, -1, true},
		{"signalWithStart", "workflow", 2, 0, true},
		{"unknown", "", 0, -1, false},
	} {
		t.Run(tc.method, func(t *testing.T) {
			kind, namePos, signalPos, valid := javaInvokerKind(tc.method)
			if kind != tc.kind || namePos != tc.namePos || signalPos != tc.signalPos || valid != tc.valid {
				t.Errorf("kind=%q namePos=%d signalPos=%d valid=%v", kind, namePos, signalPos, valid)
			}
		})
	}
	for _, tc := range []struct {
		spel, want string
		ok         bool
	}{
		{"${wf.name:DefaultFlow}", "DefaultFlow", true},
		{"${wf.name:}", "", false},
		{"${wf.name}", "", false},
		{"plain", "", false},
	} {
		t.Run(tc.spel, func(t *testing.T) {
			got, ok := javaSpelDefault(tc.spel)
			if got != tc.want || ok != tc.ok {
				t.Errorf("SpEL default = %q, %v; want %q, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
	if simpleJavaTypeName("com.example.Invoker<String>") != "Invoker" || !isJavaConstName("WORKFLOW_2") || isJavaConstName("workflow") {
		t.Fatal("Temporal type or constant-name normalization failed")
	}
}

// containsJavaVia checks an exact provenance marker.
func containsJavaVia(vias []string, want string) bool {
	for _, via := range vias {
		if via == want {
			return true
		}
	}
	return false
}
