package basetypes

import (
	"testing"
)

func TestModuleNodeID(t *testing.T) {
	tests := []struct {
		name      string
		ecosystem string
		path      string
		version   string
		want      string
	}{
		{
			name:      "Go module with version",
			ecosystem: "go",
			path:      "github.com/foo/bar",
			version:   "v1.0.0",
			want:      "NODE::[module]::[bar]::[]::[0]::[0]::[PkgName:github.com/foo/bar]::[Language:go]::[Origin:ext]::[Version:v1.0.0]",
		},
		{
			name:      "Go module without version",
			ecosystem: "go",
			path:      "github.com/foo/bar",
			version:   "",
			want:      "NODE::[module]::[bar]::[]::[0]::[0]::[PkgName:github.com/foo/bar]::[Language:go]::[Origin:ext]",
		},
		{
			name:      "npm package with version",
			ecosystem: "npm",
			path:      "lodash",
			version:   "4.17.0",
			want:      "NODE::[module]::[lodash]::[]::[0]::[0]::[PkgName:lodash]::[Language:npm]::[Origin:ext]::[Version:4.17.0]",
		},
		{
			name:      "pypi package without version",
			ecosystem: "pypi",
			path:      "requests",
			version:   "",
			want:      "NODE::[module]::[requests]::[]::[0]::[0]::[PkgName:requests]::[Language:pypi]::[Origin:ext]",
		},
		{
			name:      "stdlib module",
			ecosystem: "go",
			path:      "stdlib",
			version:   "",
			want:      "NODE::[module]::[stdlib]::[]::[0]::[0]::[PkgName:stdlib]::[Language:go]::[Origin:ext]",
		},
		{
			name:      "Go module with major version path suffix",
			ecosystem: "go",
			path:      "github.com/foo/bar/v2",
			version:   "v2.0.0",
			want:      "NODE::[module]::[bar]::[]::[0]::[0]::[PkgName:github.com/foo/bar/v2]::[Language:go]::[Origin:ext]::[Version:v2.0.0]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MakeEcoModuleNodeID(tt.ecosystem, tt.path, tt.version)
			if got != tt.want {
				t.Errorf("ModuleNodeID() = %q, want %q", got, tt.want)
			}
			// Verify round-trip: ParseUnifiedNodeID can parse it
			tn := ParseUnifiedNodeID(got)
			if tn.NodeKind != KindModule {
				t.Errorf("ParseUnifiedNodeID().NodeKind = %q, want %q", tn.NodeKind, KindModule)
			}
			if tn.PkgName != tt.path {
				t.Errorf("ParseUnifiedNodeID().PkgName = %q, want %q", tn.PkgName, tt.path)
			}
			if tn.Language != tt.ecosystem {
				t.Errorf("ParseUnifiedNodeID().Language = %q, want %q", tn.Language, tt.ecosystem)
			}
			if tn.Version != tt.version {
				t.Errorf("ParseUnifiedNodeID().Version = %q, want %q", tn.Version, tt.version)
			}
		})
	}
}

func TestShortModuleName(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{path: "github.com/foo/bar", want: "bar"},
		{path: "github.com/foo/bar/v2", want: "bar"},
		{path: "lodash", want: "lodash"},
		{path: "requests", want: "requests"},
		{path: "stdlib", want: "stdlib"},
		{path: "", want: ""},
		{path: "github.com/org/pkg/v10", want: "pkg"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := ShortModuleName(tt.path)
			if got != tt.want {
				t.Errorf("ShortModuleName(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestIsMajorVersionSegment(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{s: "v2", want: true},
		{s: "v10", want: true},
		{s: "v0", want: true},
		{s: "v", want: false},
		{s: "v2beta", want: false},
		{s: "2", want: false},
		{s: "main", want: false},
		{s: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			got := IsMajorVersionSegment(tt.s)
			if got != tt.want {
				t.Errorf("IsMajorVersionSegment(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
