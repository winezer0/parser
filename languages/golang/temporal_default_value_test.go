package golang

import (
	"testing"

	tsitter "github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/golang"
)

// TestGoArgDefaultValueClassifiesOnlyStaticTemporalDefaults verifies literal and constant default evidence remains distinct.
func TestGoArgDefaultValueClassifiesOnlyStaticTemporalDefaults(t *testing.T) {
	const source = `package sample
func dynamic() string { return "" }
func run() {
	_ = "literal"
	_ = DefaultName
	_ = defaults.ActivityName
	_ = dynamic()
}`
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(grammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(t.Context(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	nodes := map[string]*tsitter.Node{}
	walkAST(tree.RootNode(), func(node *tsitter.Node) bool {
		if node != nil {
			nodes[node.Content([]byte(source))] = node
		}
		return true
	})
	for _, test := range []struct {
		expr    string
		want    string
		isConst bool
		ok      bool
	}{
		{expr: `"literal"`, want: "literal", isConst: false, ok: true},
		{expr: "DefaultName", want: "DefaultName", isConst: true, ok: true},
		{expr: "defaults.ActivityName", want: "ActivityName", isConst: true, ok: true},
		{expr: "dynamic()", ok: false},
	} {
		t.Run(test.expr, func(t *testing.T) {
			value, isConst, ok := goArgDefaultValue(nodes[test.expr], []byte(source))
			if value != test.want || isConst != test.isConst || ok != test.ok {
				t.Fatalf("default=(%q,%t,%t), want (%q,%t,%t)", value, isConst, ok, test.want, test.isConst, test.ok)
			}
		})
	}
	if value, isConst, ok := goArgDefaultValue(nil, []byte(source)); value != "" || isConst || ok {
		t.Fatalf("nil default=(%q,%t,%t)", value, isConst, ok)
	}
}
