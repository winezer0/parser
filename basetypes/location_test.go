package basetypes

import "testing"

func TestIsSyntheticFilePath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "empty is unknown", path: "", want: false},
		{name: "dot", path: ".", want: true},
		{name: "unresolved", path: `./UNRS::[file]::[os/exec]`, want: true},
		{name: "qualified unresolved", path: `repo::UNRS::target`, want: true},
		{name: "windows unresolved", path: `.\UNRS::target`, want: true},
		{name: "real path", path: `pkg\handler.go`, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsSyntheticFilePath(tc.path); got != tc.want {
				t.Fatalf("IsSyntheticFilePath(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func TestNormalizeNodeLocation(t *testing.T) {
	tests := []struct {
		name string
		node Node
		path string
		line int
	}{
		{name: "synthetic", node: Node{FilePath: `./UNRS::target`, StartLine: 8, EndLine: 9}},
		{name: "external without line", node: Node{FilePath: ".", Source: SourceStd}},
		{name: "real path", node: Node{FilePath: `pkg\handler.go`, StartLine: 8, EndLine: 9}, path: "pkg/handler.go", line: 8},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := tc.node
			NormalizeNodeLocation(&node)
			if node.FilePath != tc.path || node.StartLine != tc.line {
				t.Fatalf("normalized node = %#v, want path=%q line=%d", node, tc.path, tc.line)
			}
		})
	}
}

func TestHasSourceLocation(t *testing.T) {
	if !HasSourceLocation(&Node{FilePath: `pkg\handler.go`, StartLine: 8}) {
		t.Fatal("expected real node location")
	}
	if HasSourceLocation(&Node{FilePath: `UNRS::target`, StartLine: 8}) {
		t.Fatal("synthetic path must not be a source location")
	}
}

func TestNormalizeEdgeLocation(t *testing.T) {
	edge := &Edge{SourceFile: `pkg\handler.go`, Line: 8}
	NormalizeEdgeLocation(edge)
	if edge.SourceFile != "pkg/handler.go" || edge.Line != 8 {
		t.Fatalf("real edge location = %#v", edge)
	}
	edge = &Edge{SourceFile: `./UNRS::target`, Line: 8}
	NormalizeEdgeLocation(edge)
	if edge.SourceFile != "" || edge.Line != 0 {
		t.Fatalf("synthetic edge location = %#v", edge)
	}
}
