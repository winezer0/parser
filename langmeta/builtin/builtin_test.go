package builtin

import (
	"sort"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

const (
	testGoLang      = "go"
	testPythonLang  = "python"
	testJSLang      = "javascript"
	testTSLang      = "typescript"
	testPHPLang     = "php"
	testJavaLang    = "java"
	testCSharpLang  = "csharp"
	testRubyLang    = "ruby"
	testUnknownLang = "unknown_lang"

	testGoFunc    = "append"
	testGoType    = "string"
	testGoConst   = "nil"
	testGoUnknown = "nonexistent"

	testPythonFunc  = "len"
	testPythonConst = "True"

	testJSFunc  = "eval"
	testJSType  = "Array"
	testJSConst = "undefined"

	testPHPFunc    = "exec"
	testJavaFunc   = "Runtime.exec"
	testCSharpFunc = "Process.Start"
	testRubyFunc   = "system"
)

func TestLookup_GoBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		lang     string
		symbol   string
		wantKind basetypes.NodeKind
		wantOk   bool
	}{
		{name: "Go builtin func", lang: testGoLang, symbol: testGoFunc, wantKind: basetypes.KindFunction, wantOk: true},
		{name: "Go builtin type", lang: testGoLang, symbol: testGoType, wantKind: basetypes.KindType, wantOk: true},
		{name: "Go builtin const", lang: testGoLang, symbol: testGoConst, wantKind: basetypes.KindConstant, wantOk: true},
		{name: "Go unknown symbol", lang: testGoLang, symbol: testGoUnknown, wantKind: "", wantOk: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(tt.lang, tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("Lookup(%q, %q) ok = %v, want %v", tt.lang, tt.symbol, ok, tt.wantOk)
			}
			if ok && kind != tt.wantKind {
				t.Errorf("Lookup(%q, %q) kind = %q, want %q", tt.lang, tt.symbol, kind, tt.wantKind)
			}
		})
	}
}

func TestLookup_PythonBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		symbol   string
		wantKind basetypes.NodeKind
		wantOk   bool
	}{
		{name: "Python builtin func", symbol: testPythonFunc, wantKind: basetypes.KindFunction, wantOk: true},
		{name: "Python builtin const", symbol: testPythonConst, wantKind: basetypes.KindConstant, wantOk: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(testPythonLang, tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("Lookup(%q, %q) ok = %v, want %v", testPythonLang, tt.symbol, ok, tt.wantOk)
			}
			if ok && kind != tt.wantKind {
				t.Errorf("Lookup(%q, %q) kind = %q, want %q", testPythonLang, tt.symbol, kind, tt.wantKind)
			}
		})
	}
}

func TestLookup_JavascriptTypescript(t *testing.T) {
	tests := []struct {
		name     string
		lang     string
		symbol   string
		wantKind basetypes.NodeKind
		wantOk   bool
	}{
		{name: "JS builtin func", lang: testJSLang, symbol: testJSFunc, wantKind: basetypes.KindFunction, wantOk: true},
		{name: "JS builtin type", lang: testJSLang, symbol: testJSType, wantKind: basetypes.KindType, wantOk: true},
		{name: "JS builtin const", lang: testJSLang, symbol: testJSConst, wantKind: basetypes.KindConstant, wantOk: true},
		{name: "TS builtin func", lang: testTSLang, symbol: testJSFunc, wantKind: basetypes.KindFunction, wantOk: true},
		{name: "TS builtin type", lang: testTSLang, symbol: testJSType, wantKind: basetypes.KindType, wantOk: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(tt.lang, tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("Lookup(%q, %q) ok = %v, want %v", tt.lang, tt.symbol, ok, tt.wantOk)
			}
			if ok && kind != tt.wantKind {
				t.Errorf("Lookup(%q, %q) kind = %q, want %q", tt.lang, tt.symbol, kind, tt.wantKind)
			}
		})
	}
}

func TestLookup_InstanceBuiltinMethods(t *testing.T) {
	tests := []struct {
		name   string
		lang   string
		symbol string
	}{
		{name: "JS array method", lang: testJSLang, symbol: "Array.push"},
		{name: "TS promise method", lang: testTSLang, symbol: "Promise.then"},
		{name: "Python list method", lang: testPythonLang, symbol: "list.append"},
		{name: "Python dict method", lang: testPythonLang, symbol: "dict.keys"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(tt.lang, tt.symbol)
			if !ok {
				t.Fatalf("Lookup(%q, %q) ok = false, want true", tt.lang, tt.symbol)
			}
			if kind != basetypes.KindMethod {
				t.Fatalf("Lookup(%q, %q) kind = %q, want %q", tt.lang, tt.symbol, kind, basetypes.KindMethod)
			}
		})
	}
}

func TestLookup_WildcardBuiltinMethods(t *testing.T) {
	tests := []struct {
		name   string
		lang   string
		symbol string
	}{
		{name: "Go receiver method", lang: testGoLang, symbol: "http.Request.Query"},
		{name: "Java receiver method", lang: testJavaLang, symbol: "Object.equals"},
		{name: "Rust receiver method", lang: "rust", symbol: "Vec.len"},
		{name: "C++ receiver method", lang: "cpp", symbol: "std::string.c_str"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(tt.lang, tt.symbol)
			if !ok {
				t.Fatalf("Lookup(%q, %q) ok = false, want true", tt.lang, tt.symbol)
			}
			if kind != basetypes.KindMethod {
				t.Fatalf("Lookup(%q, %q) kind = %q, want %q", tt.lang, tt.symbol, kind, basetypes.KindMethod)
			}
		})
	}
}

func TestRegisteredBuiltinsUseConcreteNodeKinds(t *testing.T) {
	allowed := map[basetypes.NodeKind]bool{
		basetypes.KindFunction: true,
		basetypes.KindMethod:   true,
		basetypes.KindType:     true,
		basetypes.KindConstant: true,
	}
	for _, lang := range GetRegisteredLanguages() {
		for symbol, kind := range GetLanguageBuiltins(lang) {
			if !allowed[kind] {
				t.Errorf("builtin %s/%s has non-concrete node kind %q", lang, symbol, kind)
			}
		}
	}
}

func TestLookup_PHPBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		symbol   string
		wantKind basetypes.NodeKind
		wantOk   bool
	}{
		{name: "PHP dangerous func", symbol: testPHPFunc, wantKind: basetypes.KindFunction, wantOk: true},
		{name: "PHP serialize func", symbol: "unserialize", wantKind: basetypes.KindFunction, wantOk: true},
		{name: "PHP database func", symbol: "mysqli_query", wantKind: basetypes.KindFunction, wantOk: true},
		{name: "PHP console dump func", symbol: "var_dump", wantKind: basetypes.KindFunction, wantOk: true},
		{name: "PHP console print func", symbol: "print_r", wantKind: basetypes.KindFunction, wantOk: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(testPHPLang, tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("Lookup(%q, %q) ok = %v, want %v", testPHPLang, tt.symbol, ok, tt.wantOk)
			}
			if ok && kind != tt.wantKind {
				t.Errorf("Lookup(%q, %q) kind = %q, want %q", testPHPLang, tt.symbol, kind, tt.wantKind)
			}
		})
	}
}

func TestLookup_JavaBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		symbol   string
		wantKind basetypes.NodeKind
		wantOk   bool
	}{
		{name: "Java dangerous func", symbol: testJavaFunc, wantKind: basetypes.KindFunction, wantOk: true},
		{name: "Java reflection func", symbol: "Class.forName", wantKind: basetypes.KindFunction, wantOk: true},
		{name: "Java common type", symbol: "String", wantKind: basetypes.KindType, wantOk: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(testJavaLang, tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("Lookup(%q, %q) ok = %v, want %v", testJavaLang, tt.symbol, ok, tt.wantOk)
			}
			if ok && kind != tt.wantKind {
				t.Errorf("Lookup(%q, %q) kind = %q, want %q", testJavaLang, tt.symbol, kind, tt.wantKind)
			}
		})
	}
}

func TestLookup_CSharpBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		symbol   string
		wantKind basetypes.NodeKind
		wantOk   bool
	}{
		{name: "C# dangerous func", symbol: testCSharpFunc, wantKind: basetypes.KindFunction, wantOk: true},
		{name: "C# reflection func", symbol: "Type.GetType", wantKind: basetypes.KindFunction, wantOk: true},
		{name: "C# common type", symbol: "String", wantKind: basetypes.KindType, wantOk: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(testCSharpLang, tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("Lookup(%q, %q) ok = %v, want %v", testCSharpLang, tt.symbol, ok, tt.wantOk)
			}
			if ok && kind != tt.wantKind {
				t.Errorf("Lookup(%q, %q) kind = %q, want %q", testCSharpLang, tt.symbol, kind, tt.wantKind)
			}
		})
	}
}

func TestLookup_RubyBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		symbol   string
		wantKind basetypes.NodeKind
		wantOk   bool
	}{
		{name: "Ruby dangerous func", symbol: testRubyFunc, wantKind: basetypes.KindFunction, wantOk: true},
		{name: "Ruby serialize", symbol: "Marshal.load", wantKind: basetypes.KindFunction, wantOk: true},
		{name: "Ruby common type", symbol: "String", wantKind: basetypes.KindType, wantOk: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ok := Lookup(testRubyLang, tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("Lookup(%q, %q) ok = %v, want %v", testRubyLang, tt.symbol, ok, tt.wantOk)
			}
			if ok && kind != tt.wantKind {
				t.Errorf("Lookup(%q, %q) kind = %q, want %q", testRubyLang, tt.symbol, kind, tt.wantKind)
			}
		})
	}
}

func TestLookup_UnknownLanguage(t *testing.T) {
	kind, ok := Lookup(testUnknownLang, "anything")
	if ok {
		t.Errorf("Lookup(%q, %q) ok = true, want false", testUnknownLang, "anything")
	}
	if kind != "" {
		t.Errorf("Lookup(%q, %q) kind = %q, want empty", testUnknownLang, "anything", kind)
	}
}

func TestIsBuiltin(t *testing.T) {
	tests := []struct {
		name   string
		lang   string
		symbol string
		want   bool
	}{
		{name: "Go known symbol", lang: testGoLang, symbol: testGoFunc, want: true},
		{name: "Go unknown symbol", lang: testGoLang, symbol: testGoUnknown, want: false},
		{name: "Python known symbol", lang: testPythonLang, symbol: testPythonFunc, want: true},
		{name: "JS known symbol", lang: testJSLang, symbol: testJSFunc, want: true},
		{name: "unknown language", lang: testUnknownLang, symbol: "any", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsBuiltin(tt.lang, tt.symbol)
			if got != tt.want {
				t.Errorf("IsBuiltin(%q, %q) = %v, want %v", tt.lang, tt.symbol, got, tt.want)
			}
		})
	}
}

func TestGetLanguageBuiltins(t *testing.T) {
	tests := []struct {
		name      string
		lang      string
		wantCount int
		wantNil   bool
	}{
		{name: "Go language", lang: testGoLang, wantCount: 42, wantNil: false},
		{name: "Python language", lang: testPythonLang, wantCount: 70, wantNil: false},
		{name: "JavaScript language", lang: testJSLang, wantCount: 25, wantNil: false},
		{name: "unknown language", lang: testUnknownLang, wantCount: 0, wantNil: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetLanguageBuiltins(tt.lang)
			if tt.wantNil {
				if got != nil {
					t.Errorf("GetLanguageBuiltins(%q) = %v, want nil", tt.lang, got)
				}
				return
			}
			if got == nil {
				t.Fatalf("GetLanguageBuiltins(%q) = nil, want non-nil", tt.lang)
			}
			if len(got) < tt.wantCount {
				t.Errorf("GetLanguageBuiltins(%q) len = %d, want >= %d", tt.lang, len(got), tt.wantCount)
			}
		})
	}
}

func TestGetLanguageBuiltins_ReturnsCopy(t *testing.T) {
	got := GetLanguageBuiltins(testGoLang)
	if got == nil {
		t.Fatal("GetLanguageBuiltins returned nil")
	}
	got["fake_symbol"] = basetypes.KindFunction
	got2 := GetLanguageBuiltins(testGoLang)
	if _, ok := got2["fake_symbol"]; ok {
		t.Error("GetLanguageBuiltins should return a copy, not a reference")
	}
}

func TestGetRegisteredLanguages(t *testing.T) {
	langs := GetRegisteredLanguages()
	if len(langs) < 7 {
		t.Errorf("GetRegisteredLanguages len = %d, want >= 7", len(langs))
	}
	sort.Strings(langs)
	want := []string{"csharp", "go", "java", "javascript", "php", "python", "ruby", "typescript"}
	if len(langs) < len(want) {
		t.Fatalf("Not enough languages registered: got %v, want at least %v", langs, want)
	}
	langSet := make(map[string]bool)
	for _, l := range langs {
		langSet[l] = true
	}
	for _, w := range want {
		if !langSet[w] {
			t.Errorf("Missing language: %q", w)
		}
	}
}

func TestMakeToNode(t *testing.T) {
	tests := []struct {
		name         string
		lang         string
		symbol       string
		wantKind     basetypes.NodeKind
		wantLang     string
		wantName     string
		wantResolved bool
	}{
		{
			name:         "Go builtin func",
			lang:         testGoLang,
			symbol:       testGoFunc,
			wantKind:     basetypes.KindFunction,
			wantLang:     testGoLang,
			wantName:     testGoFunc,
			wantResolved: true,
		},
		{
			name:         "Python builtin type",
			lang:         testPythonLang,
			symbol:       "dict",
			wantKind:     basetypes.KindFunction,
			wantLang:     testPythonLang,
			wantName:     "dict",
			wantResolved: true,
		},
		{
			name:         "JS builtin const",
			lang:         testJSLang,
			symbol:       "undefined",
			wantKind:     basetypes.KindConstant,
			wantLang:     testJSLang,
			wantName:     "undefined",
			wantResolved: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tn := MakeToNode(tt.lang, tt.symbol)
			if tn.NodeKind != tt.wantKind {
				t.Errorf("NodeKind = %q, want %q", tn.NodeKind, tt.wantKind)
			}
			if tn.Language != tt.wantLang {
				t.Errorf("Language = %q, want %q", tn.Language, tt.wantLang)
			}
			if tn.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", tn.Name, tt.wantName)
			}
			if tn.IsResolved != tt.wantResolved {
				t.Errorf("IsResolved = %v, want %v", tn.IsResolved, tt.wantResolved)
			}
		})
	}
}

func TestMakeToNode_WildcardMethodPreservesReceiver(t *testing.T) {
	tn := MakeToNode(testGoLang, "http.Request.Query")
	if tn.NodeKind != basetypes.KindMethod || tn.Name != "Query" || tn.Method != "Query" || tn.TypeName != "http.Request" {
		t.Fatalf("MakeToNode wildcard method = %#v", tn)
	}
}

func TestMakeToNodeID_Format(t *testing.T) {
	tests := []struct {
		name       string
		lang       string
		symbol     string
		wantPrefix string
		wantParts  []string
	}{
		{
			name:       "Go func node ID format",
			lang:       testGoLang,
			symbol:     testGoFunc,
			wantPrefix: basetypes.ResolvedNodePrefix,
			wantParts:  []string{"function", testGoFunc, "Language:go"},
		},
		{
			name:       "Python func node ID format",
			lang:       testPythonLang,
			symbol:     testPythonFunc,
			wantPrefix: basetypes.ResolvedNodePrefix,
			wantParts:  []string{"function", testPythonFunc, "Language:python"},
		},
		{
			name:       "JS type node ID format",
			lang:       testJSLang,
			symbol:     testJSType,
			wantPrefix: basetypes.ResolvedNodePrefix,
			wantParts:  []string{"type", testJSType, "Language:javascript"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MakeToNodeID(tt.lang, tt.symbol)
			if !strings.HasPrefix(got, tt.wantPrefix) {
				t.Errorf("MakeToNodeID(%q, %q) prefix = %q, want %q", tt.lang, tt.symbol, got[:len(tt.wantPrefix)], tt.wantPrefix)
			}
			for _, part := range tt.wantParts {
				if !strings.Contains(got, part) {
					t.Errorf("MakeToNodeID(%q, %q) = %q, missing %q", tt.lang, tt.symbol, got, part)
				}
			}
		})
	}
}

func TestMakeToNodeID_IsComplete(t *testing.T) {
	tests := []struct {
		name string
		lang string
		sym  string
	}{
		{name: "Go func", lang: testGoLang, sym: testGoFunc},
		{name: "Go type", lang: testGoLang, sym: testGoType},
		{name: "Go const", lang: testGoLang, sym: testGoConst},
		{name: "Python func", lang: testPythonLang, sym: testPythonFunc},
		{name: "JS type", lang: testJSLang, sym: testJSType},
		{name: "PHP func", lang: testPHPLang, sym: testPHPFunc},
		{name: "Java func", lang: testJavaLang, sym: testJavaFunc},
		{name: "C# func", lang: testCSharpLang, sym: testCSharpFunc},
		{name: "Ruby func", lang: testRubyLang, sym: testRubyFunc},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tn := MakeToNode(tt.lang, tt.sym)
			nodeID := tn.ToNodeID()
			parsed := basetypes.ParseToNode(nodeID)
			if parsed.Name != tt.sym {
				t.Errorf("ParseToNode(%q).Name = %q, want %q", nodeID, parsed.Name, tt.sym)
			}
			if parsed.Language != tt.lang {
				t.Errorf("ParseToNode(%q).Language = %q, want %q", nodeID, parsed.Language, tt.lang)
			}
		})
	}
}

func TestLookupAndMakeToNode(t *testing.T) {
	tests := []struct {
		name   string
		lang   string
		symbol string
		wantOk bool
	}{
		{name: "known symbol", lang: testGoLang, symbol: testGoFunc, wantOk: true},
		{name: "unknown symbol", lang: testGoLang, symbol: testGoUnknown, wantOk: false},
		{name: "unknown language", lang: testUnknownLang, symbol: "any", wantOk: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tn, ok := LookupAndMakeToNode(tt.lang, tt.symbol)
			if ok != tt.wantOk {
				t.Errorf("LookupAndMakeToNode(%q, %q) ok = %v, want %v", tt.lang, tt.symbol, ok, tt.wantOk)
			}
			if ok {
				if tn.NodeKind != basetypes.KindFunction {
					t.Errorf("NodeKind = %q, want %q", tn.NodeKind, basetypes.KindFunction)
				}
				parsed := basetypes.ParseToNode(tn.ToNodeID())
				if parsed.Name != tt.symbol {
					t.Errorf("roundtrip Name = %q, want %q", parsed.Name, tt.symbol)
				}
			}
		})
	}
}

func TestParseToNodeID_RoundTrip(t *testing.T) {
	tests := []struct {
		name string
		lang string
		sym  string
		kind basetypes.NodeKind
	}{
		{name: "Go func", lang: testGoLang, sym: testGoFunc, kind: basetypes.KindFunction},
		{name: "Go type", lang: testGoLang, sym: testGoType, kind: basetypes.KindType},
		{name: "Python func", lang: testPythonLang, sym: testPythonFunc, kind: basetypes.KindFunction},
		{name: "JS const", lang: testJSLang, sym: testJSConst, kind: basetypes.KindConstant},
		{name: "PHP func", lang: testPHPLang, sym: testPHPFunc, kind: basetypes.KindFunction},
		{name: "Java func", lang: testJavaLang, sym: testJavaFunc, kind: basetypes.KindFunction},
		{name: "C# func", lang: testCSharpLang, sym: testCSharpFunc, kind: basetypes.KindFunction},
		{name: "Ruby func", lang: testRubyLang, sym: testRubyFunc, kind: basetypes.KindFunction},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodeID := MakeToNodeID(tt.lang, tt.sym)
			parsed := basetypes.ParseToNode(nodeID)

			if parsed.NodeKind != tt.kind {
				t.Errorf("parsed NodeKind = %q, want %q", parsed.NodeKind, tt.kind)
			}
			if parsed.Language != tt.lang {
				t.Errorf("parsed Language = %q, want %q", parsed.Language, tt.lang)
			}
			if parsed.Name != tt.sym {
				t.Errorf("parsed Name = %q, want %q", parsed.Name, tt.sym)
			}
			// Source is no longer encoded in NodeID; skip assertion
		})
	}
}

func TestConcurrentAccess(t *testing.T) {
	const goroutines = 100
	done := make(chan bool, goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			IsBuiltin(testGoLang, testGoFunc)
			Lookup(testPythonLang, testPythonFunc)
			GetLanguageBuiltins(testJSLang)
			GetRegisteredLanguages()
			MakeToNode(testGoLang, testGoFunc)
			MakeToNodeID(testPHPLang, testPHPFunc)
			done <- true
		}()
	}

	for i := 0; i < goroutines; i++ {
		<-done
	}
}
