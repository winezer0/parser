package frameworks

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/references"
	"github.com/winezer0/parser/tsemitter"
)

func sqlCallTargets(edges []*basetypes.Edge) []string {
	var out []string
	for _, e := range edges {
		if e.Kind == basetypes.EdgeCalls && e.Meta != nil {
			if len(e.Vias) == 1 && e.Vias[0] == basetypes.ViaSQLCallsite {
				out = append(out, e.To)
			}
		}
	}
	return out
}

func hasTarget(targets []string, want string) bool {
	for _, t := range targets {
		if t == want {
			return true
		}
	}
	return false
}

func TestSQLCallsite_SupabaseRPC(t *testing.T) {
	src := []byte(`export async function load() {
  const { data } = await supabase.rpc('get_user_stats', { uid: 1 });
  return data;
}`)
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "load.ts", FileID: "load.ts", Language: "typescript", Result: result})
	nodeAuto37 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: "load", StartLine: 1, StartCol: 0, EndLine: 4, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto37)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto37.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: 1}))

	funcRanges := references.BuildFuncRanges(result)
	callerFor := func(line int) string { return references.FindEnclosingFunc(funcRanges, line) }
	EmitSQLCallsiteEdges(src, callerFor, em)

	targets := sqlCallTargets(result.Edges)
	want := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "get_user_stats", QualName: "sqlfn", Language: "typescript", IsResolved: false})
	if !hasTarget(targets, want) {
		t.Errorf("supabase.rpc call not captured: got %v, want %s", targets, want)
	}
}

func TestSQLCallsite_SQLAlchemyFunc(t *testing.T) {
	src := []byte(`def report(db):
    db.execute(select(func.calc_total(Order.id)))
`)
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "report.py", FileID: "report.py", Language: "python", Result: result})
	nodeAuto56 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: "report", StartLine: 1, StartCol: 0, EndLine: 2, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto56)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto56.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: 1}))

	funcRanges := references.BuildFuncRanges(result)
	callerFor := func(line int) string { return references.FindEnclosingFunc(funcRanges, line) }
	EmitSQLCallsiteEdges(src, callerFor, em)

	targets := sqlCallTargets(result.Edges)
	want := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "calc_total", QualName: "sqlfn", Language: "python", IsResolved: false})
	if !hasTarget(targets, want) {
		t.Errorf("SQLAlchemy func.calc_total not captured: got %v, want %s", targets, want)
	}
}

func TestSQLCallsite_NoMatch(t *testing.T) {
	src := []byte(`function hello() {
    const x = 1 + 2;
}`)
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "hello.js", FileID: "hello.js", Language: "javascript", Result: result})
	nodeAuto75 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: "hello", StartLine: 1, StartCol: 0, EndLine: 3, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto75)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto75.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: 1}))

	funcRanges := references.BuildFuncRanges(result)
	callerFor := func(line int) string { return references.FindEnclosingFunc(funcRanges, line) }
	EmitSQLCallsiteEdges(src, callerFor, em)

	targets := sqlCallTargets(result.Edges)
	if len(targets) != 0 {
		t.Errorf("expected no SQL callsites, got %v", targets)
	}
}

func TestSQLCallsite_FrameworkLanguagePatterns(t *testing.T) {
	tests := []struct {
		language string
		file     string
		source   string
		name     string
	}{
		{language: "java", file: "Repo.java", source: `class Repo { void load() { jdbc.prepareStatement("SELECT id FROM users"); } }`, name: "prepareStatement"},
		{language: "csharp", file: "Repo.cs", source: `class Repo { void Load() { db.Users.FromSqlRaw("SELECT * FROM users"); } }`, name: "FromSqlRaw"},
		{language: "php", file: "Repo.php", source: `<?php function load() { DB::select("SELECT id FROM users"); }`, name: "DB::select"},
		{language: "rust", file: "repo.rs", source: `fn load() { sqlx::query!("SELECT id FROM users"); }`, name: "query"},
	}
	for _, tt := range tests {
		t.Run(tt.language, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: tt.file, FileID: tt.file, Language: tt.language, Result: result})
			fn := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: "load", StartLine: 1, EndLine: 2})
			em.Result.AddNode(fn)
			funcRanges := references.BuildFuncRanges(result)
			EmitSQLCallsiteEdges([]byte(tt.source), func(line int) string { return references.FindEnclosingFunc(funcRanges, line) }, em)
			if len(sqlCallTargets(result.Edges)) == 0 {
				t.Fatalf("missing SQL callsite for %s", tt.name)
			}
		})
	}
}
