package golang

import (
	"strings"
	"testing"
)

// TestGoDataflow_SelectorCallPreservesPackageQualifier 验证包限定调用保留限定符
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

	// 不应出现 collapsed 形式（无包限定符）
	for _, e := range result.Edges {
		if strings.Contains(e.To, "[TrimSpace]") && !strings.Contains(e.To, "PkgName:") {
			t.Error("package-qualified TrimSpace should not appear without package qualifier")
		}
		if strings.Contains(e.To, "[Sprintf]") && !strings.Contains(e.To, "PkgName:") {
			t.Error("package-qualified Sprintf should not appear without package qualifier")
		}
	}
}

// TestGoDataflow_NonImportedReceiverFallsBack 验证非导入接收器使用 *.<method> 形式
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

	// buf 是参数，不是导入，应使用不含 Package: 的 Write 形式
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

// TestGoDataflow_SelectorValuePreservesQualifier 验证选择器值访问保留限定符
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
