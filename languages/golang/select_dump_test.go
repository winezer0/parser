package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestSelectChannelEdges 验证 select 语句中通道接收和发送操作
// 能正确生成 EdgeRecvs 和 EdgeSends 边
func TestSelectChannelEdges(t *testing.T) {
	src := []byte(`package p
func foo() {
	ch := make(chan int)
	ch2 := make(chan string)

	// 短变量声明 + 接收
	val := <-ch
	_ = val

	// 裸接收
	<-ch

	// select 中的接收和发送
	select {
	case v := <-ch:
		_ = v
	case ch2 <- "done":
	default:
	}
}
`)
	handler := NewGoHandler()
	extractor := pipeline.NewExtractPipeline(handler)
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	var recvEdges, sendEdges int
	for _, e := range result.Edges {
		switch e.Kind {
		case basetypes.EdgeRecvs:
			recvEdges++
		case basetypes.EdgeSends:
			sendEdges++
		}
	}

	// 期望：裸接收 <-ch（1条），select 中 ->-ch（1条）共=2条
	// send: ch2 <- "done" 在 select 中 = 1条
	if recvEdges < 2 {
		t.Errorf("expected >=2 recv edges (standalone <-ch, select v:=<-ch), got %d", recvEdges)
	}
	if sendEdges == 0 {
		t.Error("expected >=1 send edges from select case ch2 <- 'done'")
	}
}
