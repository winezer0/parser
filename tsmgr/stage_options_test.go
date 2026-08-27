package tsmgr

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/pipeline"
)

func TestRegisterAllWithOptions_DisablesValueFlowForPipelineExtractors(t *testing.T) {
	reg := NewRegistry()
	require.NoError(t, reg.RegisterAllWithOptions(pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{
		pipeline.StageFullValueFlow: true,
	}}))

	cases := []struct {
		language          string
		supportsFramework bool
	}{
		{language: "go", supportsFramework: true},
		{language: "python", supportsFramework: true},
		{language: "java", supportsFramework: true},
		{language: "typescript", supportsFramework: true},
		{language: "javascript", supportsFramework: true},
		{language: "php", supportsFramework: true},
		{language: "rust", supportsFramework: true},
		{language: "kotlin", supportsFramework: true},
		{language: "csharp", supportsFramework: true},
		{language: "cpp", supportsFramework: true},
		{language: "c"},
	}
	for _, tc := range cases {
		t.Run(tc.language, func(t *testing.T) {
			extractor, ok := reg.GetByLanguage(tc.language)
			if !ok {
				t.Fatalf("missing extractor for %s", tc.language)
			}
			configured, ok := extractor.(*pipeline.ExtractPipeline)
			if !ok {
				t.Fatalf("extractor %s is not an ExtractPipeline", tc.language)
			}
			if !configured.SupportsStage(pipeline.StageFullValueFlow) {
				t.Fatalf("value flow is not implemented for %s", tc.language)
			}
			if !configured.SupportsStage(pipeline.StageCalls) {
				t.Fatalf("calls are not implemented for %s", tc.language)
			}
			if configured.SupportsStage(pipeline.StageFramework) != tc.supportsFramework {
				t.Fatalf("unexpected framework support for %s", tc.language)
			}
			if configured.StageEnabled(pipeline.StageFullValueFlow) {
				t.Fatalf("value flow remains enabled for %s", tc.language)
			}
		})
	}
}
