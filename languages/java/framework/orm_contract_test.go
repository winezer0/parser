package framework_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestJavaORMTableIdentity checks explicit names, convention, and shared tables.
func TestJavaORMTableIdentity(t *testing.T) {
	src := []byte(`@Entity class Category {}
@Entity class Address {}
@Entity class OrderLine {}
@Entity(name = "drafts") @Table(name = "finals") class Draft {}
@Entity @Table(name = "shared") class First {}
@Entity @Table(name = "shared") class Second {}`)
	result, err := java.NewJavaExtractor().Extract("Models.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"Category": "categories", "Address": "addresses", "OrderLine": "order_lines", "Draft": "finals", "First": "shared", "Second": "shared"}
	tables := map[string]bool{}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindTable {
			tables[node.Name] = true
		}
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeModelsTable {
			continue
		}
		owner := basetypes.ToNodeFromID(edge.From).Name
		if table, ok := want[owner]; ok && basetypes.ToNodeFromID(edge.To).Name == table {
			delete(want, owner)
		}
	}
	if len(want) != 0 || len(tables) != 5 {
		t.Errorf("missing model edges=%v, tables=%v", want, tables)
	}
}
