package python

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPythonSQLAlchemyTableName(t *testing.T) {
	src := []byte(`from sqlalchemy import Column, Integer, String
from sqlalchemy.orm import DeclarativeBase

class Base(DeclarativeBase):
    pass

class User(Base):
    __tablename__ = "users"
    id = Column(Integer, primary_key=True)
    name = Column(String)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("models.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var tableNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable {
			tableNode = n
			break
		}
	}
	if tableNode == nil {
		t.Fatal("expected KindTable node for SQLAlchemy model")
	}
	if tableNode.Name != "users" {
		t.Fatalf("expected table name 'users', got %s", tableNode.Name)
	}
	if tableNode.Meta == nil || tableNode.Meta[basetypes.MetaSource] != "python-orm" {
		t.Fatalf("expected source=python-orm meta on table node")
	}

	var modelEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeModelsTable && strings.Contains(e.From, "User") {
			modelEdge = true
			if e.Meta[basetypes.MetaORM] != "sqlalchemy" {
				t.Fatalf("expected orm=sqlalchemy, got %v", e.Meta[basetypes.MetaORM])
			}
			if e.Meta[basetypes.MetaTableName] != "users" {
				t.Fatalf("expected table_name=users, got %v", e.Meta[basetypes.MetaTableName])
			}
			break
		}
	}
	if !modelEdge {
		t.Fatal("expected EdgeModelsTable from User to users table")
	}
}

func TestPythonSQLAlchemyConventionTableName(t *testing.T) {
	src := []byte(`from sqlalchemy.orm import DeclarativeBase

class Base(DeclarativeBase):
    pass

class BlogPost(Base):
    id = Column(Integer, primary_key=True)
    title = Column(String)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("models.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var tableNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable {
			tableNode = n
			break
		}
	}
	if tableNode == nil {
		t.Fatal("expected KindTable node for SQLAlchemy model without explicit __tablename__")
	}
	if tableNode.Name != "blog_posts" {
		t.Fatalf("expected convention table name 'blog_posts', got %s", tableNode.Name)
	}
}

func TestPythonDjangoTableName(t *testing.T) {
	src := []byte(`from django.db import models

class Article(models.Model):
    title = models.CharField(max_length=100)

    class Meta:
        db_table = "articles"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("models.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var tableNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable {
			tableNode = n
			break
		}
	}
	if tableNode == nil {
		t.Fatal("expected KindTable node for Django model")
	}
	if tableNode.Name != "articles" {
		t.Fatalf("expected table name 'articles', got %s", tableNode.Name)
	}

	var modelEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeModelsTable && strings.Contains(e.From, "Article") {
			modelEdge = true
			if e.Meta[basetypes.MetaORM] != "django" {
				t.Fatalf("expected orm=django, got %v", e.Meta[basetypes.MetaORM])
			}
			break
		}
	}
	if !modelEdge {
		t.Fatal("expected EdgeModelsTable from Article to articles table")
	}
}

func TestPythonNonORMClassNoTable(t *testing.T) {
	src := []byte(`class Helper:
    def greet(self) -> str:
        return "hello"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("helper.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable {
			t.Fatal("unexpected KindTable node for non-ORM class")
		}
	}
}

func TestPythonAbstractBaseNoTable(t *testing.T) {
	src := []byte(`from sqlalchemy.orm import DeclarativeBase

class Base(DeclarativeBase):
    pass
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("base.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable {
			t.Fatal("unexpected KindTable node for abstract Base class")
		}
	}
}
