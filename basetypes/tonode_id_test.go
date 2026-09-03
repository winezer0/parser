package basetypes

import (
	"testing"
)

// TestEcosysRoundTrip verifies that Ecosys field survives ID encode/decode round-trip.
func TestEcosysRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		ecosys string
	}{
		{"empty", ""},
		{"gin", "gin"},
		{"express", "express"},
		{"nestjs", "nestjs"},
		{"with-special/chars", "my-framework/v2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tn := ToNode{
				NodeKind:   KindFunction,
				Name:       "handler",
				FilePath:   "test.go",
				StartLine:  10,
				Language:   LanguageGo,
				Ecosys:     tc.ecosys,
				IsResolved: true,
			}
			id := tn.ToNodeID()
			parsed := ParseUnifiedNodeID(id)
			if parsed.Ecosys != tc.ecosys {
				t.Errorf("Ecosys round-trip failed: got %q, want %q", parsed.Ecosys, tc.ecosys)
			}
		})
	}
}

// TestNegativePositionRoundTrip verifies that negative unresolved positions survive round-trip.
func TestNegativePositionRoundTrip(t *testing.T) {
	cases := []struct {
		name     string
		line     int
		col      int
		resolved bool
		wantLine int
		wantCol  int
	}{
		{"unresolved_both_neg", -1, -1, false, -1, -1},
		{"unresolved_zero_normalized", 0, 0, false, -1, -1},
		{"unresolved_mixed", -1, 0, false, -1, -1},
		{"resolved_one_ten", 10, 5, true, 10, 5},
		{"resolved_zero", 0, 0, true, 0, 0},
		{"resolved_neg", -1, -1, true, -1, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tn := ToNode{
				NodeKind:   KindFunction,
				Name:       "foo",
				FilePath:   "test.go",
				StartLine:  tc.line,
				StartCol:   tc.col,
				Language:   LanguageGo,
				IsResolved: tc.resolved,
			}
			id := tn.ToNodeID()
			parsed := ParseUnifiedNodeID(id)
			if parsed.StartLine != tc.wantLine {
				t.Errorf("StartLine round-trip failed: got %d, want %d (id=%s)", parsed.StartLine, tc.wantLine, id)
			}
			if parsed.StartCol != tc.wantCol {
				t.Errorf("StartCol round-trip failed: got %d, want %d (id=%s)", parsed.StartCol, tc.wantCol, id)
			}
		})
	}
}

// TestArgCountErrorHandling verifies invalid ArgCount values do not decode as zero.
func TestArgCountErrorHandling(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		wantNil bool
		wantVal string
	}{
		{"empty_value", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]::[ArgCount:]", true, ""},
		{"invalid_text", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]::[ArgCount:invalid]", true, ""},
		{"negative", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]::[ArgCount:-1]", true, ""},
		{"zero", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]::[ArgCount:0]", false, "0"},
		{"positive", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]::[ArgCount:3]", false, "3"},
		{"range", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]::[ArgCount:1..8]", false, "1..8"},
		{"unbounded", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]::[ArgCount:1..*]", false, "1..*"},
		{"no_argcount", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]", true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tn := ParseUnifiedNodeID(tc.id)
			if tc.wantNil {
				if tn.ArgCount != nil {
					t.Errorf("ArgCount should be nil, got %s", tn.ArgCount.String())
				}
				return
			}
			if tn.ArgCount == nil {
				t.Errorf("ArgCount should be %s, got nil", tc.wantVal)
			} else if tn.ArgCount.String() != tc.wantVal {
				t.Errorf("ArgCount = %s, want %s", tn.ArgCount.String(), tc.wantVal)
			}
		})
	}
}

// TestStrictCanonicalIDValidation verifies strict canonical ID reuse rules.
func TestStrictCanonicalIDValidation(t *testing.T) {
	cases := []struct {
		name       string
		id         string
		isResolved bool
		wantReuse  bool
	}{
		{"canonical_resolved", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]", true, true},
		{"canonical_unresolved", "UNRS::[function]::[foo]::[]::[-1]::[-1]::[Language:go]", true, true},
		{"legacy_format", "legacy:foo", true, false},
		{"closure_format", "owner#closure@+10", true, false},
		{"empty_id", "", true, false},
		{"random_string", "not_an_id", true, false},
		{"only_prefix", "NODE::", true, false},
		{"too_few_segments", "NODE::[function]::[foo]", true, false},
		{"no_brackets", "NODE::function:foo:0:0", true, false},
		{"bad_extra_segment", "NODE::[function]::[foo]::[]::[0]::[0]::badformat", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tn := ToNode{
				ID:         tc.id,
				NodeKind:   KindFunction,
				Name:       "foo",
				FilePath:   "test.go",
				IsResolved: tc.isResolved,
			}
			result := tn.ToNodeID()
			if tc.wantReuse {
				if result != tc.id {
					t.Errorf("expected ID reuse, got %q, want %q", result, tc.id)
				}
				return
			}
			if result == tc.id && tc.id != "" {
				t.Errorf("expected ID regeneration, got same ID %q", result)
			}
		})
	}
}

// TestCanonicalIDValidation keeps legacy non-canonical rejection coverage.
func TestCanonicalIDValidation(t *testing.T) {
	cases := []struct {
		name       string
		id         string
		isResolved bool
		wantReuse  bool
	}{
		{"canonical_resolved", "NODE::[function]::[foo]::[]::[0]::[0]::[Language:go]", true, true},
		{"canonical_unresolved", "UNRS::[function]::[foo]::[]::[-1]::[-1]::[Language:go]", true, true},
		{"legacy_format", "legacy:foo", true, false},
		{"closure_format", "owner#closure@+10", true, false},
		{"empty_id", "", true, false},
		{"random_string", "not_an_id", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tn := ToNode{
				ID:         tc.id,
				NodeKind:   KindFunction,
				Name:       "foo",
				FilePath:   "test.go",
				IsResolved: tc.isResolved,
			}
			result := tn.ToNodeID()
			if tc.wantReuse {
				if result != tc.id {
					t.Errorf("expected ID reuse, got %q, want %q", result, tc.id)
				}
				return
			}
			if result == tc.id && tc.id != "" {
				t.Errorf("expected ID regeneration, got same ID %q", result)
			}
		})
	}
}

// TestStrictCanonicalIDStructureValidation verifies exact unified structure validation.
func TestStrictCanonicalIDStructureValidation(t *testing.T) {
	argCount := ExactArity(2)
	cases := []struct {
		name              string
		to                ToNode
		wantReuse         bool
		wantEcosys        string
		wantLine          int
		wantCol           int
		wantArgCount      *ArityRange
		wantPosIndexValue int
	}{
		{
			name:      "canonical_with_ecosys_and_argcount",
			to:        ToNode{ID: "UNRS::[function]::[foo]::[]::[-1]::[-1]::[Language:python]::[Ecosys:pypi]::[ArgCount:2]", IsResolved: true, NodeKind: KindFunction, Name: "foo", FilePath: "test.py"},
			wantReuse: true,
		},
		{
			name:      "reject_invalid_line",
			to:        ToNode{ID: "NODE::[function]::[foo]::[]::[x]::[0]::[Language:go]", IsResolved: true, NodeKind: KindFunction, Name: "foo", FilePath: "test.go"},
			wantReuse: false,
		},
		{
			name:      "reject_invalid_col",
			to:        ToNode{ID: "NODE::[function]::[foo]::[]::[0]::[x]::[Language:go]", IsResolved: true, NodeKind: KindFunction, Name: "foo", FilePath: "test.go"},
			wantReuse: false,
		},
		{
			name:      "reject_unbracketed_name",
			to:        ToNode{ID: "NODE::[function]::foo::[]::[0]::[0]::[Language:go]", IsResolved: true, NodeKind: KindFunction, Name: "foo", FilePath: "test.go"},
			wantReuse: false,
		},
		{
			name:      "reject_invalid_extra_segment",
			to:        ToNode{ID: "NODE::[function]::[foo]::[]::[0]::[0]::[Language]", IsResolved: true, NodeKind: KindFunction, Name: "foo", FilePath: "test.go"},
			wantReuse: false,
		},
		{
			name:              "roundtrip_preserves_optional_fields",
			to:                ToNode{NodeKind: KindFunction, Name: "foo", FilePath: "test.py", StartLine: -1, StartCol: -1, Language: LanguagePython, Ecosys: "pypi", PosIndex: -3, ArgCount: &argCount, IsResolved: false},
			wantReuse:         false,
			wantEcosys:        "pypi",
			wantLine:          -1,
			wantCol:           -1,
			wantArgCount:      &argCount,
			wantPosIndexValue: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.to.ToNodeID()
			if tc.wantReuse {
				if got != tc.to.ID {
					t.Fatalf("expected canonical ID reuse, got %q want %q", got, tc.to.ID)
				}
			} else if tc.to.ID != "" && got == tc.to.ID {
				t.Fatalf("expected non-canonical ID regeneration, got same %q", got)
			}

			if tc.wantEcosys == "" && tc.wantArgCount == nil && tc.wantLine == 0 && tc.wantCol == 0 && tc.wantPosIndexValue == 0 {
				return
			}

			parsed := ParseUnifiedNodeID(got)
			if parsed.Ecosys != tc.wantEcosys {
				t.Fatalf("Ecosys = %q, want %q", parsed.Ecosys, tc.wantEcosys)
			}
			if parsed.StartLine != tc.wantLine || parsed.StartCol != tc.wantCol {
				t.Fatalf("position = (%d,%d), want (%d,%d)", parsed.StartLine, parsed.StartCol, tc.wantLine, tc.wantCol)
			}
			if tc.wantArgCount != nil {
				if parsed.ArgCount == nil || parsed.ArgCount.String() != tc.wantArgCount.String() {
					t.Fatalf("ArgCount = %v, want %s", parsed.ArgCount, tc.wantArgCount.String())
				}
			}
			if parsed.PosIndex != tc.wantPosIndexValue {
				t.Fatalf("PosIndex = %d, want %d", parsed.PosIndex, tc.wantPosIndexValue)
			}
		})
	}
}

func TestRescopeToNodeIDPreservesExtensions(t *testing.T) {
	id := ToNode{
		NodeKind: KindMethod, Name: "", Method: "Run", FilePath: "worker.go",
		StartLine: 7, StartCol: 2, PkgName: "pkg", TypeName: "Worker",
		ImportType: ImportTypeModule, Alias: "w", Version: "v1", ScopeID: "old",
		Language: LanguageGo, IsResolved: true,
	}.ToNodeID()

	got := ParseToNode(RescopeToNodeID(id, "new"))
	if got.ID == "" || got.ScopeID != "new" {
		t.Fatalf("rescoping failed: %#v", got)
	}
	if got.Method != "Run" || got.ImportType != ImportTypeModule || got.Alias != "w" || got.Version != "v1" {
		t.Fatalf("ToNode extensions were lost: %#v", got)
	}
}

func TestRescopeToNodeIDRejectsOpaqueID(t *testing.T) {
	if got := RescopeToNodeID("legacy-node", "scope"); got != "" {
		t.Fatalf("opaque ID was res-coped: %q", got)
	}
}

func TestToNodeSymbolNamePrefersMethod(t *testing.T) {
	if got := (ToNode{Name: "Receiver.Run", Method: "Run"}).SymbolName(); got != "Run" {
		t.Fatalf("SymbolName = %q, want Run", got)
	}
	if got := (ToNode{Name: "Run"}).SymbolName(); got != "Run" {
		t.Fatalf("SymbolName fallback = %q, want Run", got)
	}
}
func TestToNodeFromIDPreservesCanonicalState(t *testing.T) {
	cases := []struct {
		name     string
		id       string
		resolved bool
	}{
		{
			name:     "resolved target",
			id:       "NODE::[local]::[value]::[main.go]::[4]::[8]::[Language:go]",
			resolved: true,
		},
		{
			name:     "unresolved target",
			id:       "UNRS::[function]::[helper]::[]::[-1]::[-1]::[Language:go]",
			resolved: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ToNodeFromID(tc.id)
			if got.ID != tc.id {
				t.Fatalf("ID = %q, want %q", got.ID, tc.id)
			}
			if got.IsResolved != tc.resolved {
				t.Fatalf("IsResolved = %v, want %v", got.IsResolved, tc.resolved)
			}
			if got.ToNodeID() != tc.id {
				t.Fatalf("round-trip ID = %q, want %q", got.ToNodeID(), tc.id)
			}
		})
	}
}

func TestToNodeFromIDRejectsOpaqueTarget(t *testing.T) {
	got := ToNodeFromID("legacy:value")
	if got.ID != "" || got.IsResolved {
		t.Fatalf("opaque target was accepted: got=%#v", got)
	}
}

func TestToNodeIDRoundTripsSystemLayer(t *testing.T) {
	original := ToNode{
		NodeKind: KindFunction, Name: "Println", Language: LanguageGo,
		PkgName: "fmt", SystemLayer: SystemLayerStdlib, IsResolved: true,
	}
	parsed := ToNodeFromID(original.ToNodeID())
	if parsed.SystemLayer != SystemLayerStdlib || parsed.PkgName != "fmt" {
		t.Fatalf("system identity = %#v", parsed)
	}

	builtin := ToNode{NodeKind: KindFunction, Name: "len", Language: LanguageGo, SystemLayer: SystemLayerBuiltin, IsResolved: true}
	if got := ToNodeFromID(builtin.ToNodeID()); got.SystemLayer != SystemLayerBuiltin || got.PkgName != "" {
		t.Fatalf("builtin identity = %#v", got)
	}
}

func TestMakeEdgeUsesTargetResolutionState(t *testing.T) {
	cases := []struct {
		name   string
		id     string
		origin string
	}{
		{
			name:   "resolved target",
			id:     "NODE::[local]::[value]::[main.go]::[4]::[8]::[Language:go]",
			origin: OriginASTResolved,
		},
		{
			name:   "unresolved target",
			id:     "UNRS::[function]::[helper]::[]::[-1]::[-1]::[Language:go]",
			origin: OriginASTInferredFallback,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			edge := MakeEdge("source", ToNodeFromID(tc.id), EdgeValueFlow, "main.go", 4)
			if edge.To != tc.id || edge.Origin != tc.origin {
				t.Fatalf("edge = %#v, want target=%q origin=%q", edge, tc.id, tc.origin)
			}
		})
	}
}
