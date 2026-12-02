package lexical

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestControlSnapshotDeterminism requires repeated extraction to preserve every ordered fact byte.
func TestControlSnapshotDeterminism(t *testing.T) {
	for _, test := range []struct{ name, body string }{
		{"foreach join", `foreach ($items as $item) { $z = new Z(); $a = new A(); }`},
		{"branch join", `if ($flag) { $z = new Z(); $a = new A(); } else { $a = new A(); $z = new Z(); }`},
		{"for effects", `for (; $flag; $z = new Z(), $a = new A()) { $z = new Z(); $a = new A(); }`},
		{"short circuit effects", `$flag && (($z = new Z()) && ($a = new A()));`},
		{"exception effects", `try { $z = new Z(); $a = new A(); } catch (E $error) { $z = new Z(); $a = new A(); }`},
		{"switch effects", `switch ($flag) { case 1: $z = new Z(); $a = new A(); case 2: $a = new A(); break; }`},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "<?php function run($flag, $items) { " + test.body + " }"
			root := parse(t, source)
			first := Build(root, []byte(source))
			require.True(t, first.Complete, first.Diagnostics)
			_, err := shared.New(first)
			require.NoError(t, err)
			want, err := json.Marshal(first)
			require.NoError(t, err)
			for iteration := 0; iteration < 64; iteration++ {
				got, err := json.Marshal(Build(root, []byte(source)))
				require.NoError(t, err)
				require.Equal(t, string(want), string(got), "iteration %d", iteration)
			}
		})
	}
}
