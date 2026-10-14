package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// TestPythonIncompleteSyntaxKeepsValidFacts checks extraction around editor buffers.
func TestPythonIncompleteSyntaxKeepsValidFacts(t *testing.T) {
	cases := []struct{ name, source string }{
		{"incomplete call", "def valid():\n    return 1\n\ninvalid(\n"},
		{"incomplete class", "def valid():\n    return 1\n\nclass Broken(\n"},
		{"incomplete assignment", "def valid():\n    return 1\n\nvalue = \n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewPythonExtractor().Extract("partial.py", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "valid" {
					found = true
				}
			}
			if !found {
				t.Fatal("valid function lost after incomplete syntax")
			}
		})
	}
}

// TestPythonAbsentSyntaxNodesDoNotCreateEvidence checks optional AST slots.
func TestPythonAbsentSyntaxNodesDoNotCreateEvidence(t *testing.T) {
	if extractPyParamTypeText(nil, nil) != "" || extractPyParamName(nil, nil) != "" {
		t.Error("absent parameter created type evidence")
	}
	if pyAnnotationNode(nil) != nil || len(pyCompositeTypeNames(nil, nil)) != 0 {
		t.Error("absent annotation created type evidence")
	}
	parent, _ := pyDirectClassParent(nil, nil)
	if pyRaiseExceptionName(nil, nil) != "" || parent != "" {
		t.Error("absent owner created exception or class evidence")
	}
	if pyStringLiteralContent(nil, nil) != "" || isPyBaseSource(nil) {
		t.Error("absent expression created value evidence")
	}
	if isPyCallTarget(nil) || isPyWriteContext(nil) {
		t.Error("absent property has call or write context")
	}
	if value, ok := pyLocalReceiverTypeAt(nil, nil, "value"); ok || value != "" {
		t.Error("absent receiver acquired a type")
	}
	if name, value := pyCheckAssignment(nil, "__tablename__", nil); name != "" || value != "" {
		t.Error("absent table assignment acquired a value")
	}
	if extractStringLiteral(nil, nil) != "" || pyFirstIdentifierArg(nil, nil) != "" || pyConfigKeyLiteral(nil, nil, nil) != "" {
		t.Error("absent literal acquired a value")
	}
	visited := false
	walkPyTree(nil, func(_ *sitter.Node) { visited = true })
	if visited || pyChannelsHandlerName("***") != "" || linePrefix("abc", -1) != "" || matchString("abc", nil, 1) != "" {
		t.Error("invalid syntax location acquired a graph fact")
	}
}
