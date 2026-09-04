package langutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func sqlCallTargets(edges []*basetypes.Edge) []string {
	var out []string
	for _, e := range edges {
		if e.Kind == basetypes.EdgeCalls && e.Meta != nil {
			if len(e.Vias) == 1 && e.Vias[0] == SQLCallsiteVia {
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

	funcRanges := BuildFuncRanges(result)
	callerFor := func(line int) string { return FindEnclosingFunc(funcRanges, line) }
	EmitSQLCallsiteEdges(src, callerFor, em)

	targets := sqlCallTargets(result.Edges)
	want := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "get_user_stats", QualName: "sqlfn", Language: "typescript", IsResolved: false}, em.ContextSnapshot())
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

	funcRanges := BuildFuncRanges(result)
	callerFor := func(line int) string { return FindEnclosingFunc(funcRanges, line) }
	EmitSQLCallsiteEdges(src, callerFor, em)

	targets := sqlCallTargets(result.Edges)
	want := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "calc_total", QualName: "sqlfn", Language: "python", IsResolved: false}, em.ContextSnapshot())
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

	funcRanges := BuildFuncRanges(result)
	callerFor := func(line int) string { return FindEnclosingFunc(funcRanges, line) }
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
			funcRanges := BuildFuncRanges(result)
			EmitSQLCallsiteEdges([]byte(tt.source), func(line int) string { return FindEnclosingFunc(funcRanges, line) }, em)
			if len(sqlCallTargets(result.Edges)) == 0 {
				t.Fatalf("missing SQL callsite for %s", tt.name)
			}
		})
	}
}

func TestDetectJSTSTestRunner_Vitest(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"vitest"})
	if got != "vitest" {
		t.Fatalf("expected vitest, got %q", got)
	}
}

func TestDetectJSTSTestRunner_Jest(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"jest"})
	if got != "jest" {
		t.Fatalf("expected jest, got %q", got)
	}
}

func TestDetectJSTSTestRunner_BunTest(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"bun:test"})
	if got != "bun-test" {
		t.Fatalf("expected bun-test, got %q", got)
	}
}

func TestDetectJSTSTestRunner_Playwright(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.spec.ts", nil, []string{"@playwright/test"})
	if got != "playwright" {
		t.Fatalf("expected playwright, got %q", got)
	}
}

func TestDetectJSTSTestRunner_Cypress(t *testing.T) {
	got := DetectJSTSTestRunner("cypress/e2e/app.cy.ts", nil, []string{"cypress"})
	if got != "cypress" {
		t.Fatalf("expected cypress, got %q", got)
	}
}

func TestDetectJSTSTestRunner_NodeTest(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"node:test"})
	if got != "node-test" {
		t.Fatalf("expected node-test, got %q", got)
	}
}

func TestDetectJSTSTestRunner_Mocha(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"mocha"})
	if got != "mocha" {
		t.Fatalf("expected mocha, got %q", got)
	}
}

func TestDetectJSTSTestRunner_MochaTDD_NoImport(t *testing.T) {
	src := []byte("suite('array', function() {\n\ttest('size', function() { })\n})")
	got := DetectJSTSTestRunner("test/arrayTdd.js", src, nil)
	if got != "mocha" {
		t.Fatalf("expected mocha (TDD), got %q", got)
	}
}

func TestDetectJSTSTestRunner_NoSignal(t *testing.T) {
	got := DetectJSTSTestRunner("src/foo.test.ts", nil, nil)
	if got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestDetectJSTSTestRunner_EmptyPath(t *testing.T) {
	if got := DetectJSTSTestRunner("", nil, nil); got != "" {
		t.Fatalf("expected empty for empty path, got %q", got)
	}
}

func TestEmitFabricComponentNodes_Basic(t *testing.T) {
	src := []byte(`import { codegenNativeComponent } from 'react-native';
import type { ViewProps } from 'react-native';

interface NativeProps extends ViewProps {
  onChange?: DirectEventHandler<ChangeEvent>;
}

export default codegenNativeComponent<NativeProps>('RCTMyView');
`)
	result := &basetypes.ExtractionResult{}
	fileID := "MyViewNativeComponent.ts"
	node := &basetypes.Node{
		ID: fileID, Kind: basetypes.KindFile, Name: fileID,
		FilePath: fileID, Language: "typescript",
	}
	result.AddNode(node)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: fileID, FileID: fileID, Language: "typescript", Result: result})
	EmitFabricComponentNodes(src, em)

	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "RCTMyView" {
			found = true
			if n.Meta == nil || n.Meta[basetypes.MetaFabricComponent] != "RCTMyView" {
				t.Fatal("expected fabric_component meta")
			}
			events, ok := n.Meta[basetypes.MetaFabricEvents].([]string)
			if !ok || len(events) != 1 || events[0] != "onChange" {
				t.Fatalf("expected [onChange] fabric events, got %v", n.Meta[basetypes.MetaFabricEvents])
			}
			break
		}
	}
	if !found {
		t.Fatal("expected fabric component node 'RCTMyView'")
	}
}

func TestEmitFabricComponentNodes_NoMatch(t *testing.T) {
	src := []byte(`const x = 42;`)
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "test.ts", FileID: "test.ts", Language: "typescript", Result: result})
	EmitFabricComponentNodes(src, em)

	for _, n := range result.Nodes {
		if n.Meta != nil && n.Meta[basetypes.MetaFabricComponent] != nil {
			t.Fatal("expected no fabric component")
		}
	}
}
