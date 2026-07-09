package basetypes

import (
	"testing"
)

func TestEnclosingFromID(t *testing.T) {
	cases := []struct {
		name     string
		id       string
		kind     NodeKind
		wantID   string
		wantName string
	}{
		{
			name:     "method on type",
			id:       "NODE::[method]::[Parse]::[pkg/decoder.go]::[10]::[5]::[TypeName:Decoder]",
			kind:     KindMethod,
			wantID:   "UNRS::[type]::[Decoder]::[pkg/decoder.go]::[-1]::[-1]",
			wantName: "Decoder",
		},
		{
			name:     "field of struct",
			id:       "NODE::[field]::[Timeout]::[pkg/config.go]::[15]::[3]::[TypeName:Config]",
			kind:     KindField,
			wantID:   "UNRS::[type]::[Config]::[pkg/config.go]::[-1]::[-1]",
			wantName: "Config",
		},
		{
			name:     "enum member",
			id:       "NODE::[enum_member]::[Function]::[pkg/kind.go]::[20]::[3]::[TypeName:NodeKind]",
			kind:     KindEnumMember,
			wantID:   "UNRS::[type]::[NodeKind]::[pkg/kind.go]::[-1]::[-1]",
			wantName: "NodeKind",
		},
		{
			name:     "closure inside function",
			id:       "NODE::[closure]::[closure#42]::[pkg/run.go]::[42]::[0]::[TypeName:Execute]",
			kind:     KindClosure,
			wantID:   "UNRS::[function]::[Execute]::[pkg/run.go]::[-1]::[-1]",
			wantName: "Execute",
		},
		{
			name:     "nested type method",
			id:       "NODE::[method]::[Do]::[pkg/x.go]::[25]::[5]::[TypeName:Outer.Inner]",
			kind:     KindMethod,
			wantID:   "UNRS::[type]::[Outer.Inner]::[pkg/x.go]::[-1]::[-1]",
			wantName: "Inner",
		},
		{
			name:     "top-level function -- no owner",
			id:       "NODE::[function]::[TopLevel]::[pkg/x.go]::[5]::[0]",
			kind:     KindFunction,
			wantID:   "",
			wantName: "",
		},
		{
			name:     "plain method ID without owner segment",
			id:       "NODE::[method]::[Bare]::[pkg/x.go]::[10]::[0]",
			kind:     KindMethod,
			wantID:   "",
			wantName: "",
		},
		{
			name:     "type is never enclosed",
			id:       "NODE::[type]::[SomeType]::[pkg/x.go]::[3]::[0]",
			kind:     KindType,
			wantID:   "",
			wantName: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotID, gotName := EnclosingFromID(tc.id, tc.kind)
			if gotID != tc.wantID || gotName != tc.wantName {
				t.Fatalf("EnclosingFromID(%q, %v) = (%q, %q), want (%q, %q)",
					tc.id, tc.kind, gotID, gotName, tc.wantID, tc.wantName)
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
	// 方法节点：含 Class 字段，Brief 应能提取 enclosing 信息
	method := &Node{ID: "NODE::[method]::[Parse]::[pkg/d.go]::[10]::[5]::[TypeName:Decoder]", Kind: KindMethod, Name: "Parse", FilePath: "pkg/d.go"}
	b := method.Brief()
	if b["enclosing"] != "Decoder" {
		t.Errorf("method Brief enclosing = %v, want Decoder", b["enclosing"])
	}
	if b["enclosing_id"] != "UNRS::[type]::[Decoder]::[pkg/d.go]::[-1]::[-1]" {
		t.Errorf("method Brief enclosing_id = %v, want UNRS::[type]::[Decoder]::[pkg/d.go]::[-1]::[-1]", b["enclosing_id"])
	}

	// 顶层函数：无 Class 字段，不应产出 enclosing
	fn := &Node{ID: "NODE::[function]::[TopLevel]::[pkg/d.go]::[5]::[0]", Kind: KindFunction, Name: "TopLevel", FilePath: "pkg/d.go"}
	fb := fn.Brief()
	if _, ok := fb["enclosing"]; ok {
		t.Error("top-level function Brief should carry no enclosing key")
	}
}
