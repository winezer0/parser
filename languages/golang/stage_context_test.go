package golang

import "testing"

func TestGoStageProcessorsIgnoreMissingContext(t *testing.T) {
	handler := NewGoHandler()
	processors := []struct {
		name string
		run  func()
	}{
		{name: "api flow", run: func() { handler.ProcessAPIFlow(nil, nil, nil) }},
		{name: "structural facts", run: func() { handler.ProcessStructuralFacts(nil, nil, nil) }},
		{name: "full value flow", run: func() { handler.ProcessFullValueFlow(nil, nil, nil) }},
		{name: "base value flow", run: func() { handler.ProcessBaseValueFlow(nil, nil, nil) }},
		{name: "returns to", run: func() { handler.ProcessReturnsTo(nil, nil, nil) }},
		{name: "closures", run: func() { handler.ProcessClosures(nil, nil, nil) }},
		{name: "calls", run: func() { handler.ProcessCalls(nil, nil, nil) }},
		{name: "sql", run: func() { handler.ProcessSQL(nil, nil, nil) }},
		{name: "routes", run: func() { handler.ProcessRoutes(nil, nil, nil) }},
		{name: "flags", run: func() { handler.ProcessFlags(nil, nil, nil) }},
		{name: "observability", run: func() { handler.ProcessObservability(nil, nil, nil) }},
		{name: "pubsub", run: func() { handler.ProcessPubSub(nil, nil, nil) }},
		{name: "websocket", run: func() { handler.ProcessWebSocket(nil, nil, nil) }},
	}
	for _, tt := range processors {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Fatalf("stage panicked with missing context: %v", recovered)
				}
			}()
			tt.run()
		})
	}
}
