package declarations_test

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestJavaMethodDocumentationAndVisibility preserves declaration evidence.
func TestJavaMethodDocumentationAndVisibility(t *testing.T) {
	const source = `class Service {
 /** Public entry point. */
 public void serve() {}
 /* Ordinary comment. */
 private void hidden() {}
 protected void extend() {}
}`
	result, err := java.NewJavaExtractor().Extract("Service.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"serve": "public", "hidden": "private", "extend": "protected"}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod {
			continue
		}
		visibility, ok := want[node.Name]
		if !ok {
			continue
		}
		if node.Meta[basetypes.MetaVisibility] != visibility {
			t.Errorf("%s visibility=%v", node.Name, node.Meta[basetypes.MetaVisibility])
		}
		if node.Name == "serve" {
			doc, _ := node.Meta[basetypes.MetaDoc].(string)
			if !strings.Contains(doc, "Public entry point.") {
				t.Errorf("method documentation=%q", doc)
			}
		}
		if node.Name == "hidden" && node.Meta[basetypes.MetaDoc] != nil {
			t.Errorf("ordinary comment became JavaDoc: %v", node.Meta[basetypes.MetaDoc])
		}
		delete(want, node.Name)
	}
	if len(want) != 0 {
		t.Errorf("missing methods %v", want)
	}
}
