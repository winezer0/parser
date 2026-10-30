package tsmgr

import "testing"

// TestKotlinJumpReturnSlots separates plain returns from labelled and non-return jumps.
func TestKotlinJumpReturnSlots(t *testing.T) {
	for _, test := range []struct {
		name, statement string
		want            int
	}{
		{"return", "return value", 1},
		{"labelled", "return@run value", 0},
		{"throw", "throw value", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			facts := sourceBindingFacts(t, ".kt", "fun run(value: String) { "+test.statement+" }\n")
			for _, fact := range facts {
				if fact.Text != test.statement {
					continue
				}
				if len(fact.Returns) != test.want {
					t.Fatalf("return slots=%+v want=%d", fact.Returns, test.want)
				}
				return
			}
			t.Fatal("jump operation missing")
		})
	}
}

// TestKotlinLambdaReturnOwnership prevents nonlocal and labelled returns from claiming a nearest-lambda result.
func TestKotlinLambdaReturnOwnership(t *testing.T) {
	for _, test := range []struct {
		name, source string
		want         int
	}{
		{"nonlocal", "fun outer(value: String) { run { return value } }", 0},
		{"labelled", "fun outer(value: String) { run { return@run value } }", 0},
		{"nested function", "fun outer(value: String) { fun local(): String { return value } }", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			count := 0
			for _, fact := range sourceBindingFacts(t, ".kt", test.source) {
				if fact.Type == "jump_expression" {
					count += len(fact.Returns)
				}
			}
			if count != test.want {
				t.Fatalf("return slots=%d want=%d", count, test.want)
			}
		})
	}
}
