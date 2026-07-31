package pipeline

import "github.com/winezer0/parser/basetypes"

// ExtractOptions 控制可选解析阶段；零值保持全部阶段开启。
type ExtractOptions struct {
	DisabledStages map[StageID]bool
}

// StageEnabled 返回阶段是否启用。
func (o ExtractOptions) StageEnabled(stage StageID) bool {
	return !o.DisabledStages[stage]
}

func cloneExtractOptions(options ExtractOptions) ExtractOptions {
	if len(options.DisabledStages) == 0 {
		return ExtractOptions{}
	}
	cloned := make(map[StageID]bool, len(options.DisabledStages))
	for stage, disabled := range options.DisabledStages {
		cloned[stage] = disabled
	}
	return ExtractOptions{DisabledStages: cloned}
}

// ApplyExtractOptions 为支持统一管道的提取器创建带阶段配置的副本。
// extractor 为待注册提取器，options 为阶段开关；不支持的提取器原样返回。
func ApplyExtractOptions(extractor basetypes.Extractor, options ExtractOptions) basetypes.Extractor {
	pipeline, ok := extractor.(*ExtractPipeline)
	if !ok {
		return extractor
	}
	return NewExtractPipelineWithOptions(pipeline.handler, options)
}
