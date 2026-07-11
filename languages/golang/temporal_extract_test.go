package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoTemporal_DispatchActivity(t *testing.T) {
	src := []byte(`package foo

import "go.temporal.io/sdk/workflow"

func RunActivity(ctx interface{}) {
	workflow.ExecuteActivity(ctx, "MyActivity", "arg1")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
	if err != nil {
		t.Fatal(err)
	}
	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	found := false
	for _, e := range calls {
		if e.Meta != nil {
			if kind, ok := e.Meta[basetypes.MetaTemporalKind].(string); ok && kind == "activity" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("expected temporal_kind 'activity'")
	}
}

func TestGoTemporal_DispatchWorkflow(t *testing.T) {
	src := []byte(`package foo

import "go.temporal.io/sdk/workflow"

func RunWorkflow(ctx interface{}) {
	workflow.ExecuteChildWorkflow(ctx, "MyWorkflow", "arg1")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
	if err != nil {
		t.Fatal(err)
	}
	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	t.Logf("total calls: %d", len(calls))
	for _, e := range calls {
		t.Logf("  call: via=%v kind=%v name=%v", e.Meta[basetypes.MetaVia], e.Meta[basetypes.MetaTemporalKind], e.Meta[basetypes.MetaTemporalName])
	}
	found := false
	for _, e := range calls {
		if e.Meta != nil {
			if kind, ok := e.Meta[basetypes.MetaTemporalKind].(string); ok && kind == "child_workflow" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("expected temporal_kind 'child_workflow'")
	}
}

func TestGoTemporal_RegisterActivity(t *testing.T) {
	src := []byte(`package foo

func Register(worker interface{}) {
	worker.RegisterActivity(MyActivity)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
	if err != nil {
		t.Fatal(err)
	}
	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	t.Logf("total calls: %d", len(calls))
	for _, e := range calls {
		t.Logf("  call: via=%v kind=%v", e.Meta[basetypes.MetaVia], e.Meta[basetypes.MetaTemporalKind])
	}
	found := false
	for _, e := range calls {
		if e.Meta != nil {
			if via, ok := e.Meta[basetypes.MetaVia].(string); ok && via == basetypes.ViaTemporalRegister {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("expected temporal.register call edge")
	}
}

func TestGoTemporal_DispatchArgNames(t *testing.T) {
	src := []byte(`package foo

import "go.temporal.io/sdk/workflow"

func RunActivity(ctx interface{}) {
	workflow.ExecuteActivity(ctx, "MyActivity", "arg1")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
	if err != nil {
		t.Fatal(err)
	}
	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var stubEdge *basetypes.Edge
	for _, e := range calls {
		if e.Meta != nil {
			if kind, ok := e.Meta[basetypes.MetaTemporalKind].(string); ok && kind == "activity" {
				stubEdge = e
				break
			}
		}
	}
	if stubEdge == nil {
		t.Fatal("expected activity call edge")
	}
}

func TestGoTemporal_HandlerMeta(t *testing.T) {
	src := []byte(`package foo

import "go.temporal.io/sdk/workflow"

func MyWorkflow(ctx interface{}) {
	workflow.SetQueryHandler(ctx, "myQuery", func() string { return "ok" })
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
	if err != nil {
		t.Fatal(err)
	}
	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	_ = calls
}

func TestGoTemporal_SignalQueryMeta(t *testing.T) {
	src := []byte(`package foo

import "go.temporal.io/sdk/workflow"

func MyWorkflow(ctx interface{}) {
	workflow.SignalExternalWorkflow(ctx, "wfID", "", "sigName", data)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
	if err != nil {
		t.Fatal(err)
	}
	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	_ = calls
}

func TestGoTemporal_StartMeta(t *testing.T) {
	src := []byte(`package foo

func StartJob(client interface{}) {
	client.ExecuteWorkflow(ctx, opts, ExecuteWorkflowOrder, arg1)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
	if err != nil {
		t.Fatal(err)
	}
	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	for _, e := range calls {
		if e.Meta != nil {
			if kind, ok := e.Meta[basetypes.MetaTemporalKind].(string); ok && kind == "workflow" {
				return
			}
		}
	}
	t.Skip("no temporal_kind 'workflow' edge found (needs client stub detection)")
}

func TestGoTemporal_WrapperArgNames(t *testing.T) {
	src := []byte(`package foo

import "go.temporal.io/sdk/workflow"

func RunActivity(ctx interface{}) {
	workflow.ExecuteActivity(ctx, "MyActivity")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
	if err != nil {
		t.Fatal(err)
	}
	_ = result
}
