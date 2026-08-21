package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/languages/golang"
)

func TestExtractPipelineCloseIsIdempotent(t *testing.T) {
	pipeline := golang.NewGoExtractor()

	require.NoError(t, pipeline.Close())
	require.NoError(t, pipeline.Close())
}
