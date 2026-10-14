package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCSharpNamespaceUsingAliasDoesNotLeak(t *testing.T) {
	src := []byte(`namespace First {
    using WorkerAlias = App.Core.Worker;
    public class FirstCaller {
        public void CallFirst() { WorkerAlias.Run(); }
        public void CallShadow(WorkerAlias WorkerAlias) { WorkerAlias.Run(); }
        public void CallLocalShadow() {
            App.Core.Worker WorkerAlias = new App.Core.Worker();
            WorkerAlias.Run();
        }
    }
}

namespace Second {
    public class SecondCaller {
        public void CallSecond() { WorkerAlias.Run(); }
    }
}
`)
	result, err := NewCSharpExtractor().Extract("alias-scope.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "CallFirst" || node.Name == "CallSecond" || node.Name == "CallShadow" || node.Name == "CallLocalShadow") {
			owners[node.Name] = node.ID
		}
	}
	if owners["CallFirst"] == "" || owners["CallSecond"] == "" || owners["CallShadow"] == "" || owners["CallLocalShadow"] == "" {
		t.Fatalf("missing caller methods: %#v", owners)
	}
	seen := map[string]map[string]any{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && (edge.From == owners["CallFirst"] || edge.From == owners["CallSecond"] || edge.From == owners["CallShadow"] || edge.From == owners["CallLocalShadow"]) {
			seen[edge.From] = edge.Meta
		}
	}
	if got := seen[owners["CallFirst"]][basetypes.MetaReceiverType]; got != "Worker" {
		t.Fatalf("alias receiver in declaring namespace = %#v, want Worker", got)
	}
	if got := seen[owners["CallSecond"]][basetypes.MetaReceiverType]; got == "Worker" {
		t.Fatalf("namespace-scoped alias leaked to sibling namespace: %#v", seen[owners["CallSecond"]])
	}
	if got := seen[owners["CallShadow"]][basetypes.MetaImportLocalName]; got != "" {
		t.Fatalf("parameter shadowing was classified as import alias use: %#v", seen[owners["CallShadow"]])
	}
	if got := seen[owners["CallLocalShadow"]][basetypes.MetaImportLocalName]; got != "" {
		t.Fatalf("local shadowing was classified as import alias use: %#v", seen[owners["CallLocalShadow"]])
	}
}

// TestCSharpUsingEvidenceRequiresNamespaceBoundary avoids classifying lookalike namespaces as platform imports.
func TestCSharpUsingEvidenceRequiresNamespaceBoundary(t *testing.T) {
	for _, tc := range []struct {
		text, path, alias string
		module            basetypes.ModuleClass
	}{
		{"using System.Text;", "System.Text", "", basetypes.ModuleStandardLibrary},
		{"global using Alias = Microsoft.Extensions;", "Microsoft.Extensions", "Alias", basetypes.ModuleStandardLibrary},
		{"using Systematic.Tools;", "Systematic.Tools", "", basetypes.ModuleUnknown},
		{"using Microsoftish.Tools;", "Microsoftish.Tools", "", basetypes.ModuleUnknown},
		{"using Local;", "Local", "", basetypes.ModuleUnknown},
	} {
		t.Run(tc.text, func(t *testing.T) {
			got := parseCSharpUsing(tc.text)
			if got.path != tc.path || got.alias != tc.alias || got.source != tc.module {
				t.Errorf("using=%+v", got)
			}
		})
	}
	for _, text := range []string{"", "using ;", "using Alias = ;"} {
		if got := parseCSharpUsing(text); got.path != "" {
			t.Errorf("incomplete using=%+v", got)
		}
	}
	if csharpImportLeafName(" ") != "" || resolveCSharpTypeReference(" ", nil) != "" {
		t.Fatal("empty import produced type evidence")
	}
	if got := resolveCSharpTypeReference("Alias<Item>", csharpAliasMap{"Alias": "Domain.Factory"}); got != "Domain.Factory" {
		t.Fatalf("generic alias=%s", got)
	}
}
