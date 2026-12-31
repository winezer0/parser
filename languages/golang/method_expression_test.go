package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoMethodExpressionKeepsReceiverTarget verifies method expressions retain the declared receiver when names collide.
func TestGoMethodExpressionKeepsReceiverTarget(t *testing.T) {
	const source = `package sample
type Worker struct{}
type Other struct{}
func (*Worker) Run(string) {}
func (*Other) Run(string) {}
func execute(worker *Worker, value string) { (*Worker).Run(worker, value) }`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default"},
		{name: "full_only", options: pipeline.ExtractOptions{EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("method-expression.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				target := result.EdgeTargetIdentity(edge)
				if target.Name == "Run" && edge.Meta[basetypes.MetaReceiverType] == "Worker" {
					return
				}
			}
			t.Fatalf("method expression call is missing Worker receiver evidence; edges=%#v", result.Edges)
		})
	}
}

// TestGoMethodExpressionUsesShadowBinding verifies a local value binding wins over a same-named type.
func TestGoMethodExpressionUsesShadowBinding(t *testing.T) {
	const source = `package sample
type Worker struct{}
type Other struct{}
func (*Worker) Run(string) {}
func (*Other) Run(string) {}
func execute(value string) { Worker := &Other{}; (*Worker).Run(value) }`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default"},
		{name: "full_only", options: pipeline.ExtractOptions{EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("method-expression-shadow.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				target := result.EdgeTargetIdentity(edge)
				if target.Name == "Run" && edge.Meta[basetypes.MetaReceiverType] == "Other" {
					return
				}
			}
			t.Fatalf("shadowed method expression did not retain Other receiver evidence; edges=%#v", result.Edges)
		})
	}
}

// TestGoValueMethodExpressionKeepsReceiverTarget verifies value method expressions retain their declared receiver type.
func TestGoValueMethodExpressionKeepsReceiverTarget(t *testing.T) {
	const source = `package sample
type Worker struct{}
type Other struct{}
func (Worker) Run(string) {}
func (Other) Run(string) {}
func execute(value string) { Worker.Run(value) }`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default"},
		{name: "full_only", options: pipeline.ExtractOptions{EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("value-method-expression.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				target := result.EdgeTargetIdentity(edge)
				if target.Name == "Run" && edge.Meta[basetypes.MetaReceiverType] == "Worker" {
					return
				}
			}
			t.Fatalf("value method expression is missing Worker receiver evidence; edges=%#v", result.Edges)
		})
	}
}
