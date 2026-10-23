package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestUnresolvedReceiverBoundaries retains direct declarations before uncertain inherited members.
func TestUnresolvedReceiverBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, source, state, kind string
	}{
		{"inherited member", "class Box : Parent() {\nfun caller() { run() }\n}", basetypes.LexicalUnknown, ""},
		{"own member before inheritance", "class Box : Parent() {\nfun run() {}\nfun caller() { run() }\n}", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"local before inheritance", "class Box : Parent() {\nfun caller(run: () -> Unit) { run() }\n}", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"extension receiver", "fun Worker.caller() { run() }", basetypes.LexicalUnknown, ""},
		{"extension parameter", "fun Worker.caller(run: () -> Unit) { run() }", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"contextual lambda receiver", "fun caller(worker: Worker) { with(worker) { run() } }", basetypes.LexicalUnknown, ""},
		{"lambda keeps outer local function", "fun caller(worker: Worker) {\nfun run() {}\nwith(worker) { run() }\n}", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"lambda keeps outer parameter", "fun caller(worker: Worker, run: () -> Unit) { with(worker) { run() } }", basetypes.LexicalUnknown, basetypes.LexicalParameter},
		{"lambda future local is absent before receiver", "fun caller(worker: Worker) {\nwith(worker) { run() }\nfun run(value: Int = 0) {}\n}", basetypes.LexicalUnknown, ""},
		{"typed receiver lambda", "val callback: Worker.() -> Unit = { run() }", basetypes.LexicalUnknown, ""},
		{"ordinary typed lambda", "val callback: () -> Unit = { run() }", basetypes.LexicalAbsent, ""},
		{"extension getter receiver", "val Worker.value: Int\nget() { run(); return 0 }", basetypes.LexicalUnknown, ""},
		{"constructor receiver default", "class Box(val callback: Worker.() -> Unit = { run() })", basetypes.LexicalUnknown, ""},
		{"parameter receiver default", "fun caller(callback: Worker.() -> Unit = { run() }) {}", basetypes.LexicalUnknown, ""},
		{"nullable receiver function", "val callback: (Worker.() -> Unit)? = { run() }", basetypes.LexicalUnknown, ""},
		{"ordinary parameter default", "fun caller(callback: () -> Unit = { run() }) {}", basetypes.LexicalAbsent, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := shared.New(buildTestFacts(t, tc.source, "caller.kt"))
			require.NoError(t, err)
			got := index.Lookup("run", callPosition(tc.source))
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.kind, got.Binding.Kind)
		})
	}
}
