package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoDataflow_SelectorCallPreservesPackageQualifier verifies the package qualification call preservation qualifier
func TestGoDataflow_SelectorCallPreservesPackageQualifier(t *testing.T) {
	src := []byte(`package foo

import (
	"fmt"
	"strings"
)

func Handler(input string) string {
	cleaned := strings.TrimSpace(input)
	return fmt.Sprintf("got: %s", cleaned)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	hasStringsTrimSpace := false
	hasFmtSprintf := false
	for _, e := range result.Edges {
		if strings.Contains(e.To, "[TrimSpace]") && strings.Contains(e.To, "PkgName:strings") {
			hasStringsTrimSpace = true
		}
		if strings.Contains(e.To, "[Sprintf]") && strings.Contains(e.To, "PkgName:fmt") {
			hasFmtSprintf = true
		}
	}

	if !hasStringsTrimSpace {
		t.Error("dataflow walker must preserve the `strings` qualifier on TrimSpace calls")
	}
	if !hasFmtSprintf {
		t.Error("dataflow walker must preserve the `fmt` qualifier on Sprintf calls")
	}

	// The collapsed form should not appear (no package qualifier)
	for _, e := range result.Edges {
		if strings.Contains(e.To, "[TrimSpace]") && !strings.Contains(e.To, "PkgName:") {
			t.Error("package-qualified TrimSpace should not appear without package qualifier")
		}
		if strings.Contains(e.To, "[Sprintf]") && !strings.Contains(e.To, "PkgName:") {
			t.Error("package-qualified Sprintf should not appear without package qualifier")
		}
	}
}

// TestGoDataflow_NonImportedReceiverFallsBack validates non-imported receivers using the *.<method> form
func TestGoDataflow_NonImportedReceiverFallsBack(t *testing.T) {
	src := []byte(`package foo

type Buffer struct{}

func (b *Buffer) Write(p []byte) {}

func Run(buf *Buffer, data []byte) {
	buf.Write(data)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// buf is a parameter, not an import, you should use the Write form without Package:
	seen := false
	for _, e := range result.Edges {
		if strings.Contains(e.To, "[Write]") && !strings.Contains(e.To, "Package:") {
			seen = true
		}
	}
	if !seen {
		t.Error("the walker must still emit local method form for non-import receivers")
	}
}

// TestGoDataflow_UnresolvedMethodEndpointKeepsCallsite verifies query-only anchors remain file scoped.
func TestGoDataflow_UnresolvedMethodEndpointKeepsCallsite(t *testing.T) {
	src := []byte("package foo\nfunc Handler(c *Context) { value := c.Query(\"id\"); sink(value) }\n")
	result, err := NewGoExtractor().Extract("handler.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		endpoint := basetypes.ToNodeFromID(edge.From)
		if endpoint.SymbolName() == "Query" && endpoint.FilePath == "handler.go" && endpoint.StartLine == 2 {
			return
		}
	}
	t.Fatal("Query dataflow endpoint must retain its callsite location")
}

// TestGoDataflow_SelectorValuePreservesQualifier validates selector value access preservation qualifiers
func TestGoDataflow_SelectorValuePreservesQualifier(t *testing.T) {
	src := []byte(`package foo

import "os"

func DefaultPerm() any {
	return os.ModePerm
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	foundProperShape := false
	for _, e := range result.Edges {
		if strings.Contains(e.From, "QualName:extern") ||
			strings.Contains(e.To, "QualName:extern") {
			foundProperShape = true
		}
	}
	if !foundProperShape {
		t.Error("selector-value access (os.ModePerm) must emit the extern:: shape")
	}
}
