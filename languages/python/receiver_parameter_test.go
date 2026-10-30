package python

import (
	"fmt"
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonReceiverParameterRoles distinguishes parameter spelling from method binding.
func TestPythonReceiverParameterRoles(t *testing.T) {
	const source = "def plain(self, cls, _):\n    sink(self, cls, _)\nstatic_alias = staticmethod\nclass Service:\n    @staticmethod\n    def static(self, cls):\n        sink(self, cls)\n    @static_alias\n    def alias(self, cls):\n        sink(self, cls)\n    def instance(receiver, value):\n        sink(value)\n    @classmethod\n    def factory(owner, value):\n        sink(value)\n"
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			r, err := NewPythonExtractorWithOptions(options).Extract("receiver_params.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, n := range r.Nodes {
				if n.Kind == basetypes.KindFunction || n.Kind == basetypes.KindMethod {
					got = append(got, fmt.Sprintf("arity:%s:%v", n.Name, n.ArgCount))
				}
				if n.Kind == basetypes.KindParam {
					got = append(got, fmt.Sprintf("param:%d:%s:%v", n.StartLine, n.Name, n.Meta[basetypes.MetaPosition]))
				}
			}
			for _, e := range r.Edges {
				if e.Kind == basetypes.EdgeArgOf {
					got = append(got, fmt.Sprintf("arg:%d:%s:%v", e.Line, basetypes.ToNodeFromID(e.From).Name, e.Meta[basetypes.MetaArgIndex]))
				}
			}
			want := []string{"arity:plain:3", "arity:static:2", "arity:alias:2", "arity:instance:1", "arity:factory:1", "param:1:self:1", "param:1:cls:2", "param:1:_:3", "param:6:self:1", "param:6:cls:2", "param:9:self:1", "param:9:cls:2", "param:11:receiver:0", "param:11:value:1", "param:14:owner:0", "param:14:value:1", "arg:2:self:1", "arg:2:cls:2", "arg:2:_:3", "arg:7:self:1", "arg:7:cls:2", "arg:10:self:1", "arg:10:cls:2", "arg:12:value:1", "arg:15:value:1"}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("facts=%v want=%v", got, want)
			}
		})
	}
}

// TestPythonClassmethodAliasReceiver resolves only stable module-level built-in aliases.
func TestPythonClassmethodAliasReceiver(t *testing.T) {
	tests := []struct {
		name, source string
		wantArity    string
		paramLine    int
		wantParams   []string
	}{
		{
			name:       "stable_builtin_alias",
			source:     "class_alias = classmethod\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  4,
			wantParams: []string{"value:1"},
		},
		{
			name:       "stable_builtin_import_alias",
			source:     "from builtins import classmethod as cm\nclass Service:\n    @cm\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  4,
			wantParams: []string{"value:1"},
		},
		{
			name:       "qualified_builtin_module_alias",
			source:     "import builtins as bi\nclass Service:\n    @bi.classmethod\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  4,
			wantParams: []string{"value:1"},
		},
		{
			name:       "qualified_builtin_module_name",
			source:     "import builtins\nclass Service:\n    @builtins.classmethod\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  4,
			wantParams: []string{"value:1"},
		},
		{
			name:       "qualified_builtin_module_alias_rebound",
			source:     "import builtins as bi\nbi = custom\nclass Service:\n    @bi.classmethod\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  5,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "qualified_builtin_module_alias_conditionally_rebound",
			source:     "import builtins as bi\nif flag:\n    bi = custom\nclass Service:\n    @bi.classmethod\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "chained_builtin_classmethod_alias",
			source:     "from builtins import classmethod as cm\nclass_alias = cm\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  5,
			wantParams: []string{"value:1"},
		},
		{
			name:       "chained_builtin_classmethod_alias_rebound",
			source:     "from builtins import classmethod as cm\nclass_alias = cm\nclass_alias = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "chained_builtin_classmethod_alias_deleted",
			source:     "from builtins import classmethod as cm\nclass_alias = cm\ndel class_alias\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "classmethod_alias_rebound_by_conditional_import",
			source:     "class_alias = classmethod\ntry:\n    from other import classmethod as class_alias\nexcept ImportError:\n    pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  8,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "except_target_clears_previous_alias",
			source:     "class_alias = classmethod\ntry:\n    raise RuntimeError()\nexcept RuntimeError as class_alias:\n    pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  8,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "unrelated_except_target_preserves_alias",
			source:     "class_alias = classmethod\ntry:\n    raise RuntimeError()\nexcept RuntimeError as err:\n    pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  8,
			wantParams: []string{"value:1"},
		},
		{
			name:       "loop_target_clears_previous_alias",
			source:     "class_alias = classmethod\nfor class_alias in decorators:\n    pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "with_target_clears_previous_alias",
			source:     "class_alias = classmethod\nwith context as class_alias:\n    pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "finally_assignment_clears_previous_alias",
			source:     "class_alias = classmethod\ntry:\n    pass\nfinally:\n    class_alias = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  8,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "loop_else_assignment_clears_previous_alias",
			source:     "class_alias = classmethod\nfor item in entries:\n    pass\nelse:\n    class_alias = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  8,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "try_else_assignment_clears_previous_alias",
			source:     "class_alias = classmethod\ntry:\n    pass\nexcept RuntimeError as err:\n    pass\nelse:\n    class_alias = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  10,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "type_alias_clears_previous_alias",
			source:     "class_alias = classmethod\ntype class_alias = object\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  5,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "multiple_with_targets_clear_previous_alias",
			source:     "class_alias = classmethod\nwith first as class_alias, second as other:\n    pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "destructured_with_target_clears_previous_alias",
			source:     "class_alias = classmethod\nwith context as (class_alias, other):\n    pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "nested_with_target_clears_previous_alias",
			source:     "class_alias = classmethod\nif enabled:\n    try:\n        with context as class_alias:\n            pass\n    finally:\n        pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  10,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "match_capture_clears_previous_alias",
			source:     "class_alias = classmethod\nmatch subject:\n    case class_alias:\n        pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  7,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "qualified_value_pattern_preserves_alias",
			source:     "class_alias = classmethod\nmatch subject:\n    case module.class_alias:\n        pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  7,
			wantParams: []string{"value:1"},
		},
		{
			name:       "destructured_match_capture_clears_previous_alias",
			source:     "class_alias = classmethod\nmatch subject:\n    case [class_alias, other]:\n        pass\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  7,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "walrus_assignment_clears_previous_alias",
			source:     "class_alias = classmethod\n(class_alias := custom)\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  5,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "qualified_builtin_classmethod_attribute_deleted",
			source:     "import builtins as bi\ndel bi.classmethod\nclass Service:\n    @bi.classmethod\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  5,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "chained_builtin_classmethod_alias_annotated_rebound",
			source:     "from builtins import classmethod as cm\nclass_alias = cm\nclass_alias: object = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "builtin_import_alias_rebound_before_use",
			source:     "from builtins import classmethod as cm\ncm = custom\nclass Service:\n    @cm\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  5,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "non_builtin_import_alias",
			source:     "from other import classmethod as cm\nclass Service:\n    @cm\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  4,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "alias_rebound_before_use",
			source:     "class_alias = classmethod\nclass_alias = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  5,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "source_name_rebound_after_alias_assignment",
			source:     "class_alias = classmethod\nclassmethod = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  5,
			wantParams: []string{"value:1"},
		},
		{
			name:       "builtin_name_shadowed",
			source:     "classmethod = custom\nclass_alias = classmethod\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  5,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "direct_builtin_decorator_shadowed",
			source:     "classmethod = custom\nclass Service:\n    @classmethod\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  4,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "conditional_alias_rebinding",
			source:     "class_alias = classmethod\nif flag:\n    class_alias = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  6,
			wantParams: []string{"owner:1", "value:2"},
		},
		{
			name:       "same_alias_on_every_if_else_path",
			source:     "if flag:\n    class_alias = classmethod\nelse:\n    class_alias = classmethod\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "1",
			paramLine:  7,
			wantParams: []string{"value:1"},
		},
		{
			name:       "conflicting_aliases_on_if_else_paths",
			source:     "if flag:\n    class_alias = classmethod\nelse:\n    class_alias = custom\nclass Service:\n    @class_alias\n    def factory(owner, value): pass\n",
			wantArity:  "2",
			paramLine:  7,
			wantParams: []string{"owner:1", "value:2"},
		},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	optionsByMode := map[string]pipeline.ExtractOptions{
		"default":   pipeline.DefaultExtractOptions(),
		"full":      pipeline.FullValueFlowOptions(),
		"full-only": fullOnly,
	}
	for mode, options := range optionsByMode {
		t.Run(mode, func(t *testing.T) {
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					result, err := NewPythonExtractorWithOptions(options).Extract("alias.py", []byte(test.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					var gotArity string
					var gotParams []string
					receiver := ""
					for _, node := range result.Nodes {
						if node.Name == "factory" && (node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindFunction) {
							if node.ArgCount != nil {
								gotArity = node.ArgCount.String()
							}
						}
						if node.Kind == basetypes.KindParam && node.StartLine == test.paramLine {
							if node.Meta[basetypes.MetaParameterKind] == basetypes.ParameterReceiver {
								receiver = fmt.Sprintf("%s:%v", node.Name, node.Meta[basetypes.MetaPosition])
							} else {
								gotParams = append(gotParams, fmt.Sprintf("%s:%v", node.Name, node.Meta[basetypes.MetaPosition]))
							}
						}
					}
					slices.Sort(gotParams)
					wantReceiver := ""
					if test.wantArity == "1" {
						wantReceiver = "owner:0"
					}
					if receiver != wantReceiver {
						t.Fatalf("receiver=%q want=%q", receiver, wantReceiver)
					}
					slices.Sort(test.wantParams)
					if gotArity != test.wantArity || !slices.Equal(gotParams, test.wantParams) {
						t.Fatalf("arity=%s params=%v want arity=%s params=%v", gotArity, gotParams, test.wantArity, test.wantParams)
					}
				})
			}
		})
	}
}
