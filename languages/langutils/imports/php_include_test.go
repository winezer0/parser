package imports

import "testing"

func TestEvaluatePHPStaticIncludeExpression(t *testing.T) {
	tests := []struct {
		name, expression, currentFile, want string
		anchored                            bool
	}{
		{name: "dir concat", expression: `__DIR__ . '/cmd_exec/InterfaceImpl.php'`, currentFile: "FuncCall.php", want: "./cmd_exec/InterfaceImpl.php", anchored: true},
		{name: "nested dir concat", expression: `__DIR__ . '/../common/VulnChild.php'`, currentFile: "cmd_exec/SubClassTest.php", want: "cmd_exec/../common/VulnChild.php", anchored: true},
		{name: "dirname file", expression: `dirname(__FILE__) . '/config.php'`, currentFile: "src/main.php", want: "src/config.php", anchored: true},
		{name: "dirname levels", expression: `dirname(__DIR__, 2) . DIRECTORY_SEPARATOR . 'config.php'`, currentFile: "src/deep/main.php", want: "./config.php", anchored: true},
		{name: "plain relative", expression: `'config.php'`, currentFile: "src/main.php", want: "config.php"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, anchored, ok := evaluatePHPStaticIncludeExpression(test.expression, test.currentFile)
			if !ok || got != test.want || anchored != test.anchored {
				t.Fatalf("evaluate = (%q, %v, %v), want (%q, %v, true)", got, anchored, ok, test.want, test.anchored)
			}
		})
	}
}

func TestEvaluatePHPStaticIncludeExpressionRejectsDynamicInput(t *testing.T) {
	for _, expression := range []string{`$base . '/file.php'`, `"$base/file.php"`, `realpath('file.php')`} {
		if _, _, ok := evaluatePHPStaticIncludeExpression(expression, "main.php"); ok {
			t.Fatalf("expected dynamic expression %q to be rejected", expression)
		}
	}
}

func TestEvaluatePHPIncludePathClassification(t *testing.T) {
	value, anchored, ok := evaluatePHPStaticIncludeExpression(`__DIR__ . '/local.php'`, `C:\\workspace\\main.php`)
	if !ok || !anchored || value != "C:/workspace/local.php" {
		t.Fatalf("anchored absolute source = (%q, %v, %v)", value, anchored, ok)
	}
	value, anchored, ok = evaluatePHPStaticIncludeExpression(`'/etc/config.php'`, "main.php")
	if !ok || anchored || value != "/etc/config.php" {
		t.Fatalf("literal absolute include = (%q, %v, %v)", value, anchored, ok)
	}
}
