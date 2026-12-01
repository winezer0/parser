package prequery

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/tsitter/golang"
)

// TestParseFileTimeoutBounds freezes admission boundaries, the cap and overflow safety.
func TestParseFileTimeoutBounds(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int
		want time.Duration
	}{
		{name: "negative defensive input", size: -1, want: 5 * time.Second},
		{name: "empty", size: 0, want: 5 * time.Second},
		{name: "small", size: 1, want: 5 * time.Second},
		{name: "first boundary", size: 4 << 20, want: 5 * time.Second},
		{name: "next byte", size: (4 << 20) + 1, want: 10 * time.Second},
		{name: "second boundary", size: 8 << 20, want: 10 * time.Second},
		{name: "large generated input", size: 20628657, want: 25 * time.Second},
		{name: "last uncapped boundary", size: 20 << 20, want: 25 * time.Second},
		{name: "cap begins", size: (20 << 20) + 1, want: 30 * time.Second},
		{name: "above cap", size: 100 << 20, want: 30 * time.Second},
		{name: "maximum integer", size: int(^uint(0) >> 1), want: 30 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, parseFileTimeout(tc.size))
		})
	}
}

// TestParseFileDeadlineDiscardsParser checks actual native cancellation and subsequent pool health.
func TestParseFileDeadlineDiscardsParser(t *testing.T) {
	source := []byte("package example\n" + strings.Repeat("var value int\n", 20000))
	tree, err := parseFile(source, golang.GetLanguage(), 0)
	if tree != nil {
		tree.Close()
	}
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Nil(t, tree)

	source = []byte("package healthy\nfunc Answer() int { return 42 }\n")
	tree, err = ParseFile(source, golang.GetLanguage())
	require.NoError(t, err)
	defer tree.Close()
	require.Equal(t, "source_file", tree.RootNode().Type())
	require.False(t, tree.RootNode().HasError())
	require.Equal(t, string(source), tree.RootNode().Content(source))
}

// TestParseFileInvalidLanguage retains errors and avoids publishing an invalid tree.
func TestParseFileInvalidLanguage(t *testing.T) {
	tree, err := ParseFile([]byte("package example"), nil)
	require.Error(t, err)
	require.Nil(t, tree)
}
