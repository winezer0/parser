package basetypes

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// frozenNormalizeEdge preserves the complete implementation before H20's decode reuse.
func frozenNormalizeEdge(e *Edge) {
	if e == nil {
		return
	}
	if target := ToNodeFromID(e.To); target.NodeKind != "" {
		e.To = target.ToNodeID()
	}
	e.Vias = NormalizeVias(e.Vias)
	if e.Meta != nil && len(e.Meta) == 0 {
		e.Meta = nil
	}
	if e.Origin == "" {
		e.Origin = OriginForEdgeEvidence(e.Kind, 0)
	}
	if e.Origin == OriginASTInferredFallback && IsResolvedTarget(e.To) {
		e.Origin = OriginASTInferred
	}
	if e.Origin == OriginASTInferredFallback || e.Origin == OriginSpeculative {
		if e.Meta == nil {
			e.Meta = make(map[string]any)
		}
		if _, exists := e.Meta[MetaResolverReason]; !exists {
			if e.Origin == OriginSpeculative {
				e.Meta[MetaResolverReason] = ResolverReasonCrossFileOrDynamic
			} else {
				e.Meta[MetaResolverReason] = ResolverReasonUnresolvedTarget
			}
		}
	}
}

// normalizeEndpointCases covers validated identities and raw strings that must stay untouched.
func normalizeEndpointCases() []struct{ name, id string } {
	resolved := ToNode{NodeKind: KindFunction, Name: "Run", FilePath: "main.go",
		StartLine: 3, StartCol: 2, Language: LanguageGo, ScopeID: "workspace/repo/project", IsResolved: true}
	unresolved := resolved
	unresolved.IsResolved = false
	extended := ToNode{NodeKind: KindMethod, Method: "Run", FilePath: "pkg/worker.go",
		StartLine: 7, StartCol: 2, TypeName: "Worker", PkgName: "pkg", QualName: "pkg.Worker.Run",
		ImportType: ImportTypeModule, Alias: "w", Version: "v1", ScopeID: "workspace/repo/project",
		Language: LanguageGo, Ecosys: "go", PosIndex: 2, IsResolved: true}
	escaped := resolved
	escaped.Name, escaped.FilePath = "Run::[nested]\\name%", "dir/escaped::[file].go"
	emptyKind := resolved
	emptyKind.NodeKind = ""
	emptyKindUnresolved := emptyKind
	emptyKindUnresolved.IsResolved = false
	arbitraryKind := resolved
	arbitraryKind.NodeKind = NodeKind("function[]%")
	extendedUnresolved := extended
	extendedUnresolved.IsResolved = false
	return []struct{ name, id string }{
		{"resolved", resolved.ToNodeID()}, {"unresolved", unresolved.ToNodeID()},
		{"extensions", extended.ToNodeID()}, {"escaped", escaped.ToNodeID()},
		{"resolved empty kind", emptyKind.ToNodeID()},
		{"unresolved empty kind", emptyKindUnresolved.ToNodeID()},
		{"arbitrary escaped kind", arbitraryKind.ToNodeID()},
		{"unresolved extensions", extendedUnresolved.ToNodeID()},
		{"empty", ""}, {"opaque", "legacy-target"}, {"prefix only", ResolvedNodePrefix},
		{"malformed resolved", "NODE::[function]::[Run]::[main.go]::[x]::[2]"},
		{"malformed unresolved", "UNRS::[function]::[Run]::[]::[-1]::[x]"},
		{"unbalanced", resolved.ToNodeID() + "::[broken"},
		{"unknown extension", resolved.ToNodeID() + "::[Unknown:value]"},
		{"invalid escape", strings.Replace(resolved.ToNodeID(), "Run", "Run%zz", 1)},
		{"noncanonical zero", strings.Replace(resolved.ToNodeID(), "[3]", "[03]", 1)},
		{"signed zero", strings.Replace(resolved.ToNodeID(), "[2]", "[+2]", 1)},
		{"duplicate extension", resolved.ToNodeID() + "::[Language:go]"},
		{"explicit empty extension", resolved.ToNodeID() + "::[Alias:]"},
		{"noncanonical percent", strings.Replace(escaped.ToNodeID(), "%5B", "%5b", 1)},
		{"leading whitespace", " " + resolved.ToNodeID()},
		{"trailing whitespace", resolved.ToNodeID() + " "},
		{"wrong prefix", strings.Replace(resolved.ToNodeID(), ResolvedNodePrefix, "node::", 1)},
		{"short legacy", "NODE::Run"}, {"invalid utf8", string([]byte{0xff, 0xfe})},
	}
}

// cloneNormalizeMeta detaches the isolated test values without using normalization itself.
func cloneNormalizeMeta(value any) any {
	switch value := value.(type) {
	case map[string]any:
		copy := make(map[string]any, len(value))
		for key, item := range value {
			copy[key] = cloneNormalizeMeta(item)
		}
		return copy
	case []any:
		copy := make([]any, len(value))
		for i, item := range value {
			copy[i] = cloneNormalizeMeta(item)
		}
		return copy
	default:
		return value
	}
}

// cloneNormalizeInput creates independent inputs while preserving nil-versus-empty containers.
func cloneNormalizeInput(raw *Edge) *Edge {
	if raw == nil {
		return nil
	}
	copy := *raw
	if raw.Meta != nil {
		copy.Meta = cloneNormalizeMeta(raw.Meta).(map[string]any)
	}
	if raw.Vias != nil {
		copy.Vias = append(make([]string, 0, len(raw.Vias)), raw.Vias...)
	}
	if raw.ArgCount != nil {
		arity := *raw.ArgCount
		if arity.Max != nil {
			maximum := *arity.Max
			arity.Max = &maximum
		}
		copy.ArgCount = &arity
	}
	return &copy
}

// assertNormalizeEdgeParity compares complete edges and the original metadata aliases.
func assertNormalizeEdgeParity(t testing.TB, raw *Edge) {
	t.Helper()
	want, got := cloneNormalizeInput(raw), cloneNormalizeInput(raw)
	var wantAlias, gotAlias map[string]any
	if raw != nil {
		wantAlias, gotAlias = want.Meta, got.Meta
	}
	frozenNormalizeEdge(want)
	if want != nil {
		if target := ToNodeFromID(want.To); target.ID != "" && !target.IsResolved {
			want.UnresolvedTarget = target.Clone()
		}
	}
	got.NormalizeEdge()
	if !reflect.DeepEqual(want, got) || !reflect.DeepEqual(wantAlias, gotAlias) {
		t.Fatalf("normalization differs: raw=%#v\ngot=%#v\nwant=%#v\ngot alias=%#v want alias=%#v", raw, got, want, gotAlias, wantAlias)
	}
	if got == nil {
		return
	}
	// The existing operation is idempotent and retains the same metadata alias policy.
	frozenNormalizeEdge(want)
	got.NormalizeEdge()
	if !reflect.DeepEqual(want, got) || !reflect.DeepEqual(wantAlias, gotAlias) {
		t.Fatalf("second normalization differs: got=%#v want=%#v", got, want)
	}
}

// fullNormalizeEdge supplies unrelated fields so the differential oracle catches accidental writes.
func fullNormalizeEdge(target, origin string, meta map[string]any) *Edge {
	arity := ExactArity(2)
	return &Edge{From: "caller", To: target, Kind: EdgeCalls, TargetModuleClass: ModuleLocalProject,
		ResolutionState: ResolutionResolved, TargetRelation: RelationSameProject,
		ResolutionEvidence: EvidenceLexicalScope, CallBoundaryKind: CallBoundaryRPC,
		SourceFile: "caller.go", Line: 17, SourceCol: 4, ArgCount: &arity,
		Origin: origin, CrossRepo: true, Vias: []string{" z ", "a", "", "a"}, Alias: "target-alias", Meta: meta}
}

// TestNormalizeEdgeDecodeReuseEquivalence checks full-value parity over endpoint and evidence states.
func TestNormalizeEdgeDecodeReuseEquivalence(t *testing.T) {
	assertNormalizeEdgeParity(t, nil)
	metadata := []map[string]any{nil, {}, {MetaSemanticSource: "go-types"},
		{MetaResolverReason: "existing"}, {MetaResolverReason: nil},
		{MetaResolverReason: ""}, {MetaResolverReason: 42},
		{"nested": map[string]any{"values": []any{"retained", 7}}}}
	origins := []string{"", OriginASTResolved, OriginTextMatched, OriginASTInferredFallback, OriginSpeculative}
	for _, endpoint := range normalizeEndpointCases() {
		t.Run(endpoint.name, func(t *testing.T) {
			if endpoint.name == "invalid escape" && ToNodeFromID(endpoint.id).ID != "" {
				t.Fatalf("invalid-escape fixture was accepted: %q", endpoint.id)
			}
			for _, origin := range origins {
				for _, meta := range metadata {
					assertNormalizeEdgeParity(t, fullNormalizeEdge(endpoint.id, origin, meta))
				}
			}
		})
	}
}

// TestNormalizeEdgeDecodeReuseAliasing keeps mutation of nonempty metadata visible to its owner.
func TestNormalizeEdgeDecodeReuseAliasing(t *testing.T) {
	for _, origin := range []string{OriginASTInferredFallback, OriginSpeculative} {
		t.Run(origin, func(t *testing.T) {
			meta := map[string]any{"nested": map[string]any{"value": "before"}}
			vias := []string{" b ", "a", "a", ""}
			edge := fullNormalizeEdge("opaque-target", origin, meta)
			edge.Vias = vias
			edge.NormalizeEdge()
			if meta[MetaResolverReason] != edge.Meta[MetaResolverReason] || meta[MetaResolverReason] == nil {
				t.Fatalf("normalization detached or omitted reason: owner=%#v edge=%#v", meta, edge.Meta)
			}
			edge.Meta["after"] = "visible"
			if meta["after"] != "visible" {
				t.Fatal("normalization replaced the nonempty metadata map")
			}
			edge.Meta["nested"].(map[string]any)["value"] = "changed"
			if meta["nested"].(map[string]any)["value"] != "changed" {
				t.Fatal("normalization detached nested metadata")
			}
			if !reflect.DeepEqual(vias, []string{" b ", "a", "a", ""}) {
				t.Fatalf("normalization mutated input vias: %#v", vias)
			}
			edge.Vias[0] = "changed"
			if vias[0] != " b " {
				t.Fatal("normalized vias share input storage")
			}
		})
	}
}

// TestNormalizeEdgeEmptyKindFallback keeps resolved-state handling outside the NodeKind guard.
func TestNormalizeEdgeEmptyKindFallback(t *testing.T) {
	id := (ToNode{Name: "UnknownKind", FilePath: "main.go", IsResolved: true}).ToNodeID()
	parsed := ToNodeFromID(id)
	if parsed.ID == "" || !parsed.IsResolved || parsed.NodeKind != "" {
		t.Fatalf("empty-kind fixture does not cover the guard boundary: %#v", parsed)
	}
	edge := fullNormalizeEdge(id, OriginASTInferredFallback, nil)
	edge.NormalizeEdge()
	if edge.To != id || edge.Origin != OriginASTInferred || edge.Meta != nil {
		t.Fatalf("empty-kind resolved target changed: %#v", edge)
	}
}

// TestNormalizeEdgeDecodeReuseRandomized checks combinations beyond the explicit endpoint table.
func TestNormalizeEdgeDecodeReuseRandomized(t *testing.T) {
	random := rand.New(rand.NewPCG(61, 127))
	origins := []string{"", OriginASTInferredFallback, OriginSpeculative, OriginLSPResolved}
	kinds := []EdgeKind{EdgeCalls, EdgeMemberOf, EdgeValueFlow, EdgeReturnsTo}
	for i := range 256 {
		arity := ExactArity(random.IntN(8))
		target := ToNode{NodeKind: KindFunction, Name: fmt.Sprintf("Call[%d]::%d", i, random.IntN(9)),
			FilePath: fmt.Sprintf("pkg%d/file.go", random.IntN(7)), StartLine: random.IntN(200),
			StartCol: random.IntN(30), ScopeID: "scope", Language: LanguageGo,
			ArgCount: &arity, IsResolved: random.IntN(2) == 0}.ToNodeID()
		if i%7 == 0 {
			target += "::[broken"
		}
		edge := fullNormalizeEdge(target, origins[random.IntN(len(origins))], map[string]any{"ordinal": i})
		edge.Kind = kinds[random.IntN(len(kinds))]
		if i%3 == 0 {
			edge.Meta[MetaResolverReason] = nil
		}
		assertNormalizeEdgeParity(t, edge)
	}
}

// FuzzNormalizeEdgeDecodeReuse compares the complete old operation for arbitrary raw endpoints.
func FuzzNormalizeEdgeDecodeReuse(f *testing.F) {
	for i, endpoint := range normalizeEndpointCases() {
		f.Add(endpoint.id, " vias ", uint8(i))
	}
	f.Fuzz(func(t *testing.T, target, via string, mode uint8) {
		origins := []string{"", OriginASTInferredFallback, OriginSpeculative, OriginASTResolved}
		edge := fullNormalizeEdge(target, origins[int(mode)%len(origins)], nil)
		edge.Vias = []string{via, " stable ", via, ""}
		if mode%2 == 0 {
			edge.Meta = map[string]any{MetaResolverReason: nil, "nested": []any{target, int(mode)}}
		}
		assertNormalizeEdgeParity(t, edge)
	})
}

// BenchmarkNormalizeEdgeDecodeReuse resets the identical raw edge before every complete operation.
func BenchmarkNormalizeEdgeDecodeReuse(b *testing.B) {
	for _, endpoint := range normalizeEndpointCases() {
		if endpoint.name != "resolved" && endpoint.name != "unresolved" && endpoint.name != "extensions" &&
			endpoint.name != "resolved empty kind" && endpoint.name != "malformed resolved" {
			continue
		}
		for _, implementation := range []struct {
			name string
			run  func(*Edge)
		}{{"old", frozenNormalizeEdge}, {"reuse", (*Edge).NormalizeEdge}} {
			b.Run(endpoint.name+"/"+implementation.name, func(b *testing.B) {
				raw := *fullNormalizeEdge(endpoint.id, OriginASTInferredFallback, nil)
				var edge Edge
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					edge = raw
					implementation.run(&edge)
				}
				runtime.KeepAlive(edge)
			})
		}
	}
}
