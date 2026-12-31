package tsmgr

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgevalidation"
	"github.com/winezer0/parser/pipeline"
)

type languageCapabilityCase struct {
	name   string
	src    string
	stages []pipeline.StageID
}

func TestBuiltInLanguageCapabilityMatrix(t *testing.T) {
	reg := NewRegistry()
	require.NoError(t, reg.RegisterAll())
	defer func() { require.NoError(t, reg.Close()) }()

	common := []pipeline.StageID{
		pipeline.StageStructuralFacts,
		pipeline.StageBaseValueFlow,
		pipeline.StageFullValueFlow,
		pipeline.StageCalls,
	}
	with := func(extra ...pipeline.StageID) []pipeline.StageID {
		stages := append([]pipeline.StageID(nil), common...)
		return append(stages, extra...)
	}
	cases := []languageCapabilityCase{
		{name: "c", src: "int main() { return 0; }", stages: with()},
		{name: "cpp", src: "int main() { return 0; }", stages: with(pipeline.StageClosures, pipeline.StageFramework)},
		{name: "csharp", src: "class A { int M() { return 1; } }", stages: with(pipeline.StageClosures, pipeline.StageSQL, pipeline.StagePubSub, pipeline.StageConfig, pipeline.StageFramework)},
		{name: "go", src: "package main\nfunc main() {}", stages: with(pipeline.StageClosures, pipeline.StageSQL, pipeline.StagePubSub, pipeline.StageRoutes, pipeline.StageWebSocket, pipeline.StageConfig, pipeline.StageObservability, pipeline.StageFlags, pipeline.StageFramework)},
		{name: "java", src: "class A { void m() {} }", stages: with(pipeline.StageClosures, pipeline.StageSQL, pipeline.StagePubSub, pipeline.StageRoutes, pipeline.StageConfig, pipeline.StageFramework)},
		{name: "javascript", src: "function f() { return 1; }", stages: with(pipeline.StageClosures, pipeline.StageSQL, pipeline.StageRoutes, pipeline.StageFramework)},
		{name: "kotlin", src: "fun main() {}", stages: with(pipeline.StageClosures, pipeline.StageFramework)},
		{name: "php", src: "<?php function f() {}", stages: with(pipeline.StageClosures, pipeline.StageSQL, pipeline.StageRoutes, pipeline.StageFramework)},
		{name: "python", src: "def f():\n    return 1\n", stages: with(pipeline.StageClosures, pipeline.StageSQL, pipeline.StagePubSub, pipeline.StageRoutes, pipeline.StageWebSocket, pipeline.StageConfig, pipeline.StageFramework)},
		{name: "rust", src: "fn main() {}", stages: with(pipeline.StageClosures, pipeline.StageSQL, pipeline.StagePubSub, pipeline.StageRoutes, pipeline.StageConfig, pipeline.StageFramework)},
		{name: "typescript", src: "function f(): number { return 1; }", stages: with(pipeline.StageClosures, pipeline.StageSQL, pipeline.StagePubSub, pipeline.StageRoutes, pipeline.StageWebSocket, pipeline.StageConfig, pipeline.StageFramework)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			extractor, ok := reg.GetByLanguage(tc.name)
			require.True(t, ok)
			p, ok := extractor.(*pipeline.ExtractPipeline)
			require.True(t, ok)

			want := make(map[pipeline.StageID]bool, len(tc.stages))
			for _, stage := range tc.stages {
				want[stage] = true
			}
			allStages := []pipeline.StageID{
				pipeline.StageContracts, pipeline.StageStructuralFacts,
				pipeline.StageCalls, pipeline.StageClosures, pipeline.StageBaseValueFlow,
				pipeline.StageFullValueFlow, pipeline.StageSQL, pipeline.StagePubSub,
				pipeline.StageObservability, pipeline.StageRoutes, pipeline.StageWebSocket,
				pipeline.StageConfig, pipeline.StageFlags, pipeline.StageFramework,
			}
			for _, stage := range allStages {
				require.Equal(t, want[stage], p.SupportsStage(stage), "stage %s", stage)
			}

			result, err := p.Extract(tc.name+".src", []byte(tc.src), nil)
			require.NoError(t, err)
			require.NotEmpty(t, result.Nodes)
			for index, edge := range result.Edges {
				require.NotNil(t, edge, "edge[%d]", index)
				require.NotEmpty(t, edge.From, "edge[%d] from", index)
				require.NotEmpty(t, edge.To, "edge[%d] to", index)
				require.NoError(t, edgevalidation.Validate(result, edge), "edge[%d]", index)
			}
			result.Tree.Release()
		})
	}
}

func TestBuiltInMyBatisCapability(t *testing.T) {
	reg := NewRegistry()
	require.NoError(t, reg.RegisterAll())
	defer func() { require.NoError(t, reg.Close()) }()

	extractor, ok := reg.GetByLanguage("mybatis")
	require.True(t, ok)
	src := []byte(`<!DOCTYPE mapper PUBLIC "-//mybatis.org//DTD Mapper 3.0//EN" "http://mybatis.org/dtd/mybatis-3-mapper.dtd">
<mapper namespace="com.acme.UserMapper">
  <select id="findUser">SELECT * FROM users WHERE id = #{id}</select>
</mapper>`)
	result, err := extractor.Extract("UserMapper.xml", src, nil)
	require.NoError(t, err)
	require.NotEmpty(t, result.Nodes)
	require.Equal(t, basetypes.KindFile, result.Nodes[0].Kind)
	require.NotEmpty(t, result.Edges)
	for index, edge := range result.Edges {
		require.NotNil(t, edge, "edge[%d]", index)
		require.NoError(t, edgevalidation.Validate(result, edge), "edge[%d]", index)
		require.NotEmpty(t, edge.To, "edge[%d] target", index)
	}
}
