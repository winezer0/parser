package testparser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgevalidation"
)

type jsonNode struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	Name      string         `json:"name"`
	StartLine int            `json:"startLine"`
	EndLine   int            `json:"endLine"`
	Meta      map[string]any `json:"meta,omitempty"`
}

type jsonEdge struct {
	From               string                       `json:"from"`
	To                 string                       `json:"to"`
	Kind               string                       `json:"kind"`
	ModuleClass        basetypes.ModuleClass        `json:"target_module_class,omitempty"`
	ResolutionState    basetypes.ResolutionState    `json:"resolution_state,omitempty"`
	ResolutionEvidence basetypes.ResolutionEvidence `json:"resolution_evidence,omitempty"`
	Origin             string                       `json:"origin,omitempty"`
	Alias              string                       `json:"alias,omitempty"`
	ArgCount           *basetypes.ArityRange        `json:"arg_count,omitempty"`
	Line               int                          `json:"line"`
	Meta               map[string]any               `json:"meta,omitempty"`
}

type jsonFileResult struct {
	File  string     `json:"file"`
	Lang  string     `json:"lang"`
	Nodes []jsonNode `json:"nodes"`
	Edges []jsonEdge `json:"edges"`
	Error string     `json:"error,omitempty"`
}

type jsonReport struct {
	Language string           `json:"language"`
	Files    []jsonFileResult `json:"files"`
	Pass     bool             `json:"pass"`
}

var vulnDemoRoot = locateVulnDemoRoot()

// locateVulnDemoRoot finds the shared fixture project from either the main parser checkout or a worktree.
func locateVulnDemoRoot() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot locate parser fixture root")
	}
	for current := filepath.Dir(filename); ; current = filepath.Dir(current) {
		candidate := filepath.Join(current, "vulndemo")
		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return filepath.Clean(candidate)
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
	}
	panic("cannot locate parser fixture root")
}

func parserFixtureRoot(fixtureRoot, relDir string) string {
	if fixtureRoot == "fulldemo" {
		return filepath.Join(vulnDemoRoot, "others", "parser-fulldemo", relDir)
	}
	return filepath.Join(vulnDemoRoot, "easy", parserEasyLanguage(relDir))
}

func parserEasyLanguage(name string) string {
	switch name {
	case "c_lang":
		return "c"
	case "csharp":
		return "cs"
	case "javascript":
		return "js"
	case "typescript":
		return "ts"
	default:
		return name
	}
}

func walkTestdata(t *testing.T, relDir string) {
	reg := newTestRegistry(t)

	// Auto-select the shared fixture area: full demos use others/parser-fulldemo; language demos use easy/<language>.
	subDir := "basedemo"
	if strings.Contains(strings.ToLower(relDir), "fulldemo") {
		subDir = "fulldemo"
	}
	root := parserFixtureRoot(subDir, relDir)
	info, err := os.Stat(root)
	if err != nil {
		t.Fatalf("fixture dir %s: %v", relDir, err)
	}
	if !info.IsDir() {
		t.Fatalf("%s is not a directory", root)
	}

	report := jsonReport{Language: relDir}
	allResults := map[string]*basetypes.ExtractionResult{}

	if err := filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if fi.IsDir() {
			return nil
		}
		src, rerr := os.ReadFile(path)
		if rerr != nil {
			t.Logf("  [SKIP] read error: %v", rerr)
			return nil
		}
		lang, ok := reg.DetectLanguageContent(path, src)
		if !ok {
			t.Logf("  [SKIP] %s: unknown language", relPath(root, path))
			return nil
		}
		extractor, ok := reg.GetByLanguage(lang)
		if !ok {
			t.Logf("  [SKIP] %s: no extractor", relPath(root, path))
			return nil
		}
		result, xerr := extractor.Extract(path, src, nil)
		fr := jsonFileResult{
			File: relPath(root, path),
			Lang: lang,
		}
		if xerr != nil {
			fr.Error = xerr.Error()
		} else if result != nil {
			assertFixtureContract(t, relPath(root, path), result)
			assertPhysicalPathSeparators(t, result, relPath(root, path))
			assertEdgeSemanticContracts(t, result, relPath(root, path))
			assertClosureAndAccessSemantics(t, result, relPath(root, path))
			assertGenericConstraintSemantics(t, result, relPath(root, path))
			assertUnifiedEdgeEndpoints(t, result, relPath(root, path))
			assertNoDuplicateEdges(t, result, relPath(root, path))
			assertNoEmptyUnresolvedKinds(t, result, relPath(root, path))
			assertResolverOwnership(t, result, relPath(root, path))
			assertImportSourceSemantics(t, result, relPath(root, path))
			for _, n := range result.Nodes {
				fr.Nodes = append(fr.Nodes, jsonNode{
					ID:        n.ID,
					Kind:      string(n.Kind),
					Name:      n.Name,
					StartLine: n.StartLine,
					EndLine:   n.EndLine,
					Meta:      n.Meta,
				})
			}
			for _, e := range result.Edges {
				fr.Edges = append(fr.Edges, jsonEdge{
					From:               e.From,
					To:                 e.To,
					Kind:               string(e.Kind),
					ModuleClass:        e.TargetModuleClass,
					ResolutionState:    e.ResolutionState,
					ResolutionEvidence: e.ResolutionEvidence,
					Origin:             e.Origin,
					Alias:              e.Alias,
					ArgCount:           e.ArgCount,
					Line:               e.Line,
					Meta:               e.Meta,
				})
			}
			if issue := checkParseResult(result); issue != "" && !(lang == "rust" && filepath.Base(path) == "mod.rs") {
				fr.Error = issue
			}
			// Precise semantic assertions: verify node attributes, edge types, metadata, etc.
			runAssertions(t, relDir, relPath(root, path), result)
			allResults[relPath(root, path)] = result
		}
		report.Files = append(report.Files, fr)
		return nil
	}); err != nil {
		t.Fatalf("walk fixture %s: %v", root, err)
	}

	// Cross-file assertions: verify UNRS references can be resolved within the group.
	runGroupAssertions(t, relDir, allResults)

	if len(report.Files) == 0 {
		t.Fatal("no files parsed")
	}

	report.Pass = true
	for _, f := range report.Files {
		if f.Error != "" {
			report.Pass = false
			break
		}
	}

	// Write JSON to file.
	jsonDir := t.TempDir()
	if err := os.MkdirAll(jsonDir, 0755); err != nil {
		t.Fatalf("create JSON output directory: %v", err)
	}
	jsonPath := filepath.Join(jsonDir, relDir+".json")
	jdata, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatalf("marshal JSON report: %v", err)
	}
	if err := os.WriteFile(jsonPath, jdata, 0644); err != nil {
		t.Fatalf("write JSON report: %v", err)
	}

	// Print summary.
	t.Logf("=== %s (%d files) JSON: %s ===", relDir, len(report.Files), jsonPath)
	var failed int
	for _, f := range report.Files {
		if f.Error != "" {
			failed++
			kinds := nodeKindSummary2(f.Nodes)
			t.Logf("  [FAIL] %-30s nodes=%-3d edges=%-3d [%s] err=%s", f.File, len(f.Nodes), len(f.Edges), kinds, f.Error)
		} else {
			kinds := nodeKindSummary2(f.Nodes)
			t.Logf("  [ OK ] %-30s nodes=%-3d edges=%-3d [%s]", f.File, len(f.Nodes), len(f.Edges), kinds)
		}
	}
	if failed > 0 {
		t.Fatalf("%d/%d files failed", failed, len(report.Files))
	}
}

func assertEdgeSemanticContracts(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	nodeKinds := make(map[string]basetypes.NodeKind, len(result.Nodes))
	for _, node := range result.Nodes {
		if node != nil {
			nodeKinds[node.ID] = node.Kind
		}
	}
	for _, kind := range edgevalidation.UncontractedKinds(result.Edges) {
		t.Errorf("%s: edge kind %q has no semantic contract", file, kind)
	}
	for _, edge := range result.Edges {
		if err := edgevalidation.Validate(edge); err != nil {
			t.Errorf("%s: invalid edge semantic contract: %v", file, err)
		}
		if edge == nil {
			continue
		}
		for label, endpoint := range map[string]string{"from": edge.From, "to": edge.To} {
			if basetypes.IsUnresolvedTarget(endpoint) {
				continue
			}
			parsed := basetypes.ToNodeFromID(endpoint)
			if actual, ok := nodeKinds[endpoint]; ok && actual != parsed.NodeKind {
				t.Errorf("%s: %s endpoint kind mismatch: node=%q parsed=%q id=%q", file, label, actual, parsed.NodeKind, endpoint)
			}
		}
	}
}

func assertClosureAndAccessSemantics(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	closures := make(map[string]bool)
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindClosure {
			continue
		}
		closures[node.ID] = true
		if node.Meta == nil || node.Meta[basetypes.MetaIsClosure] != true {
			t.Errorf("%s: closure %q is missing is_closure metadata", file, node.Name)
		}
	}
	memberOf := make(map[string]bool)
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.Kind == basetypes.EdgeMemberOf && closures[edge.From] {
			memberOf[edge.From] = true
			target := basetypes.ToNodeFromID(edge.To)
			if target.NodeKind != basetypes.KindFunction && target.NodeKind != basetypes.KindMethod && target.NodeKind != basetypes.KindType && target.NodeKind != basetypes.KindInterface {
				t.Errorf("%s: closure member_of target kind %q is invalid", file, target.NodeKind)
			}
		}
		if edge.Kind == basetypes.EdgeCaptures && !closures[edge.From] {
			t.Errorf("%s: captures edge source %q is not a closure", file, edge.From)
		}
		if edge.Kind == basetypes.EdgeCaptures {
			target := basetypes.ToNodeFromID(edge.To)
			if target.NodeKind != basetypes.KindLocal && target.NodeKind != basetypes.KindVariable && target.NodeKind != basetypes.KindField && target.NodeKind != basetypes.KindParam {
				t.Errorf("%s: closure captures target kind %q is invalid", file, target.NodeKind)
			}
		}
		if (edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites) && edge.From != "" {
			from := basetypes.ToNodeFromID(edge.From)
			if from.NodeKind != basetypes.KindFunction && from.NodeKind != basetypes.KindMethod && from.NodeKind != basetypes.KindClosure {
				t.Errorf("%s: %s source kind %q is not callable", file, edge.Kind, from.NodeKind)
			}
		}
	}
	for closureID := range closures {
		if !memberOf[closureID] {
			t.Errorf("%s: closure %q is missing member_of edge", file, closureID)
		}
	}
}

func assertGenericConstraintSemantics(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindGenericParam {
			continue
		}
		bound, _ := node.Meta[basetypes.MetaBound].(string)
		found := false
		for _, edge := range result.Edges {
			if edge == nil || edge.Kind != basetypes.EdgeTypedAs || edge.From != node.ID {
				continue
			}
			found = true
			target := basetypes.ToNodeFromID(edge.To)
			if target.NodeKind != basetypes.KindType && target.NodeKind != basetypes.KindInterface && target.NodeKind != basetypes.KindGenericParam {
				t.Errorf("%s: generic parameter %q typed_as target kind %q is invalid", file, node.Name, target.NodeKind)
			}
		}
		// Unbounded parameters (for example TypeScript's `T`) are valid and
		// intentionally do not emit a typed_as edge.
		if !found && strings.TrimSpace(bound) != "" {
			t.Errorf("%s: generic parameter %q has no typed_as constraint edge", file, node.Name)
		}
	}
}

func assertPhysicalPathSeparators(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	check := func(label, value string) {
		if strings.Contains(value, "\\") {
			t.Errorf("%s: %s contains backslash: %q", file, label, value)
		}
	}
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		check("node file path", node.FilePath)
		check("node ID file path", basetypes.ToNodeFromID(node.ID).FilePath)
	}
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		check("edge source file", edge.SourceFile)
		check("edge from file path", basetypes.ToNodeFromID(edge.From).FilePath)
		check("edge to file path", basetypes.ToNodeFromID(edge.To).FilePath)
	}
}

func relPath(root, full string) string {
	r, _ := filepath.Rel(root, full)
	return normalizeFixturePath(r)
}

func nodeKindSummary2(nodes []jsonNode) string {
	m := map[string]int{}
	for _, n := range nodes {
		m[n.Kind]++
	}
	var parts []string
	for k := range m {
		parts = append(parts, k)
	}
	return strings.Join(parts, " ")
}

func assertUnifiedEdgeEndpoints(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if !isUnifiedEndpoint(edge.From) {
			t.Fatalf("%s: edge %s has non-unified from endpoint %q", file, edge.Kind, edge.From)
		}
		if hasNestedUnresolvedEndpoint(edge.From) {
			t.Fatalf("%s: edge %s has nested unresolved from endpoint %q", file, edge.Kind, edge.From)
		}
		if !isUnifiedEndpoint(edge.To) {
			t.Fatalf("%s: edge %s has non-unified to endpoint %q", file, edge.Kind, edge.To)
		}
		if hasNestedUnresolvedEndpoint(edge.To) {
			t.Fatalf("%s: edge %s has nested unresolved to endpoint %q", file, edge.Kind, edge.To)
		}
	}
}

func isUnifiedEndpoint(id string) bool {
	return strings.HasPrefix(id, basetypes.ResolvedNodePrefix) ||
		strings.HasPrefix(id, basetypes.UnresolvedNodePrefix)
}

func hasNestedUnresolvedEndpoint(id string) bool {
	return strings.Count(id, basetypes.UnresolvedNodePrefix) > 1
}

func assertNoEmptyUnresolvedKinds(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		assertEndpointKindNotEmpty(t, file, edge.Kind, edge.From)
		assertEndpointKindNotEmpty(t, file, edge.Kind, edge.To)
	}
}

func assertEndpointKindNotEmpty(t *testing.T, file string, kind basetypes.EdgeKind, id string) {
	t.Helper()
	if !isUnifiedEndpoint(id) {
		return
	}
	tn := basetypes.ToNodeFromID(id)
	if tn.NodeKind == "" {
		t.Fatalf("%s: edge %s has empty endpoint kind %q", file, kind, id)
	}
}

func assertResolverOwnership(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || !edgeHasResolverOwnedEndpoint(edge) {
			continue
		}
		if edge.Meta == nil {
			t.Fatalf("%s: unresolved edge %s missing resolver meta", file, edge.Kind)
		}
		if edge.Meta[basetypes.MetaResolverReason] == nil {
			t.Fatalf("%s: unresolved edge %s missing resolver reason", file, edge.Kind)
		}
	}
}

func edgeHasResolverOwnedEndpoint(edge *basetypes.Edge) bool {
	return endpointIsResolverOwned(edge.From) || endpointIsResolverOwned(edge.To)
}

func endpointIsResolverOwned(id string) bool {
	if !basetypes.IsUnresolvedTarget(id) {
		return false
	}
	switch basetypes.ToNodeFromID(id).NodeKind {
	case basetypes.KindFunction, basetypes.KindMethod, basetypes.KindType,
		basetypes.KindInterface, basetypes.KindField, basetypes.KindImport:
		return true
	}
	return false
}

func assertNoDuplicateEdges(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		key := basetypes.StableEdgeSignature(edge)
		if seen[key] {
			t.Fatalf("%s: duplicate edge %s from %q to %q at line %d", file, edge.Kind, edge.From, edge.To, edge.Line)
		}
		seen[key] = true
	}
}

func assertImportSourceSemantics(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeImports {
			continue
		}
		if edge.ResolutionState == basetypes.ResolutionUnspecified || edge.ResolutionEvidence&basetypes.EvidenceExplicitImport == 0 {
			t.Fatalf("%s: import edge missing structured classification: %#v", file, edge)
		}
		if edge.Origin == "" {
			t.Fatalf("%s: import edge missing origin: from=%q to=%q", file, edge.From, edge.To)
		}
	}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindImport || node.Meta == nil {
			continue
		}
		if node.ResolutionState == basetypes.ResolutionUnspecified {
			t.Fatalf("%s: import node %q missing structured classification", file, node.Name)
		}
	}
}

func checkParseResult(result *basetypes.ExtractionResult) string {
	if result == nil {
		return "nil result"
	}
	if len(result.Nodes) == 0 {
		return "no nodes"
	}
	hasSymbol := false
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindFile {
			hasSymbol = true
			break
		}
	}
	if !hasSymbol && len(result.Edges) == 0 {
		return "only file node (no symbols extracted, no edges)"
	}
	return ""
}
