package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestNestJS_DispatchUseGuards(t *testing.T) {
	src := []byte(`import { UseGuards } from '@nestjs/common';
@Controller("cats")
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
	if dispatchEdge.ArgCount == nil || !dispatchEdge.ArgCount.Contains(1) {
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
	src := []byte(`import { UseGuards } from '@nestjs/common';
@Controller("cats")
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
			if edge.ArgCount == nil || !edge.ArgCount.Contains(1) {
				t.Fatalf("expected ArgCount 1, got %#v", edge.ArgCount)
			}
		}
	}
	if dispatchCount != 2 {
		t.Fatalf("expected 2 dispatch EdgeCalls, got %d", dispatchCount)
	}
}

func TestNestJS_DispatchUseInterceptors(t *testing.T) {
	src := []byte(`import { UseInterceptors } from '@nestjs/common';
@Controller("cats")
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
	if dispatchEdge.ArgCount == nil || !dispatchEdge.ArgCount.Contains(2) {
		t.Fatalf("expected ArgCount 2, got %#v", dispatchEdge.ArgCount)
	}
}

func TestNestJS_DispatchUseFilters(t *testing.T) {
	src := []byte(`import { UseFilters } from '@nestjs/common';
@Controller("cats")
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
	if dispatchEdge.ArgCount == nil || !dispatchEdge.ArgCount.Contains(2) {
		t.Fatalf("expected ArgCount 2, got %#v", dispatchEdge.ArgCount)
	}
}

func TestNestJS_DispatchUsePipes(t *testing.T) {
	src := []byte(`import { UsePipes } from '@nestjs/common';
@Controller("cats")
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
	if dispatchEdge.ArgCount == nil || !dispatchEdge.ArgCount.Contains(2) {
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

func TestNestJS_ContextAwareDIAndDispatchEdges(t *testing.T) {
	src := []byte(`import { Controller, Inject, Injectable, UseGuards } from "@nestjs/common";

@Injectable()
class CatsService {}

class AuthGuard {
  canActivate(context: unknown) { return true; }
}

@Controller("cats")
class CatsController {
  @Inject("CAT_SERVICE")
  private readonly svc: CatsService;

  @UseGuards(AuthGuard)
  findAll() {}
}

class CatsModule {
  static forRoot() {
    return { providers: [{ provide: "CAT_SERVICE", useClass: CatsService }] };
  }
}
`)
	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{
			Root:        "/workspace",
			RepoPrefix:  "repo-a",
			WorkspaceID: "ws-a",
			ProjectID:   "proj-a",
			ScopeID:     "scope-a",
		},
		Module: &basetypes.ModuleContext{
			Root:       "/workspace/app",
			Language:   basetypes.LanguageTypeScript,
			ModuleName: "app",
		},
	}
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("src/cats.ts", src, pc)
	if err != nil {
		t.Fatal(err)
	}

	assertContextEdge := func(kind basetypes.EdgeKind, name string) *basetypes.Edge {
		t.Helper()
		for _, edge := range result.Edges {
			if edge.Kind != kind || !strings.Contains(edge.To, name) {
				continue
			}
			if !strings.Contains(edge.To, "[ScopeID:scope-a]") {
				t.Fatalf("expected context-aware To for %s, got %s", kind, edge.To)
			}
			if edge.Meta[basetypes.MetaRepoPrefix] != "repo-a" {
				t.Fatalf("expected edge meta repo-a for %s, got %#v", kind, edge.Meta)
			}
			return edge
		}
		t.Fatalf("expected %s edge containing %s", kind, name)
		return nil
	}

	assertContextEdge(basetypes.EdgeConsumes, "CAT_SERVICE")
	assertContextEdge(basetypes.EdgeProvides, "CatsService")
	assertContextEdge(basetypes.EdgeCalls, "canActivate")
	emits := assertContextEdge(basetypes.EdgeEmits, "CAT_SERVICE")
	if strings.HasPrefix(emits.To, basetypes.UnresolvedNodePrefix) {
		t.Fatalf("expected resolved DI event target, got %s", emits.To)
	}

	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Name != "CAT_SERVICE" {
			continue
		}
		if node.RepoPrefix != "repo-a" || node.WorkspaceID != "ws-a" || node.ProjectID != "proj-a" {
			t.Fatalf("expected context-aware DI event node, got %#v", node)
		}
		if node.Meta[basetypes.MetaModuleName] != "app" {
			t.Fatalf("expected module meta on DI event node, got %#v", node.Meta)
		}
		return
	}
	t.Fatal("expected DI event node")
}

func TestNestJS_WebSocketGatewayMessages(t *testing.T) {
	src := []byte(`import { SubscribeMessage, WebSocketGateway } from '@nestjs/websockets';

@WebSocketGateway('chat')
export class ChatGateway {
  @SubscribeMessage('message')
  handleMessage(client: unknown, payload: unknown) { return payload; }
}
`)
	result, err := NewTypeScriptExtractor().Extract("chat.gateway.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node == nil || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindWebSocket {
			continue
		}
		if node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNestJS && node.Meta[basetypes.MetaPath] == "/chat/message" {
			if node.StartLine <= 0 || node.EndLine != node.StartLine {
				t.Fatalf("NestJS WebSocket location = %d-%d, want a valid single-line location", node.StartLine, node.EndLine)
			}
			handlers, _ := node.Meta[basetypes.MetaRouteHandlers].([]string)
			if len(handlers) == 1 && handlers[0] == "handleMessage" {
				return
			}
		}
	}
	t.Fatal("missing NestJS WebSocket gateway message")
}
