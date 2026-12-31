package java

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

// javaFixturePath resolves the shared fixture root for main and isolated worktrees.
func javaFixturePath(t *testing.T, relative string) string {
	t.Helper()
	root := os.Getenv("MGSAST_TEST_VULNDEMO_ROOT")
	if root == "" {
		_, filename, _, ok := runtime.Caller(0)
		require.True(t, ok)
		root = filepath.Join(filepath.Dir(filename), "../../../vulndemo")
	}
	return filepath.Join(root, relative)
}
