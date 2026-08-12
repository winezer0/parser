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
