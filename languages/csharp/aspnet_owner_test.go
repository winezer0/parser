package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCSharpAspNetSameLineActionsKeepRouteOwners(t *testing.T) {
	const source = `using Microsoft.AspNetCore.Mvc;
[ApiController]
public class Routes {
    [HttpGet("/first")] public string First() => ""; [HttpPost("/second")] public string Second() => "";
}
`
	result, err := NewCSharpExtractor().Extract("Routes.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners, routes := map[string]string{}, map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "First" || node.Name == "Second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkASPNet {
			routes[node.Name] = node.ID
		}
	}
	got := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		for path, routeID := range routes {
			if edge.To == routeID {
				got[path] = edge.From
			}
		}
	}
	if got["/first"] != owners["First"] || got["/second"] != owners["Second"] {
		t.Fatalf("route owners=%v, want first=%s second=%s", got, owners["First"], owners["Second"])
	}
}

func TestCSharpAzureSameLineTriggersKeepMethodOwners(t *testing.T) {
	const source = `using Microsoft.Azure.Functions.Worker;
public class Functions {
    public string First([HttpTrigger(AuthorizationLevel.Function, "get", Route = "first")] object req) => ""; public string Second([HttpTrigger(AuthorizationLevel.Function, "post", Route = "second")] object req) => "";
}
`
	result, err := NewCSharpExtractor().Extract("Functions.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners, routes := map[string]string{}, map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "First" || node.Name == "Second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaRouterFrameworkProof] == "azure_functions_http_trigger" {
			routes[node.Name] = node.ID
		}
	}
	got := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		for path, routeID := range routes {
			if edge.To == routeID {
				got[path] = edge.From
			}
		}
	}
	if got["/first"] != owners["First"] || got["/second"] != owners["Second"] {
		t.Fatalf("route owners=%v, want first=%s second=%s", got, owners["First"], owners["Second"])
	}
}
