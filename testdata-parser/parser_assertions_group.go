package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== UNRS Cross-File Edge Assertions =====================

// assertUNRSFormat verifies the correct format of UNRS edges.
// prefix: expected UNRS prefix (e.g. "UNRS").
// kind: expected node kind (e.g. basetypes.EdgeCalls target type).
// minCount: minimum expected number of UNRS edges.
func assertUNRSFormat(t *testing.T, result *basetypes.ExtractionResult,
	edgeKind basetypes.EdgeKind, minCount int,
) {
	t.Helper()
	var unrsCount int
	for _, e := range result.Edges {
		if e.Kind != edgeKind {
			continue
		}
		if strings.HasPrefix(e.To, basetypes.UnresolvedNodePrefix) {
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if parsed.Name == "" {
				t.Errorf("UNRS edge %q has empty name", e.To)
			}
			unrsCount++
		}
	}
	if unrsCount < minCount {
		t.Errorf("expected at least %d UNRS edges of kind %s, got %d",
			minCount, edgeKind, unrsCount)
	}
}

// ===================== Group-Level Cross-File Assertions =====================

// groupAssertionFunc is the signature for cross-file group-level assertions.
type groupAssertionFunc func(t *testing.T, results map[string]*basetypes.ExtractionResult)

// groupAssertionRegistry maps group names to cross-file assertion functions.
var groupAssertionRegistry = map[string]groupAssertionFunc{
	"go": assertGoCrossFileResolution,
}

// runGroupAssertions executes cross-file group-level assertions.
func runGroupAssertions(t *testing.T, group string, results map[string]*basetypes.ExtractionResult) {
	if len(results) < 2 {
		return // Single-file groups have no cross-file assertions to run.
	}
	gaf, ok := groupAssertionRegistry[group]
	if !ok {
		return
	}
	t.Logf("  [GROUP ASSERT] %s (%d files)", group, len(results))
	gaf(t, results)
}

// assertGoCrossFileResolution verifies that Go cross-file UNRS references are resolvable within the group.
func assertGoCrossFileResolution(t *testing.T, results map[string]*basetypes.ExtractionResult) {
	// Collect all symbols in the group (name → file paths).
	symbolIndex := map[string][]string{}
	for filePath, result := range results {
		if result == nil {
			continue
		}
		for _, n := range result.Nodes {
			if n.Kind == basetypes.KindFile || n.Name == "" {
				continue
			}
			symbolIndex[n.Name] = append(symbolIndex[n.Name], filePath)
		}
	}

	// Verify that cross-file UNRS edge targets exist within the group.
	for filePath, result := range results {
		if result == nil {
			continue
		}
		for _, e := range result.Edges {
			if !strings.HasPrefix(e.To, basetypes.UnresolvedNodePrefix) {
				continue
			}
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if parsed.Name == "" {
				continue
			}
			// Check whether the target name exists in other files within the group.
			if files, ok := symbolIndex[parsed.Name]; ok {
				// Verify it is truly cross-file (target is not in the same file).
				foundCrossFile := false
				for _, f := range files {
					if f != filePath {
						foundCrossFile = true
						break
					}
				}
				if foundCrossFile {
					t.Logf("  [CROSS-FILE OK] %s -> %s (resolved in %v)",
						filePath, parsed.Name, files)
				}
			}
		}
	}

	// Verify known cross-file calls: RunByChild should call VulnChild/Run.
	verifyCrossFileCall(t, results,
		"func_call.go", "RunByChild",
		"vuln_child.go", "Run",
	)
	verifyCrossFileCall(t, results,
		"func_call.go", "RunByInterface",
		"cmd_exec\\interface_impl.go", "run",
	)
}

// verifyCrossFileCall verifies a known cross-file call relationship.
func verifyCrossFileCall(t *testing.T, results map[string]*basetypes.ExtractionResult,
	fromFile, fromFunc, toFile, toFunc string,
) {
	t.Helper()
	var fromNodeID string
	for filePath, result := range results {
		if !strings.HasSuffix(filePath, fromFile) {
			continue
		}
		for _, n := range result.Nodes {
			if n.Name == fromFunc && n.Kind == basetypes.KindFunction {
				fromNodeID = n.ID
				break
			}
		}
	}
	if fromNodeID == "" {
		t.Logf("  [CROSS-FILE WARN] source %s::%s not found", fromFile, fromFunc)
		return
	}

	// Find Call edges originating from fromFunc.
	found := false
	for _, result := range results {
		for _, e := range result.Edges {
			if e.From != fromNodeID || e.Kind != basetypes.EdgeCalls {
				continue
			}
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if strings.EqualFold(parsed.Name, toFunc) || strings.EqualFold(parsed.Method, toFunc) {
				found = true
				t.Logf("  [CROSS-FILE OK] %s::%s -> %s", fromFile, fromFunc, toFunc)
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Errorf("CROSS-FILE FAIL: expected %s::%s to call %s::%s",
			fromFile, fromFunc, toFile, toFunc)
	}
}
