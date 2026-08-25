package basetypes_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

const largeFileFunctionCount = 5000

func largeFileFactInputs() ([]byte, *basetypes.ExtractionResult, *basetypes.ExtractionResult) {
	var sourceBuilder strings.Builder
	sourceBuilder.WriteString("package sample\n")
	for index := 0; index < largeFileFunctionCount+1; index++ {
		fmt.Fprintf(&sourceBuilder, "func function%d() { value := %d; _ = value }\n", index, index)
	}

	baseNodes := make([]*basetypes.Node, largeFileFunctionCount)
	baseEdges := make([]*basetypes.Edge, largeFileFunctionCount)
	for index := 0; index < largeFileFunctionCount; index++ {
		id := fmt.Sprintf("function%d", index)
		baseNodes[index] = &basetypes.Node{ID: id, Kind: basetypes.KindFunction, Name: id, StartLine: index + 2}
		baseEdges[index] = &basetypes.Edge{From: id, To: "target", Kind: basetypes.EdgeCalls, Line: index + 2}
	}
	base := &basetypes.ExtractionResult{Nodes: baseNodes, Edges: baseEdges}
	completeNodes := append(append([]*basetypes.Node(nil), baseNodes...), &basetypes.Node{ID: "late", Kind: basetypes.KindFunction, Name: "late", StartLine: largeFileFunctionCount + 2})
	completeEdges := append(append([]*basetypes.Edge(nil), baseEdges...), &basetypes.Edge{From: "late", To: "target", Kind: basetypes.EdgeCalls, Line: largeFileFunctionCount + 2})
	complete := &basetypes.ExtractionResult{Nodes: completeNodes, Edges: completeEdges}
	return []byte(sourceBuilder.String()), base, complete
}

func TestFileFactIndexLargeFileRebuildIsFileComplete(t *testing.T) {
	source, base, complete := largeFileFactInputs()
	tree, err := prequery.ParseFile(source, golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	builder := basetypes.NewFileFactIndexBuilder(base, source, tree.RootNode())
	syntax := builder.View().SyntaxFacts()
	builder.Rebuild(complete, source)
	final := builder.Freeze(&basetypes.FlowFactBuilder{}, nil)
	if final.SyntaxFacts() != syntax {
		t.Fatal("large-file rebuild replaced reusable SyntaxFacts")
	}
	if final.Node("late") == nil || len(final.Functions()) != largeFileFunctionCount+1 {
		t.Fatal("large-file rebuild omitted final file facts")
	}
}

func BenchmarkFileFactIndexLargeFileStagingAndFinal(b *testing.B) {
	source, base, complete := largeFileFactInputs()
	tree, err := prequery.ParseFile(source, golang.GetLanguage())
	if err != nil {
		b.Fatal(err)
	}
	defer tree.Close()

	var maxStageHeap uint64
	var maxFinalHeap uint64
	b.ReportAllocs()
	for index := 0; index < b.N; index++ {
		b.StopTimer()
		runtime.GC()
		var before runtime.MemStats
		runtime.ReadMemStats(&before)
		b.StartTimer()
		builder := basetypes.NewFileFactIndexBuilder(base, source, tree.RootNode())
		b.StopTimer()
		var afterStage runtime.MemStats
		runtime.ReadMemStats(&afterStage)
		b.StartTimer()
		builder.Rebuild(complete, source)
		builder.Freeze(&basetypes.FlowFactBuilder{}, nil)
		b.StopTimer()
		var afterFinal runtime.MemStats
		runtime.ReadMemStats(&afterFinal)
		stageHeap := afterStage.HeapAlloc - before.HeapAlloc
		finalHeap := afterFinal.HeapAlloc - before.HeapAlloc
		if stageHeap > maxStageHeap {
			maxStageHeap = stageHeap
		}
		if finalHeap > maxFinalHeap {
			maxFinalHeap = finalHeap
		}
	}
	b.ReportMetric(float64(maxStageHeap), "heap_stage_bytes")
	b.ReportMetric(float64(maxFinalHeap), "heap_final_bytes")
}
