package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestNestJS_DispatchUseGuards(t *testing.T) {
	src := []byte(`@Controller("cats")
export class CatsController {
  @UseGuards(AuthGuard)
  findAll() {}
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "findAll" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'findAll' not found")
	}
	var dispatchEdge *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == methodNode.ID {
			dispatchEdge = edge
			break
		}
	}
	if dispatchEdge == nil {
		t.Fatal("expected EdgeCalls from findAll method not found")
	}
	if !strings.Contains(dispatchEdge.To, "canActivate") {
		t.Fatalf("expected To containing canActivate, got %s", dispatchEdge.To)
	}
	if dispatchEdge.ArgCount == nil || *dispatchEdge.ArgCount != 1 {
		t.Fatalf("expected ArgCount 1, got %#v", dispatchEdge.ArgCount)
	}
	if dispatchEdge.Meta == nil {
		t.Fatal("expected meta on dispatch edge")
	}
	rcv, _ := dispatchEdge.Meta[basetypes.MetaReceiverType].(string)
	if rcv != "AuthGuard" {
		t.Fatalf("expected receiver_type AuthGuard, got %s", rcv)
	}
	dec, _ := dispatchEdge.Meta[basetypes.MetaDispatchDecorator].(string)
	if dec != "UseGuards" {
		t.Fatalf("expected dispatch_decorator UseGuards, got %s", dec)
	}
}

func TestNestJS_DispatchMultipleGuards(t *testing.T) {
	src := []byte(`@Controller("cats")
export class CatsController {
  @UseGuards(AuthGuard, RolesGuard)
  findAll() {}
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "findAll" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'findAll' not found")
	}
	dispatchCount := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == methodNode.ID {
			dispatchCount++
			if !strings.Contains(edge.To, "canActivate") {
				t.Fatalf("expected To containing canActivate, got %s", edge.To)
			}
			if edge.ArgCount == nil || *edge.ArgCount != 1 {
				t.Fatalf("expected ArgCount 1, got %#v", edge.ArgCount)
			}
		}
	}
	if dispatchCount != 2 {
		t.Fatalf("expected 2 dispatch EdgeCalls, got %d", dispatchCount)
	}
}

func TestNestJS_DispatchUseInterceptors(t *testing.T) {
	src := []byte(`@Controller("cats")
export class CatsController {
  @UseInterceptors(LoggingInterceptor)
  findAll() {}
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "findAll" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'findAll' not found")
	}
	var dispatchEdge *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == methodNode.ID {
			dispatchEdge = edge
			break
		}
	}
	if dispatchEdge == nil {
		t.Fatal("expected EdgeCalls from findAll method not found")
	}
	if !strings.Contains(dispatchEdge.To, "intercept") {
		t.Fatalf("expected To containing intercept, got %s", dispatchEdge.To)
	}
	if dispatchEdge.ArgCount == nil || *dispatchEdge.ArgCount != 2 {
		t.Fatalf("expected ArgCount 2, got %#v", dispatchEdge.ArgCount)
	}
}

func TestNestJS_DispatchUseFilters(t *testing.T) {
	src := []byte(`@Controller("cats")
export class CatsController {
  @UseFilters(HttpExceptionFilter)
  findAll() {}
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "findAll" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'findAll' not found")
	}
	var dispatchEdge *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == methodNode.ID {
			dispatchEdge = edge
			break
		}
	}
	if dispatchEdge == nil {
		t.Fatal("expected EdgeCalls from findAll method not found")
	}
	if !strings.Contains(dispatchEdge.To, "catch") {
		t.Fatalf("expected To containing catch, got %s", dispatchEdge.To)
	}
	if dispatchEdge.ArgCount == nil || *dispatchEdge.ArgCount != 2 {
		t.Fatalf("expected ArgCount 2, got %#v", dispatchEdge.ArgCount)
	}
}

func TestNestJS_DispatchUsePipes(t *testing.T) {
	src := []byte(`@Controller("cats")
export class CatsController {
  @UsePipes(ValidationPipe)
  findAll() {}
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "findAll" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'findAll' not found")
	}
	var dispatchEdge *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == methodNode.ID {
			dispatchEdge = edge
			break
		}
	}
	if dispatchEdge == nil {
		t.Fatal("expected EdgeCalls from findAll method not found")
	}
	if !strings.Contains(dispatchEdge.To, "transform") {
		t.Fatalf("expected To containing transform, got %s", dispatchEdge.To)
	}
	if dispatchEdge.ArgCount == nil || *dispatchEdge.ArgCount != 2 {
		t.Fatalf("expected ArgCount 2, got %#v", dispatchEdge.ArgCount)
	}
}

func TestNestJS_NoDispatchForNonNestDecorator(t *testing.T) {
	src := []byte(`export class MyService {
  @CustomDecorator()
  doSomething() {}
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "doSomething" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'doSomething' not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == methodNode.ID {
			t.Fatalf("unexpected EdgeCalls from non-NestJS decorated method")
		}
	}
	var annotated *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeAnnotated && edge.From == methodNode.ID {
			annotated = edge
			break
		}
	}
	if annotated == nil {
		t.Fatal("expected EdgeAnnotated for custom decorator")
	}
	if strings.HasPrefix(annotated.To, "UNRS::") {
		t.Fatalf("expected resolved annotation target, got %q", annotated.To)
	}
	if !strings.Contains(annotated.To, "[CustomDecorator]") {
		t.Fatalf("expected CustomDecorator annotation target, got %q", annotated.To)
	}
}
