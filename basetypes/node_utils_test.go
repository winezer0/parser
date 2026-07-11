package basetypes

import (
	"testing"
)

func TestEnclosingFromID(t *testing.T) {
	cases := []struct {
		name          string
		id            string
		kind          NodeKind
		wantOwnerKind NodeKind  // 期望属主节点的 NodeKind
		wantOwnerName string    // 期望 EnclosingFromID 返回的 ownerName（展示简称）
		wantNodeName  string    // 期望 ownerID 中 ToNode 的 Name 字段（完整 TypeName，与 ownerName 可能不同）
		wantFilePath  string    // 期望属主节点的 FilePath
		wantEmpty     bool      // 期望无属主（空字符串）
	}{
		{
			name:          "method on type",
			id:            "NODE::[method]::[Parse]::[pkg/decoder.go]::[10]::[5]::[TypeName:Decoder]",
			kind:          KindMethod,
			wantOwnerKind: KindType,
			wantOwnerName: "Decoder",
			wantNodeName:  "Decoder",
			wantFilePath:  "pkg/decoder.go",
		},
		{
			name:          "field of struct",
			id:            "NODE::[field]::[Timeout]::[pkg/config.go]::[15]::[3]::[TypeName:Config]",
			kind:          KindField,
			wantOwnerKind: KindType,
			wantOwnerName: "Config",
			wantNodeName:  "Config",
			wantFilePath:  "pkg/config.go",
		},
		{
			name:          "enum member",
			id:            "NODE::[enum_member]::[Function]::[pkg/kind.go]::[20]::[3]::[TypeName:NodeKind]",
			kind:          KindEnumMember,
			wantOwnerKind: KindType,
			wantOwnerName: "NodeKind",
			wantNodeName:  "NodeKind",
			wantFilePath:  "pkg/kind.go",
		},
		{
			name:          "closure inside function",
			id:            "NODE::[closure]::[closure#42]::[pkg/run.go]::[42]::[0]::[TypeName:Execute]",
			kind:          KindClosure,
			wantOwnerKind: KindFunction,
			wantOwnerName: "Execute",
			wantNodeName:  "Execute",
			wantFilePath:  "pkg/run.go",
		},
		{
			name:          "nested type method",
			id:            "NODE::[method]::[Do]::[pkg/x.go]::[25]::[5]::[TypeName:Outer.Inner]",
			kind:          KindMethod,
			wantOwnerKind: KindType,
			wantOwnerName: "Inner",
			wantNodeName:  "Outer.Inner",
			wantFilePath:  "pkg/x.go",
		},
		{
			name:      "top-level function -- no owner",
			id:        "NODE::[function]::[TopLevel]::[pkg/x.go]::[5]::[0]",
			kind:      KindFunction,
			wantEmpty: true,
		},
		{
			name:      "plain method ID without owner segment",
			id:        "NODE::[method]::[Bare]::[pkg/x.go]::[10]::[0]",
			kind:      KindMethod,
			wantEmpty: true,
		},
		{
			name:      "type is never enclosed",
			id:        "NODE::[type]::[SomeType]::[pkg/x.go]::[3]::[0]",
			kind:      KindType,
			wantEmpty: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotID, gotName := EnclosingFromID(tc.id, tc.kind)
			if gotName != tc.wantOwnerName {
				t.Fatalf("EnclosingFromID(%q, %v) ownerName = %q, want %q",
					tc.id, tc.kind, gotName, tc.wantOwnerName)
			}
			if tc.wantEmpty {
				if gotID != "" {
					t.Fatalf("EnclosingFromID(%q, %v) ownerID = %q, want empty",
						tc.id, tc.kind, gotID)
				}
				return
			}
			// ParseUnifiedNodeID 解析 ownerID 后做字段级断言，不依赖格式字符串顺序
			tn := ParseUnifiedNodeID(gotID)
			if tn.NodeKind != tc.wantOwnerKind || tn.Name != tc.wantNodeName || tn.FilePath != tc.wantFilePath {
				t.Fatalf("EnclosingFromID(%q, %v) ownerID=%q\n  got  ToNode: NodeKind=%q Name=%q FilePath=%q\n  want ToNode: NodeKind=%q Name=%q FilePath=%q",
					tc.id, tc.kind, gotID,
					tn.NodeKind, tn.Name, tn.FilePath,
					tc.wantOwnerKind, tc.wantNodeName, tc.wantFilePath)
			}
		})
	}
}

func TestEnclosingShortName(t *testing.T) {
	cases := map[string]string{
		// 统一格式下从 Name 字段提取简称
		"NODE::[type]::[Owner]::[pkg/x.go]::[5]::[0]":            "Owner",
		"NODE::[type]::[Outer.Inner]::[pkg/x.go]::[3]::[0]":      "Inner",
		"NODE::[function]::[Plain]::[pkg/x.go]::[1]::[0]":         "Plain",
		"NODE::[type]::[A.B.C]::[pkg/x.go]::[7]::[0]":             "C",
		// 非统一格式ID返回空
		"": "",
	}
	for in, want := range cases {
		if got := EnclosingShortName(in); got != want {
			t.Errorf("EnclosingShortName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNodeBrief_Enclosing(t *testing.T) {
	// 方法节点：含 TypeName 字段，EnclosingFromID 应能提取 enclosing 信息
	methodID := "NODE::[method]::[Parse]::[pkg/d.go]::[10]::[5]::[TypeName:Decoder]"
	gotID, gotName := EnclosingFromID(methodID, KindMethod)
	if gotName != "Decoder" {
		t.Errorf("method enclosing name = %v, want Decoder", gotName)
	}
	// ParseUnifiedNodeID 解析 ownerID，字段级验证
	tn := ParseUnifiedNodeID(gotID)
	if tn.NodeKind != KindType {
		t.Errorf("method enclosing NodeKind = %v, want %v", tn.NodeKind, KindType)
	}
	if tn.Name != "Decoder" {
		t.Errorf("method enclosing Name = %v, want Decoder", tn.Name)
	}
	if tn.FilePath != "pkg/d.go" {
		t.Errorf("method enclosing FilePath = %v, want pkg/d.go", tn.FilePath)
	}

	// 顶层函数：无 TypeName 字段，不应产出 enclosing
	fnID := "NODE::[function]::[TopLevel]::[pkg/d.go]::[5]::[0]"
	fnID2, fnName := EnclosingFromID(fnID, KindFunction)
	if fnName != "" {
		t.Error("top-level function should have no enclosing name")
	}
	if fnID2 != "" {
		t.Error("top-level function should have no enclosing id")
	}
}
