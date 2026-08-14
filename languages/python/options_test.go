package python

import (
	"testing"

	"github.com/winezer0/parser/pipeline"
)

// TestPythonExtractorOptions verifies default and explicit FullValueFlow configuration.
func TestPythonExtractorOptions(t *testing.T) {
	tests := []struct {
		name string
		make func() *pipeline.ExtractPipeline
		full bool
	}{
		{name: "default extractor", make: NewPythonExtractor, full: false},
		{name: "explicit full flow", make: func() *pipeline.ExtractPipeline {
			return NewPythonExtractorWithOptions(pipeline.FullValueFlowOptions())
		}, full: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := tt.make()
			if got := extractor.StageEnabled(pipeline.StageFullValueFlow); got != tt.full {
				t.Fatalf("full value flow enabled = %t, want %t", got, tt.full)
			}
			if !extractor.StageEnabled(pipeline.StageBaseValueFlow) {
				t.Fatal("base value flow must remain enabled")
			}
		})
	}
}
