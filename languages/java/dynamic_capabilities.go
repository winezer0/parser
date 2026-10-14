package java

import (
	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the Java handler can emit.
func (h *JavaHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch, basetypes.CapabilityReceiverEvidence, basetypes.CapabilityTypeRelations, basetypes.CapabilityStdlibResolution, basetypes.CapabilityBaseValueFlow, basetypes.CapabilityCallSiteIdentity, basetypes.CapabilityFullValueFlow}
}

// NewJavaExtractor creates a new Java extractor.
func NewJavaExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewJavaHandler())
}

// NewJavaExtractorWithOptions creates a Java extractor with stage options.
func NewJavaExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewJavaHandler(), options)
}

// ProcessSQL emits local JDBC/JPA SQL call-site edges.
func (h *JavaHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx == nil || em == nil {
		return
	}
	functionBodies := h.javaFunctionBodies(em, ctx)
	langframeworks.EmitSQLCallsiteEdgesAt(src, func(offset int) string {
		ownerID := ""
		ownerWidth := int(^uint(0) >> 1)
		for candidateID, entry := range functionBodies {
			declaration := entry.declaration
			if declaration == nil || uint32(offset) < declaration.StartByte() || uint32(offset) >= declaration.EndByte() {
				continue
			}
			width := int(declaration.EndByte() - declaration.StartByte())
			if width < ownerWidth {
				ownerID, ownerWidth = candidateID, width
			}
		}
		return ownerID
	}, em)
}
