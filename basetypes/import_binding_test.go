package basetypes

import "testing"

func TestBuildImportSiteID(t *testing.T) {
	tests := []struct {
		name   string
		source string
		file   string
		line   int
		col    int
		want   string
	}{
		{name: "parser", source: ImportBindingSourceParserHeuristic, file: "src/main.go", line: 3, col: 7, want: "parser_heuristic:src/main.go:3:7"},
		{name: "canonical path", source: ImportBindingSourceUserConfig, file: `src\main.go`, line: 1, col: 0, want: "user_config:src/main.go:1:0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildImportSiteID(tt.source, tt.file, tt.line, tt.col); got != tt.want {
				t.Fatalf("BuildImportSiteID() = %q, want %q", got, tt.want)
			}
		})
	}
}
