package cnative

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/c"
)

// TestOffsetPointerOperands selects only syntactically plausible offset operands.
func TestOffsetPointerOperands(t *testing.T) {
	for _, item := range []struct {
		expression string
		want       []string
	}{
		{"ptr + index", []string{"ptr", "index"}},
		{"index + ptr", []string{"index", "ptr"}},
		{"ptr - index", []string{"ptr"}},
		{"(ptr + 1)", []string{"ptr"}},
		{"ptr * index", nil},
		{"ptr", nil},
	} {
		t.Run(item.expression, func(t *testing.T) {
			source := []byte("int run(int ptr, int index) { return " + item.expression + "; }")
			parser := tsitter.NewParser()
			defer parser.Close()
			require.NoError(t, parser.SetLanguage(c.GetLanguage()))
			tree, err := parser.ParseCtx(context.Background(), nil, source)
			require.NoError(t, err)
			defer tree.Close()
			ret := findReturn(tree.RootNode())
			require.NotNil(t, ret)
			var got []string
			for _, node := range OffsetPointerOperands(ret.NamedChild(0), source) {
				got = append(got, node.Content(source))
			}
			require.Equal(t, item.want, got)
		})
	}
	require.Nil(t, OffsetPointerOperands(nil, nil))
}

// findReturn selects the return expression in a small parser fixture.
func findReturn(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "return_statement" {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if found := findReturn(node.NamedChild(i)); found != nil {
			return found
		}
	}
	return nil
}
