package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPyFlaskRouteDetection(t *testing.T) {
	src := []byte(`from flask import Flask
app = Flask(__name__)

@app.route('/users')
def list_users():
    return "ok"

@app.route('/users/<id>')
def get_user(id):
    return "ok"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	var foundHandler bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == "flask" {
			count++
			if handlers, ok := n.Meta[basetypes.MetaRouteHandlers].([]string); ok && len(handlers) == 1 && handlers[0] == "list_users" {
				foundHandler = true
			}
		}
	}
	if count < 2 {
		t.Fatalf("expected at least 2 Flask route nodes, got %d", count)
	}
	if !foundHandler {
		t.Fatal("expected Flask route handler metadata")
	}
}

func TestPyFlaskRouteRegistrationDoesNotEmitCall(t *testing.T) {
	result, err := NewPythonExtractor().Extract("app.py", []byte(`from flask import Flask
app = Flask(__name__)

@app.get('/users')
def list_users():
    return 'ok'`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls && edge.Line == 4 {
			t.Fatalf("Flask route registration emitted EdgeCalls: %#v", edge)
		}
	}
}

func TestPyFlaskRouteMethods(t *testing.T) {
	src := []byte(`from flask import Flask
app = Flask(__name__)

@app.route('/users', methods=['GET', 'POST'])
def users():
    return 'ok'
`)
	result, err := NewPythonExtractor().Extract("app.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"GET": false, "POST": false}
	for _, node := range result.Nodes {
		if node == nil || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFlask || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		if method, _ := node.Meta[basetypes.MetaHTTPMethod].(string); method != "" {
			want[method] = true
		}
	}
	for method, found := range want {
		if !found {
			t.Fatalf("missing Flask %s route", method)
		}
	}
}

func TestPyFlaskBlueprintMountFacts(t *testing.T) {
	plugin := []byte(`from flask import Blueprint
bp = Blueprint('api', __name__)

@bp.route('/users')
def list_users():
    return 'ok'
`)
	result, err := NewPythonExtractor().Extract("routes.py", plugin, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasPyFlaskRoute(result, "/users", "bp") {
		t.Fatal("missing Blueprint route fact")
	}

	main := []byte(`from flask import Flask
from routes import bp
app = Flask(__name__)
app.register_blueprint(bp, url_prefix='/api')
`)
	result, err = NewPythonExtractor().Extract("main.py", main, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasPyFlaskMount(result, "bp", "app", "/api") {
		t.Fatal("missing register_blueprint mount fact")
	}
}

func hasPyFlaskRoute(result *basetypes.ExtractionResult, path, router string) bool {
	for _, node := range result.Nodes {
		if node != nil && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFlask && node.Meta[basetypes.MetaPath] == path && node.Meta[basetypes.MetaRouterSymbol] == router {
			return true
		}
	}
	return false
}

func hasPyFlaskMount(result *basetypes.ExtractionResult, symbol, parent, path string) bool {
	for _, node := range result.Nodes {
		if node == nil || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRouterFact {
			continue
		}
		if node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationMount && node.Meta[basetypes.MetaRouterSymbol] == symbol && node.Meta[basetypes.MetaRouterParent] == parent && node.Meta[basetypes.MetaPath] == path {
			return true
		}
	}
	return false
}

func TestPyFastAPIRouteDetection(t *testing.T) {
	src := []byte(`from fastapi import FastAPI
app = FastAPI()

@app.get('/items')
def list_items():
    return []

@app.post('/items')
def create_item():
    return {}
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("main.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	var foundHandler bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == "fastapi" {
			count++
			if handlers, ok := n.Meta[basetypes.MetaRouteHandlers].([]string); ok && len(handlers) == 1 && handlers[0] == "list_items" {
				foundHandler = true
			}
		}
	}
	if count < 2 {
		t.Fatalf("expected at least 2 FastAPI route nodes, got %d", count)
	}
	if !foundHandler {
		t.Fatal("expected FastAPI route handler metadata")
	}
}

func TestPyFastAPIApiRouteMethods(t *testing.T) {
	src := []byte(`from fastapi import FastAPI
app = FastAPI()

@app.api_route('/items', methods=['GET', 'POST'])
def items():
    return []
`)
	result, err := NewPythonExtractor().Extract("main.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"GET": false, "POST": false}
	for _, node := range result.Nodes {
		if node == nil || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFastAPI || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		if method, _ := node.Meta[basetypes.MetaHTTPMethod].(string); method != "" {
			want[method] = true
		}
	}
	for method, found := range want {
		if !found {
			t.Fatalf("missing FastAPI api_route %s route", method)
		}
	}
}

func TestPyFastAPIRouterMountFacts(t *testing.T) {
	plugin := []byte(`from fastapi import APIRouter
router = APIRouter()

@router.get('/users')
def list_users():
    return []
`)
	result, err := NewPythonExtractor().Extract("routes.py", plugin, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasPyFastAPIRoute(result, "/users", "router") {
		t.Fatal("missing APIRouter route fact")
	}

	main := []byte(`from fastapi import FastAPI
from routes import router
app = FastAPI()
app.include_router(router, prefix='/api')
`)
	result, err = NewPythonExtractor().Extract("main.py", main, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasPyFastAPIMount(result, "router", "app", "/api") {
		t.Fatal("missing include_router mount fact")
	}
}

func TestPyFastAPIWebSocketRoute(t *testing.T) {
	result, err := NewPythonExtractor().Extract("main.py", []byte(`from fastapi import FastAPI
app = FastAPI()

@app.websocket("/ws")
async def websocket_endpoint(websocket):
    pass
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindWebSocket && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastAPI {
			if node.StartLine <= 0 || node.EndLine != node.StartLine {
				t.Fatalf("FastAPI WebSocket location = %d-%d, want a valid single-line location", node.StartLine, node.EndLine)
			}
			return
		}
	}
	t.Fatal("missing FastAPI WebSocket route")
}

func TestPyDjangoRESTFrameworkRouterRoutes(t *testing.T) {
	result, err := NewPythonExtractor().Extract("urls.py", []byte(`from rest_framework.routers import DefaultRouter
from rest_framework.viewsets import ViewSet
from rest_framework.viewsets import ModelViewSet

class UserViewSet(ViewSet):
    def list(self, request): pass
    def retrieve(self, request, pk=None): pass
    def destroy(self, request, pk=None): pass

class OrderViewSet(ModelViewSet):
    pass

router = DefaultRouter()
router.register("users", UserViewSet)
router.register("orders", OrderViewSet)
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"GET:/users": false, "GET:/users/{p1}": false, "DELETE:/users/{p1}": false,
		"POST:/orders": false, "DELETE:/orders/{p1}": false}
	for _, node := range result.Nodes {
		if node == nil || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkDjango || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		key := node.Meta[basetypes.MetaHTTPMethod].(string) + ":" + node.Meta[basetypes.MetaPath].(string)
		if _, ok := want[key]; ok {
			want[key] = true
		}
	}
	for key, found := range want {
		if !found {
			t.Fatalf("missing DRF route %s", key)
		}
	}
}

func TestPyDjangoChannelsWebSocketRoutes(t *testing.T) {
	src := []byte(`from channels.routing import ProtocolTypeRouter, URLRouter
from django.urls import re_path
from . import consumers

websocket_urlpatterns = [
    re_path(r"ws/chat/$", consumers.ChatConsumer.as_asgi()),
]

application = ProtocolTypeRouter({"websocket": URLRouter(websocket_urlpatterns)})
`)
	result, err := NewPythonExtractor().Extract("routing.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node == nil || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindWebSocket {
			continue
		}
		if node.Meta[basetypes.MetaFramework] == basetypes.FrameworkDjango && node.Meta[basetypes.MetaPath] == "ws/chat/$" {
			if node.StartLine <= 0 || node.EndLine != node.StartLine {
				t.Fatalf("Django Channels WebSocket location = %d-%d, want a valid single-line location", node.StartLine, node.EndLine)
			}
			return
		}
	}
	t.Fatal("missing Django Channels WebSocket route")
}

func hasPyFastAPIRoute(result *basetypes.ExtractionResult, path, router string) bool {
	for _, node := range result.Nodes {
		if node != nil && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastAPI && node.Meta[basetypes.MetaPath] == path && node.Meta[basetypes.MetaRouterSymbol] == router && node.StartLine > 0 && node.EndLine == node.StartLine {
			return true
		}
	}
	return false
}

func hasPyFastAPIMount(result *basetypes.ExtractionResult, symbol, parent, path string) bool {
	for _, node := range result.Nodes {
		if node == nil || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRouterFact {
			continue
		}
		if node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationMount && node.Meta[basetypes.MetaRouterSymbol] == symbol && node.Meta[basetypes.MetaRouterParent] == parent && node.Meta[basetypes.MetaPath] == path {
			if node.StartLine <= 0 || node.EndLine != node.StartLine {
				return false
			}
			return true
		}
	}
	return false
}

func TestPyDjangoRouteDetection(t *testing.T) {
	src := []byte(`from django.urls import path
from . import views

urlpatterns = [
    path('users/', views.list_users),
    path('users/<int:pk>/', views.user_detail),
]
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("urls.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == "django" {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("expected at least 2 Django route nodes, got %d", count)
	}
}

func TestPyCeleryTaskDetection(t *testing.T) {
	src := []byte(`from celery import Celery
app = Celery('tasks')

@app.task
def send_email():
    pass
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("tasks.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == "celery" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Celery task event node")
	}
}

func TestPyNoFramework(t *testing.T) {
	src := []byte(`def helper():
    return 42
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("helper.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent {
			t.Fatalf("unexpected event node for non-framework file: %s", n.Name)
		}
	}
}
