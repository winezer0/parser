package pipeline

import "github.com/winezer0/parser/basetypes"

// Language implements the basetypes.Extractor interface.
func (p *ExtractPipeline) Language() string { return p.handler.Language() }

// Extensions implements the basetypes.Extractor interface.
func (p *ExtractPipeline) Extensions() []string { return p.handler.Extensions() }

// Extract implements the basetypes.Extractor interface, forwarding to Run.
//
// Parameters:
//   - filePath is the current file path.
//   - src is the current file source code.
//   - pc is the read-only parser context; may be nil.
//
// Returns: the single-file extraction result, or a parse error.
func (p *ExtractPipeline) Extract(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	return p.Run(filePath, src, pc)
}

// Compile-time check: ensures ExtractPipeline fully implements the basetypes.Extractor interface.
var _ basetypes.Extractor = (*ExtractPipeline)(nil)
