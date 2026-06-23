package basetypes

import "testing"

func TestNodeSemanticInfo(t *testing.T) {
	node := &Node{
		Meta: map[string]any{
			MetaReceiver:   "User",
			MetaReturnType: "String",
			MetaFieldType:  "int",
			MetaParams:     []string{"self", "name"},
			MetaIsStatic:   true,
			MetaAlias:      "np",
			MetaPath:       "numpy",
			MetaImplTrait:  "crate::api::Readable",
			MetaScopePkg:   "mypackage",
		},
	}

	info := node.SemanticInfo()
	if info.Receiver != "User" {
		t.Fatalf("expected receiver User, got %q", info.Receiver)
	}
	if info.ReturnType != "String" {
		t.Fatalf("expected return type String, got %q", info.ReturnType)
	}
	if info.FieldType != "int" {
		t.Fatalf("expected field type int, got %q", info.FieldType)
	}
	if len(info.Params) != 2 || info.Params[0] != "self" || info.Params[1] != "name" {
		t.Fatalf("unexpected params %#v", info.Params)
	}
	if !info.IsStatic {
		t.Fatal("expected static node semantic info")
	}
	if info.Alias != "np" {
		t.Fatalf("expected alias np, got %q", info.Alias)
	}
	if info.Path != "numpy" {
		t.Fatalf("expected path numpy, got %q", info.Path)
	}
	if info.ImplTrait != "crate::api::Readable" {
		t.Fatalf("expected impl trait, got %q", info.ImplTrait)
	}
	if info.ScopePkg != "mypackage" {
		t.Fatalf("expected scope pkg mypackage, got %q", info.ScopePkg)
	}
}

func TestNodeSemanticInfoCrossLanguageConsistency(t *testing.T) {
	// 跨语言一致性：NodeSemanticInfo 的字段语义不依赖语言
	tests := []struct {
		name     string
		meta     map[string]any
		check    func(t *testing.T, info NodeSemanticInfo)
	}{
		{
			name: "receiver字段应为方法/字段所属类型名",
			meta: map[string]any{MetaReceiver: "User"},
			check: func(t *testing.T, info NodeSemanticInfo) {
				if info.Receiver != "User" {
					t.Fatalf("expected receiver User, got %q", info.Receiver)
				}
			},
		},
		{
			name: "alias字段应为导入别名",
			meta: map[string]any{MetaAlias: "np"},
			check: func(t *testing.T, info NodeSemanticInfo) {
				if info.Alias != "np" {
					t.Fatalf("expected alias np, got %q", info.Alias)
				}
			},
		},
		{
			name: "path字段应为导入路径",
			meta: map[string]any{MetaPath: "github.com/foo/bar"},
			check: func(t *testing.T, info NodeSemanticInfo) {
				if info.Path != "github.com/foo/bar" {
					t.Fatalf("expected path, got %q", info.Path)
				}
			},
		},
		{
			name: "impl_trait字段仅Rust使用",
			meta: map[string]any{MetaImplTrait: "crate::api::Readable"},
			check: func(t *testing.T, info NodeSemanticInfo) {
				if info.ImplTrait != "crate::api::Readable" {
					t.Fatalf("expected impl trait, got %q", info.ImplTrait)
				}
			},
		},
		{
			name: "scope_pkg字段应为所属包名",
			meta: map[string]any{MetaScopePkg: "com.example"},
			check: func(t *testing.T, info NodeSemanticInfo) {
				if info.ScopePkg != "com.example" {
					t.Fatalf("expected scope pkg, got %q", info.ScopePkg)
				}
			},
		},
		{
			name: "is_static字段应为bool",
			meta: map[string]any{MetaIsStatic: true},
			check: func(t *testing.T, info NodeSemanticInfo) {
				if !info.IsStatic {
					t.Fatal("expected static=true")
				}
			},
		},
		{
			name: "params字段应为[]string且被拷贝",
			meta: map[string]any{MetaParams: []string{"a", "b"}},
			check: func(t *testing.T, info NodeSemanticInfo) {
				if len(info.Params) != 2 || info.Params[0] != "a" {
					t.Fatalf("unexpected params %#v", info.Params)
				}
				// 验证原始meta被拷贝
				orig := info.Params
				node := &Node{Meta: map[string]any{MetaParams: []string{"c", "d"}}}
				info2 := node.SemanticInfo()
				if len(info2.Params) != 2 || info2.Params[0] != "c" {
					t.Fatalf("expected fresh params, got %#v", info2.Params)
				}
				if len(orig) != 2 || orig[0] != "a" {
					t.Fatal("original info params should not be mutated")
				}
			},
		},
		{
			name: "空Meta返回零值",
			meta: map[string]any{},
			check: func(t *testing.T, info NodeSemanticInfo) {
				if info.Receiver != "" || info.ReturnType != "" || info.FieldType != "" ||
					info.Alias != "" || info.Path != "" || info.ImplTrait != "" ||
					info.ScopePkg != "" || info.Params != nil || info.IsStatic {
					t.Fatalf("expected zero value, got %+v", info)
				}
			},
		},
		{
			name: "nil节点返回零值",
			meta: nil,
			check: func(t *testing.T, info NodeSemanticInfo) {
				var nilNode *Node
				ni := nilNode.SemanticInfo()
				if ni.Receiver != "" || ni.ReturnType != "" || ni.FieldType != "" || ni.Params != nil {
					t.Fatalf("expected zero value for nil node, got %+v", ni)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var info NodeSemanticInfo
			if tt.meta != nil {
				node := &Node{Meta: tt.meta}
				info = node.SemanticInfo()
			} else {
				var nilNode *Node
				info = nilNode.SemanticInfo()
			}
			tt.check(t, info)
		})
	}
}

func TestNodeSemanticInfoCopiesParams(t *testing.T) {
	params := []string{"a", "b"}
	node := &Node{Meta: map[string]any{MetaParams: params}}
	info := node.SemanticInfo()
	params[0] = "changed"
	if info.Params[0] != "a" {
		t.Fatalf("expected copied params, got %#v", info.Params)
	}
}

func TestEdgeSemanticInfoCrossLanguageConsistency(t *testing.T) {
	tests := []struct {
		name  string
		meta  map[string]any
		check func(t *testing.T, info EdgeSemanticInfo)
	}{
		{
			name: "receiver_type字段应为边命中的接收者类型",
			meta: map[string]any{MetaReceiverType: "User"},
			check: func(t *testing.T, info EdgeSemanticInfo) {
				if info.ReceiverType != "User" {
					t.Fatalf("expected receiver_type User, got %q", info.ReceiverType)
				}
			},
		},
		{
			name: "is_static_access字段应为bool",
			meta: map[string]any{MetaIsStaticAccess: true},
			check: func(t *testing.T, info EdgeSemanticInfo) {
				if !info.IsStaticAccess {
					t.Fatal("expected is_static_access=true")
				}
			},
		},
		{
			name: "return_usage字段描述返回值使用场景",
			meta: map[string]any{MetaReturnUsage: "assigned"},
			check: func(t *testing.T, info EdgeSemanticInfo) {
				if info.ReturnUsage != "assigned" {
					t.Fatalf("expected return_usage assigned, got %q", info.ReturnUsage)
				}
			},
		},
		{
			name: "callee_target字段为数据流调用目标",
			meta: map[string]any{MetaCalleeTarget: "findUser"},
			check: func(t *testing.T, info EdgeSemanticInfo) {
				if info.CalleeTarget != "findUser" {
					t.Fatalf("expected callee_target findUser, got %q", info.CalleeTarget)
				}
			},
		},
		{
			name: "return_position字段为返回值位置索引",
			meta: map[string]any{MetaReturnPosition: 1},
			check: func(t *testing.T, info EdgeSemanticInfo) {
				if info.ReturnPosition != 1 {
					t.Fatalf("expected return_position 1, got %d", info.ReturnPosition)
				}
			},
		},
		{
			name: "空Meta返回零值",
			meta: map[string]any{},
			check: func(t *testing.T, info EdgeSemanticInfo) {
				if info.ReceiverType != "" || info.ReturnUsage != "" ||
					info.CalleeTarget != "" || info.ReturnPosition != 0 || info.IsStaticAccess {
					t.Fatalf("expected zero value, got %+v", info)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edge := &Edge{Meta: tt.meta}
			info := edge.SemanticInfo()
			tt.check(t, info)
		})
	}
}

func TestEdgeSemanticInfo(t *testing.T) {
	edge := &Edge{
		Meta: map[string]any{
			MetaReceiverType:   "Settings",
			MetaIsStaticAccess: true,
			MetaReturnUsage:    "assigned",
			MetaSpeculative:    true,
			MetaCalleeTarget:   "findUser",
			MetaReturnPosition: 2,
		},
	}

	info := edge.SemanticInfo()
	if info.ReceiverType != "Settings" {
		t.Fatalf("expected receiver type Settings, got %q", info.ReceiverType)
	}
	if !info.IsStaticAccess {
		t.Fatal("expected static access edge semantic info")
	}
	if info.ReturnUsage != "assigned" {
		t.Fatalf("expected return usage assigned, got %q", info.ReturnUsage)
	}
	if !info.IsSpeculative {
		t.Fatal("expected speculative edge semantic info")
	}
	if info.CalleeTarget != "findUser" {
		t.Fatalf("expected callee target findUser, got %q", info.CalleeTarget)
	}
	if info.ReturnPosition != 2 {
		t.Fatalf("expected return position 2, got %d", info.ReturnPosition)
	}
}
