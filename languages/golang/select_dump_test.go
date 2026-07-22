package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestSelectChannelEdges verifies channel receive and send operations in select statements
// EdgeRecvs and EdgeSends edges can be generated correctly
func TestSelectChannelEdges(t *testing.T) {
	src := []byte(`package p
func foo() {
	ch := make(chan int)
	ch2 := make(chan string)

	// Short variable declaration + receive
	val := <-ch
	_ = val

	// naked reception
	<-ch

	// Receive and send in select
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

	// Expectation: naked reception <-ch (1 item), select ->-ch (1 item) total = 2 items
	// send: ch2 <- "done" in select = 1 item
	if recvEdges < 2 {
		t.Errorf("expected >=2 recv edges (standalone <-ch, select v:=<-ch), got %d", recvEdges)
	}
	if sendEdges == 0 {
		t.Error("expected >=1 send edges from select case ch2 <- 'done'")
	}
}
