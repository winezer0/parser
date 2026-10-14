package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPythonSQLCallsiteInsideLambdaUsesClosureOwner(t *testing.T) {
	const source = "def outer():\n    calc = lambda: func.calc_total(User.id)\n"
	result, err := NewPythonExtractor().Extract("query.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var functionID, closureID, sqlOwner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			functionID = node.ID
		}
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			sqlOwner = edge.From
		}
	}
	if functionID == "" || closureID == "" || sqlOwner != closureID || sqlOwner == functionID {
		t.Fatalf("function=%q closure=%q SQL owner=%q, want closure", functionID, closureID, sqlOwner)
	}
}

func TestPythonPubSubCallsiteInsideLambdaUsesClosureOwner(t *testing.T) {
	const source = "def outer():\n    send = lambda: kafka.produce('orders')\n"
	result, err := NewPythonExtractor().Extract("events.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var functionID, closureID, eventOwner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			functionID = node.ID
		}
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeEmits && edge.Meta != nil && edge.Meta[basetypes.MetaTransport] == "kafka" {
			eventOwner = edge.From
		}
	}
	if functionID == "" || closureID == "" || eventOwner != closureID || eventOwner == functionID {
		t.Fatalf("function=%q closure=%q event owner=%q, want closure", functionID, closureID, eventOwner)
	}
}
