package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJavaConfigReadsUseSameLineMethodOwners(t *testing.T) {
	const source = `class Config { static String first() { return System.getenv("FIRST"); } static String second() { return System.getenv("SECOND"); } }
`
	result, err := NewJavaExtractor().Extract("Config.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners, keys := map[string]string{}, map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindConfigKey {
			keys[node.Name] = node.ID
		}
	}
	got := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig {
			got[edge.To] = edge.From
		}
	}
	if got[keys["FIRST"]] != owners["first"] || got[keys["SECOND"]] != owners["second"] {
		t.Fatalf("config owners=%v, keys=%v, methods=%v", got, keys, owners)
	}
}
