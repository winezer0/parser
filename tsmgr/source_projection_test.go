package tsmgr

import (
	"fmt"
	"strings"
	"testing"
)

// TestFixedResultProjections keeps container projections separate from actual callable return slots.
func TestFixedResultProjections(t *testing.T) {
	for _, test := range []struct {
		name, extension, source, value, target, path string
	}{
		{"Python tuple", ".py", "def f():\n return ('safe', value)\ndef g():\n first, second = f()\n", "value", "second", "[1]"},
		{"Python unparenthesized tuple", ".py", "def f():\n return 'safe', value\ndef g():\n first, second = f()\n", "value", "second", "[1]"},
		{"Python nested", ".py", "def f():\n return ('safe', (other, value))\ndef g():\n first, (second, third) = f()\n", "value", "third", "[1 1]"},
		{"JavaScript array", ".js", "function f(){return ['safe',value];} function g(){const [first,second]=f();}", "value", "second", "[1]"},
		{"TypeScript nested", ".ts", "function f(){return ['safe',[other,value]] as const;} function g(){const [first,[second,third]]=f();}", "value", "third", "[1 1]"},
		{"CSharp tuple", ".cs", "class C{(string,string) F(){return (\"safe\",value);} void G(){(first,second)=F();}}", "value", "second", "[1]"},
		{"CSharp declaration", ".cs", "class C{(string,string) F(){return (\"safe\",value);} void G(){var (first,second)=F();}}", "value", "second", "[1]"},
		{"PHP array", ".php", "<?php function f(){return ['safe',$value];} function g(){[$first,$second]=f();}", "$value", "$second", "[1]"},
		{"PHP list", ".php", "<?php function f(){return ['safe',$value];} function g(){list($first,$second)=f();}", "$value", "$second", "[1]"},
		{"Rust tuple", ".rs", "fn f()->(&str,&str){return (\"safe\",value);} fn g(){let (first,second)=f();}", "value", "second", "[1]"},
		{"Rust tail tuple", ".rs", "fn f()->(&str,&str){(\"safe\",value)} fn g(){let (first,second)=f();}", "value", "second", "[1]"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var returned, received []string
			for _, operation := range sourceBindingFacts(t, test.extension, test.source) {
				for _, value := range operation.ProjectedReturns {
					if value.Expression.Text == test.value {
						returned = append(returned, fmt.Sprintf("%d:%v", value.ReturnPosition, value.ValuePath))
					}
				}
				for _, value := range operation.Results {
					if value.Target.Text == test.target {
						received = append(received, fmt.Sprintf("%d:%v", value.ReturnPosition, value.ValuePath))
					}
				}
			}
			want := "0:" + test.path
			if strings.Join(returned, "\n") != want || strings.Join(received, "\n") != want {
				t.Fatalf("returned=%v received=%v, want %s", returned, received, want)
			}
		})
	}
}

// TestUnknownProjectionShapesRejectPartialPaths prevents holes, unpacking and defaults from shifting projection indices.
func TestUnknownProjectionShapesRejectPartialPaths(t *testing.T) {
	for _, test := range []struct{ name, extension, source string }{
		{"Python starred return", ".py", "def f():\n return (value, *other)\n"},
		{"Python starred target", ".py", "first, *second = f()\n"},
		{"JavaScript hole", ".js", "function f(){return [value,,other];}"},
		{"JavaScript target hole", ".js", "const [first,,second]=f();"},
		{"JavaScript rest target", ".js", "const [first,...second]=f();"},
		{"JavaScript default", ".js", "const [first,second='safe']=f();"},
		{"PHP keyed array", ".php", "<?php function f(){return ['key'=>$value];}"},
		{"PHP target hole", ".php", "<?php [$first,,$second]=f();"},
		{"Rust repeat array", ".rs", "fn f(){[value;3]}"},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, operation := range sourceBindingFacts(t, test.extension, test.source) {
				if len(operation.ProjectedReturns) != 0 {
					t.Fatalf("unknown shape acquired projected returns: %+v", operation.ProjectedReturns)
				}
				for _, result := range operation.Results {
					if len(result.ValuePath) != 0 {
						t.Fatalf("unknown target acquired a partial path: %+v", result)
					}
				}
			}
		})
	}
}
