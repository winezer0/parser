package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustActixServerRunRequiresReceiver checks spawn evidence for run calls.
func TestRustActixServerRunRequiresReceiver(t *testing.T) {
	src := []byte(`use actix_web::HttpServer;
fn run() {}
fn other() { run(); }
fn main() { HttpServer::new(|| {}).run(); }`)
	result, err := NewRustExtractor().Extract("Server.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			owners[node.ID] = node.Name
		}
	}
	spawned := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeSpawns || len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaActixServer {
			continue
		}
		spawned[owners[edge.From]]++
	}
	if len(spawned) != 1 || spawned["main"] != 1 {
		t.Fatalf("Actix run owners=%v", spawned)
	}
}
