package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonConfigKeysKeepCallSiteOwner checks repeated and subscript reads.
func TestPythonConfigKeysKeepCallSiteOwner(t *testing.T) {
	const source = "import os\ndef first():\n    return os.getenv('TOKEN')\ndef second():\n    return os.getenv('TOKEN')\ndef third():\n    return os.environ['OTHER']\n"
	result, err := NewPythonExtractor().Extract("config_reads.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[int]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			owners[node.StartLine+1] = node.ID
		}
	}
	want := map[int]string{3: "TOKEN", 5: "TOKEN", 7: "OTHER"}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReadsConfig {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if edge.From != owners[edge.Line] || name != want[edge.Line] {
			t.Errorf("line %d owner=%s key=%s", edge.Line, edge.From, name)
		}
		seen[edge.Line]++
	}
	for line := range want {
		if seen[line] != 1 {
			t.Errorf("line %d edges=%d, want 1", line, seen[line])
		}
	}
}

// TestPythonConfigReadInsideLambdaKeepsClosureOwner checks callable ownership.
func TestPythonConfigReadInsideLambdaKeepsClosureOwner(t *testing.T) {
	const source = "import os\ndef make_reader():\n    return lambda: os.getenv('TOKEN')\n"
	result, err := NewPythonExtractor().Extract("config_lambda.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	if closureID == "" {
		t.Fatal("missing lambda closure node")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReadsConfig {
			continue
		}
		if basetypes.ToNodeFromID(edge.To).Name != "TOKEN" {
			continue
		}
		if edge.From != closureID {
			t.Fatalf("config owner=%q, want lambda closure %q", edge.From, closureID)
		}
		return
	}
	t.Fatal("missing TOKEN config read")
}

// TestPythonConfigReadInLambdaDefaultKeepsEvaluatingFunctionOwner checks evaluation scope.
func TestPythonConfigReadInLambdaDefaultKeepsEvaluatingFunctionOwner(t *testing.T) {
	const source = "import os\ndef make_reader():\n    return lambda value=os.getenv('TOKEN'): value\n"
	result, err := NewPythonExtractor().Extract("config_lambda_default.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var functionID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "make_reader" {
			functionID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig && basetypes.ToNodeFromID(edge.To).Name == "TOKEN" {
			if edge.From != functionID {
				t.Fatalf("config default owner=%q, want evaluating function %q", edge.From, functionID)
			}
			return
		}
	}
	t.Fatal("missing TOKEN config read in lambda default")
}

// TestPythonConfigReadInNestedFunctionDefaultKeepsOuterOwner checks definition-time evaluation.
func TestPythonConfigReadInNestedFunctionDefaultKeepsOuterOwner(t *testing.T) {
	const source = "import os\ndef outer():\n    def inner(value=os.getenv('TOKEN')):\n        return value\n    return inner\n"
	result, err := NewPythonExtractor().Extract("config_function_default.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var outerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			outerID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig && basetypes.ToNodeFromID(edge.To).Name == "TOKEN" {
			if edge.From != outerID {
				t.Fatalf("config default owner=%q, want defining function %q", edge.From, outerID)
			}
			return
		}
	}
	t.Fatal("missing TOKEN config read in nested function default")
}

// TestPythonConfigKeysIgnoreTextAndComments checks only executable key reads.
func TestPythonConfigKeysIgnoreTextAndComments(t *testing.T) {
	const source = "import os\nimport fake as other\ndef probe(key):\n    text = \"os.getenv('FAKE')\"\n    # os.getenv('COMMENT')\n    os.getenv(f'{key}')\n    os.getenv()\n    os.environ('NOT_A_SUBSCRIPT')\n    other.getenv('NOT_OS')\n    return os.getenv('REAL')\n"
	result, err := NewPythonExtractor().Extract("config_text.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig {
			keys = append(keys, basetypes.ToNodeFromID(edge.To).Name)
		}
	}
	if len(keys) != 1 || keys[0] != "REAL" {
		t.Errorf("config keys=%v, want [REAL]", keys)
	}
}

// TestPythonConfigModuleAliasChecksImportIdentity checks aliased os reads.
func TestPythonConfigModuleAliasChecksImportIdentity(t *testing.T) {
	const source = "import os as env\ndef load():\n    return env.getenv('TOKEN') or env.environ.get('FALLBACK')\n"
	result, err := NewPythonExtractor().Extract("config_alias.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"TOKEN": false, "FALLBACK": false}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReadsConfig {
			continue
		}
		key := basetypes.ToNodeFromID(edge.To).Name
		if _, ok := want[key]; ok {
			want[key] = true
		}
	}
	for key, seen := range want {
		if !seen {
			t.Errorf("missing config key %s", key)
		}
	}
}

// TestPythonConfigModuleAliasShadowingKeepsUnknownTarget checks local binding priority.
func TestPythonConfigModuleAliasShadowingKeepsUnknownTarget(t *testing.T) {
	const source = "import os as environment\ndef load(environment):\n    return environment.getenv('NOT_OS')\n"
	result, err := NewPythonExtractor().Extract("config_shadow.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig {
			t.Errorf("shadowed module produced config fact: %+v", edge)
		}
	}
}
