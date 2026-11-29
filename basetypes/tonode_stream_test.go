package basetypes

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// legacyStreamDecodeToNodeIDH29 freezes the pre-H29 decoder and its legacy field split.
func legacyStreamDecodeToNodeIDH29(id string) (ToNode, error) {
	s := id

	isResolved := strings.HasPrefix(s, ResolvedNodePrefix)
	if !isResolved && !strings.HasPrefix(s, UnresolvedNodePrefix) {
		return ToNode{}, errInvalidToNodeID
	}

	body := s[strings.Index(s, "::")+2:]
	parts := legacyBracketSplit(body, 0)
	if len(parts) < 5 {
		return ToNode{}, errInvalidToNodeID
	}

	tn := ToNode{ID: id, IsResolved: isResolved}
	baseFields := [5]string{}
	for i := range baseFields {
		var err error
		baseFields[i], err = decodeField(parts[i])
		if err != nil {
			return ToNode{}, err
		}
	}
	tn.NodeKind = NodeKind(baseFields[0])
	tn.Name = baseFields[1]
	tn.FilePath = baseFields[2]
	tn.StartLine, _ = parseInt(baseFields[3])
	tn.StartCol, _ = parseInt(baseFields[4])

	for i := 5; i < len(parts); i++ {
		content, err := decodeField(parts[i])
		if err != nil {
			return ToNode{}, err
		}
		if content == "" {
			continue
		}
		idx := strings.IndexByte(content, ':')
		if idx < 0 {
			continue
		}
		key := content[:idx]
		valStr := content[idx+1:]
		if !isAllowedIdentityKey(key) {
			return ToNode{}, errInvalidToNodeID
		}

		switch key {
		case QualNameMark:
			tn.QualName = valStr
		case PkgNameMark:
			tn.PkgName = valStr
		case SystemLayerMark:
			tn.SystemLayer = SystemLayer(valStr)
		case ScopeIDMark:
			tn.ScopeID = valStr
		case TypeNameMark:
			tn.TypeName = valStr
		case MethodMark:
			tn.Method = valStr
		case ImportTypeMark:
			tn.ImportType = valStr
		case LanguageMark:
			tn.Language = valStr
		case EcosysMark:
			tn.Ecosys = valStr
		case PosIndexMark:
			if n, ok := parseInt(valStr); ok {
				tn.PosIndex = n
			}
		case ArgCountMark:
			if arity, err := ParseArityRange(valStr); err == nil {
				tn.ArgCount = &arity
			}
		case AliasMark:
			tn.Alias = valStr
		case VersionMark:
			tn.Version = valStr
		}
	}

	return tn, nil
}

// legacyStreamCanonicalH29 retains the complete strict validation around the frozen decoder.
func legacyStreamCanonicalH29(id string) (ToNode, error) {
	node, err := legacyStreamDecodeToNodeIDH29(id)
	if err != nil || node.encodeToNode() != id {
		return ToNode{}, errInvalidToNodeID
	}
	return node, nil
}

type streamDecodeCaseH29 struct {
	name  string
	input string
}

// streamDecodeCasesH29 supplies isolated values and malformed wire forms without a source fixture.
func streamDecodeCasesH29() []streamDecodeCaseH29 {
	goNode := ToNode{IsResolved: true, NodeKind: KindMethod, Name: "GetTaskModuleList",
		QualName: "services.TaskService.GetTaskModuleList", PkgName: "example.com/app/services",
		FilePath: "services/task.go", StartLine: 37, StartCol: 1, ScopeID: "workspace/repo/project", Language: "go"}
	full := ToNode{IsResolved: true, NodeKind: KindMethod, Name: "Send[%]::λ", QualName: "app.Client.Send[%]::λ",
		FilePath: `C:\src\p[1]\file%.go`, StartLine: 71, StartCol: 4, PkgName: "example.com/app/pkg",
		SystemLayer: SystemLayerStdlib, ScopeID: "workspace::repo[project]%", TypeName: "Client[T]", Method: "Send",
		ImportType: "method", Language: "go", Ecosys: "net/http", PosIndex: 2,
		ArgCount: ArityPtr(ArityRange{Min: 1, Max: intPtr(4)}), Alias: "http_client", Version: "v1.2.3"}
	java := ToNode{IsResolved: false, NodeKind: KindMethod, Name: "invoke", QualName: "app.Runner.invoke",
		PkgName: "app", TypeName: "Runner", Language: "java", FilePath: "src/Runner.java", StartLine: 12, StartCol: 7,
		ArgCount: ArityPtr(ExactArity(2))}
	cpp := ToNode{IsResolved: true, NodeKind: KindFunction, Name: "run<int>", QualName: "ns::run<int>",
		PkgName: "ns", Language: "cpp", FilePath: "src/run.cc", StartLine: 11, StartCol: 2}
	kotlin := ToNode{IsResolved: false, NodeKind: KindMethod, Name: "consume", QualName: "app.Service.consume",
		PkgName: "app", TypeName: "Service", Language: "kotlin", ArgCount: ArityPtr(ArityRange{Min: 1})}
	long := full
	long.Name = strings.Repeat("[nested::%]λ", 90)
	long.QualName = "pkg.Type." + long.Name
	binary := goNode
	binary.Name, binary.FilePath = "zero\x00bad\xff[::]", "p\x80/file.go"
	base := (ToNode{IsResolved: true, NodeKind: KindFunction, Name: "run", FilePath: "a.go", StartLine: 1, StartCol: 2}).InitToNodeID()
	return []streamDecodeCaseH29{
		{"go", goNode.InitToNodeID()}, {"all-fields", full.InitToNodeID()}, {"java", java.InitToNodeID()},
		{"cpp", cpp.InitToNodeID()}, {"kotlin", kotlin.InitToNodeID()}, {"long-escaped", long.InitToNodeID()},
		{"binary", binary.InitToNodeID()}, {"empty", ""}, {"prefix", "NODE"}, {"wrong-prefix", "node::[]::[]::[]::[0]::[0]"},
		{"resolved-empty", (ToNode{IsResolved: true}).InitToNodeID()}, {"unresolved-empty", (ToNode{}).InitToNodeID()},
		{"fewer-fields", ResolvedNodePrefix + "[%]::[]::[]::[]"},
		{"invalid-first-field", ResolvedNodePrefix + "not-bracketed::[]::[]::[1]::[2]"},
		{"invalid-percent", ResolvedNodePrefix + "[%]::[]::[]::[1]::[2]"},
		{"nested-brackets", ResolvedNodePrefix + "[outer::[inner]]::[run]::[a.go]::[1]::[2]"},
		{"unclosed-brackets", ResolvedNodePrefix + "[outer::[inner]::[run]::[a.go]::[1]::[2]"},
		{"unmatched-close", ResolvedNodePrefix + "]::[run]::[a.go]::[1]::[2]"},
		{"trailing-separator", base + "::"}, {"empty-extension", base + "::[]"},
		{"unknown-extension", base + "::[Unknown:value]"}, {"extension-without-key", base + "::[plain]"},
		{"bad-extension-percent", base + "::[Language:%]"},
		{"duplicate-extension", base + "::[Language:go]::[Language:java]"},
		{"duplicate-invalid-pos", base + "::[PosIndex:3]::[PosIndex:bad]"},
		{"duplicate-invalid-arity", base + "::[ArgCount:2]::[ArgCount:bad]"},
		{"extension-order", base + "::[Language:go]::[PkgName:pkg]"},
		{"lowercase-escape", strings.Replace(full.InitToNodeID(), "%5B", "%5b", 1)},
		{"unnecessary-escape", strings.Replace(base, "[run]", "[%72un]", 1)},
		{"integer-overflow", ResolvedNodePrefix + "[" + string(KindFunction) + "]::[run]::[a.go]::[" + strings.Repeat("9", 80) + "]::[2]"},
		{"negative-position", ResolvedNodePrefix + "[" + string(KindFunction) + "]::[run]::[a.go]::[-4]::[-2]"},
		{"plus-position", ResolvedNodePrefix + "[" + string(KindFunction) + "]::[run]::[a.go]::[+1]::[2]"},
		{"padded-position", strings.Replace(base, "[1]", "[01]", 1)},
		{"unbounded-arity", base + "::[ArgCount:2..*]"}, {"padded-arity", base + "::[ArgCount: 2 ]"},
		{"invalid-arity-range", base + "::[ArgCount:4..2]"}, {"unknown-before-percent", base + "::[Unknown:value]::[%]"},
	}
}

// streamErrorsEqualH29 compares both error identity contracts and complete concrete error text.
func streamErrorsEqualH29(got, want error) bool {
	return reflect.TypeOf(got) == reflect.TypeOf(want) && fmt.Sprint(got) == fmt.Sprint(want) &&
		errors.Is(got, errInvalidToNodeID) == errors.Is(want, errInvalidToNodeID) &&
		errors.Is(got, errInvalidToNodeField) == errors.Is(want, errInvalidToNodeField)
}

// compareStreamDecoderH29 checks raw fields, strict validation and public zero-value failure behavior.
func compareStreamDecoderH29(t testing.TB, id string) {
	t.Helper()
	got, gotErr := decodeToNodeID(id)
	want, wantErr := legacyStreamDecodeToNodeIDH29(id)
	if !reflect.DeepEqual(got, want) || !streamErrorsEqualH29(gotErr, wantErr) {
		t.Fatalf("raw decode %q: got (%#v, %T:%v), want (%#v, %T:%v)", id, got, gotErr, gotErr, want, wantErr, wantErr)
	}
	got, gotErr = decodeCanonicalToNodeID(id)
	want, wantErr = legacyStreamCanonicalH29(id)
	if !reflect.DeepEqual(got, want) || !streamErrorsEqualH29(gotErr, wantErr) {
		t.Fatalf("strict decode %q: got (%#v, %T:%v), want (%#v, %T:%v)", id, got, gotErr, gotErr, want, wantErr, wantErr)
	}
	if wantErr != nil {
		want = ToNode{}
	}
	if got := ToNodeFromID(id); !reflect.DeepEqual(got, want) {
		t.Fatalf("public decode %q: got %#v, want %#v", id, got, want)
	}
}

// TestToNodeStreamDecodeParityH29 covers complete old/new decoder outputs and errors.
func TestToNodeStreamDecodeParityH29(t *testing.T) {
	for _, tc := range streamDecodeCasesH29() {
		t.Run(tc.name, func(t *testing.T) { compareStreamDecoderH29(t, tc.input) })
	}
}

// TestToNodeStreamFailurePrecedenceH29 preserves missing-field precedence and exact decoding errors.
func TestToNodeStreamFailurePrecedenceH29(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		err   error
	}{
		{"short-before-escape", ResolvedNodePrefix + "[%]::[]::[]::[]", errInvalidToNodeID},
		{"complete-bad-escape", ResolvedNodePrefix + "[%]::[]::[]::[]::[]", url.EscapeError("%")},
		{"invalid-first-bracket", ResolvedNodePrefix + "bad::[]::[]::[]::[]", errInvalidToNodeField},
		{"first-field-before-tail", ResolvedNodePrefix + "bad::[]::[]::[]::[]::[%]", errInvalidToNodeField},
		{"unknown-before-tail", ResolvedNodePrefix + "[]::[]::[]::[]::[]::[Unknown:value]::[%]", errInvalidToNodeID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeToNodeID(tc.input)
			if !reflect.DeepEqual(got, ToNode{}) || !streamErrorsEqualH29(err, tc.err) {
				t.Fatalf("got (%#v, %T:%v), want (zero, %T:%v)", got, err, err, tc.err, tc.err)
			}
		})
	}
}

// TestToNodeStreamBracketLimitsH29 retains limited and unlimited splitting at integer boundaries.
func TestToNodeStreamBracketLimitsH29(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	for _, input := range []string{"", "::", "a::b::", "[x::[y]]::[]::z", "[unclosed::x", "]::["} {
		for _, limit := range []int{-maxInt - 1, -1, 0, 1, 2, 3, maxInt} {
			t.Run(strconv.Quote(input)+"/"+strconv.Itoa(limit), func(t *testing.T) {
				got, want := splitBracketAware(input, limit), legacyBracketSplit(input, limit)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("got %#v, want %#v", got, want)
				}
			})
		}
	}
}

// TestToNodeStreamStateIsolationH29 ensures arity ownership and independent consecutive/concurrent calls.
func TestToNodeStreamStateIsolationH29(t *testing.T) {
	source := ToNode{IsResolved: true, NodeKind: KindMethod, Name: "invoke", FilePath: "a.go", StartLine: 3, StartCol: 2,
		Language: "go", ArgCount: ArityPtr(ExactArity(2))}
	id := source.InitToNodeID()
	expected := source
	expected.ID = id
	left, right := ToNodeFromID(id), ToNodeFromID(id)
	if !reflect.DeepEqual(left, expected) || !reflect.DeepEqual(right, expected) {
		t.Fatalf("initial values: left %#v, right %#v, want %#v", left, right, expected)
	}
	if left.ArgCount == right.ArgCount || left.ArgCount.Max == right.ArgCount.Max || left.ArgCount == source.ArgCount || left.ArgCount.Max == source.ArgCount.Max {
		t.Fatal("independent decodes share mutable arity state")
	}
	left.ArgCount.Min = 100
	*left.ArgCount.Max = 200
	if !reflect.DeepEqual(right, expected) || !reflect.DeepEqual(ToNodeFromID(id), expected) {
		t.Fatal("mutating one decoded arity changed an independent value")
	}
	for pass := 0; pass < 3; pass++ {
		for _, tc := range streamDecodeCasesH29() {
			compareStreamDecoderH29(t, tc.input)
		}
	}
	for _, tc := range streamDecodeCasesH29() {
		t.Run("parallel/"+tc.name, func(t *testing.T) {
			t.Parallel()
			for pass := 0; pass < 3; pass++ {
				compareStreamDecoderH29(t, tc.input)
			}
		})
	}
}

// FuzzToNodeStreamMatchesLegacyH29 checks the complete private, strict and public decoding contracts.
func FuzzToNodeStreamMatchesLegacyH29(f *testing.F) {
	for _, tc := range streamDecodeCasesH29() {
		f.Add(tc.input)
	}
	f.Fuzz(func(t *testing.T, id string) { compareStreamDecoderH29(t, id) })
}

var streamDecodeBenchmarkNodeH29 ToNode
var streamDecodeBenchmarkErrorH29 error

// BenchmarkToNodeStreamCanonicalH29 includes parsing and strict re-encoding, excluding fixture construction.
func BenchmarkToNodeStreamCanonicalH29(b *testing.B) {
	for _, tc := range streamDecodeCasesH29() {
		switch tc.name {
		case "go", "java", "cpp", "kotlin", "long-escaped", "all-fields", "trailing-separator", "empty":
		default:
			continue
		}
		b.Run(tc.name, func(b *testing.B) {
			for _, impl := range []struct {
				name string
				run  func(string) (ToNode, error)
			}{{"legacy", legacyStreamCanonicalH29}, {"stream", decodeCanonicalToNodeID}} {
				b.Run(impl.name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						streamDecodeBenchmarkNodeH29, streamDecodeBenchmarkErrorH29 = impl.run(tc.input)
					}
				})
			}
		})
	}
}
