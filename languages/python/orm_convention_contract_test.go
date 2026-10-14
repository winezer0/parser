package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonORMConventionNames checks table names across pluralization forms.
func TestPythonORMConventionNames(t *testing.T) {
	const source = "class Base(DeclarativeBase):\n    pass\nclass Category(Base):\n    pass\nclass Status(Base):\n    pass\nclass Box(Base):\n    pass\nclass Dish(Base):\n    pass\nclass User(Base):\n    pass\n"
	result, err := NewPythonExtractor().Extract("orm_names.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"categories": false, "statuses": false, "boxes": false, "dishes": false, "users": false}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindTable {
			if _, ok := want[node.Name]; ok {
				want[node.Name] = true
			} else {
				t.Errorf("unexpected table %q", node.Name)
			}
		}
	}
	for table, seen := range want {
		if !seen {
			t.Errorf("missing table %q", table)
		}
	}
}

// TestPythonDynamicTableNameDoesNotCreateConventionTable preserves unresolved table evidence.
func TestPythonDynamicTableNameDoesNotCreateConventionTable(t *testing.T) {
	cases := []string{
		"class Base(DeclarativeBase):\n    pass\nclass User(Base):\n    __tablename__ = prefix + '_users'\n",
		"class Article(models.Model):\n    class Meta:\n        db_table = prefix + '_articles'\n",
	}
	for _, source := range cases {
		result, err := NewPythonExtractor().Extract("orm_dynamic.py", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindTable {
				t.Fatalf("dynamic table declaration produced confirmed table %q", node.Name)
			}
		}
	}
}
