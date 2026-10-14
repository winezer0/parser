package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinSpringTableNameEvidence checks literal and dynamic entity table names.
func TestKotlinSpringTableNameEvidence(t *testing.T) {
	const source = `@Entity
@Table(name = "users")
class User
@Entity
@Table(name = TABLE_NAME)
class Dynamic
@Entity
class Default`
	result, err := NewKotlinExtractor().Extract("Entity.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"User": "users", "Dynamic": "Dynamic", "Default": "Default"}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindType || !wantHasName(want, node.Name) {
			continue
		}
		if node.Meta[basetypes.MetaSpringEntity] != true || node.Meta[basetypes.MetaTableName] != want[node.Name] {
			t.Errorf("entity %s meta = %#v", node.Name, node.Meta)
		}
		delete(want, node.Name)
	}
	if len(want) != 0 {
		t.Fatalf("missing entities %#v", want)
	}
}

func wantHasName(want map[string]string, name string) bool {
	_, ok := want[name]
	return ok
}
