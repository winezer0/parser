package php

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter/php"
)

func TestSymfonyRouteAttribute(t *testing.T) {
	src := []byte(`<?php
use Symfony\Component\Routing\Annotation\Route;

class UserController
{
    #[Route('/users', name: 'user_list')]
    public function list(): void {}

    #[Route('/users/{id}', methods: ['GET'])]
    public function show(int $id): void {}
}
`)
	lang := php.GetLanguage()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		t.Fatal(err)
	}
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "UserController.php", Kind: basetypes.KindFile,
		Name: "UserController.php", FilePath: "UserController.php",
	}
	result.AddNode(node)
	result.FileFactIndex = basetypes.BuildFileFactIndexWithSourceAndRoot(result, src, tree.RootNode())
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "UserController.php", FileID: "UserController.php", Language: basetypes.LanguagePHP, Result: result})
	NewPhpHandler().emitSymfonyRoutes(src, "UserController.php", em)

	var count int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkSymfony {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("expected at least 2 Symfony route events, got %d", count)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls {
			t.Fatalf("Symfony route registration emitted EdgeCalls: %#v", edge)
		}
	}
}

func TestSymfonyRoutePath(t *testing.T) {
	src := []byte(`<?php
use Symfony\Component\Routing\Annotation\Route;

class ApiController
{
    #[Route('/api/items')]
    public function getItems(): void {}
}
`)
	lang := php.GetLanguage()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		t.Fatal(err)
	}
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "ApiController.php", Kind: basetypes.KindFile,
		Name: "ApiController.php", FilePath: "ApiController.php",
	}
	result.AddNode(node)
	result.FileFactIndex = basetypes.BuildFileFactIndexWithSourceAndRoot(result, src, tree.RootNode())
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "ApiController.php", FileID: "ApiController.php", Language: basetypes.LanguagePHP, Result: result})
	NewPhpHandler().emitSymfonyRoutes(src, "ApiController.php", em)

	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkSymfony {
			path, ok := n.Meta[basetypes.MetaPath].(string)
			if ok && path == "/api/items" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected Symfony route event with path '/api/items'")
	}
}

func TestSymfonyRouteNoAttribute(t *testing.T) {
	src := []byte(`<?php
class PlainController
{
    public function index(): void {}
}
`)
	lang := php.GetLanguage()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		t.Fatal(err)
	}
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "PlainController.php", Kind: basetypes.KindFile,
		Name: "PlainController.php", FilePath: "PlainController.php",
	}
	result.AddNode(node)
	result.FileFactIndex = basetypes.BuildFileFactIndexWithSourceAndRoot(result, src, tree.RootNode())
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "PlainController.php", FileID: "PlainController.php", Language: basetypes.LanguagePHP, Result: result})
	NewPhpHandler().emitSymfonyRoutes(src, "PlainController.php", em)

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkSymfony {
			t.Fatal("no symfony.route edge expected for class without Route attributes")
		}
	}
}

func TestSymfonyFullAttributeName(t *testing.T) {
	src := []byte(`<?php
class ProductController
{
    #[\Symfony\Component\Routing\Annotation\Route('/products')]
    public function list(): void {}
}
`)
	lang := php.GetLanguage()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		t.Fatal(err)
	}
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "ProductController.php", Kind: basetypes.KindFile,
		Name: "ProductController.php", FilePath: "ProductController.php",
	}
	result.AddNode(node)
	result.FileFactIndex = basetypes.BuildFileFactIndexWithSourceAndRoot(result, src, tree.RootNode())
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "ProductController.php", FileID: "ProductController.php", Language: basetypes.LanguagePHP, Result: result})
	NewPhpHandler().emitSymfonyRoutes(src, "ProductController.php", em)

	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkSymfony {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Symfony route event with full FQCN attribute name")
	}
}

func TestSymfonyDoctrineEntity(t *testing.T) {
	src := []byte(`<?php
use Doctrine\ORM\Mapping as ORM;

#[ORM\Entity]
#[ORM\Table(name: 'app_users')]
class User
{
    #[ORM\Column(type: 'integer')]
    private int $id;
}
`)
	lang := php.GetLanguage()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		t.Fatal(err)
	}
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "User.php", Kind: basetypes.KindFile,
		Name: "User.php", FilePath: "User.php",
	}
	result.AddNode(node)
	result.FileFactIndex = basetypes.BuildFileFactIndexWithSourceAndRoot(result, src, tree.RootNode())
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "User.php", FileID: "User.php", Language: basetypes.LanguagePHP, Result: result})
	NewPhpHandler().emitSymfonyDoctrineEntities(tree.RootNode(), src, "User.php", em)

	t.Logf("result nodes: %d", len(result.Nodes))
	for _, n := range result.Nodes {
		t.Logf("  node: kind=%s name=%s id=%s meta=%v", n.Kind, n.Name, n.ID, n.Meta)
	}
	for _, e := range result.Edges {
		t.Logf("  edge: from=%s to=%s kind=%s meta=%v", e.From, e.To, e.Kind, e.Meta)
	}

	var tableFound bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable && n.Name == "app_users" {
			tableFound = true
			break
		}
	}
	if !tableFound {
		t.Fatal("expected KindTable node with name 'app_users'")
	}

	var modelEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeModelsTable && e.Meta[basetypes.MetaORM] == "doctrine" {
			modelEdge = true
			break
		}
	}
	if !modelEdge {
		t.Fatal("expected EdgeModelsTable with orm=doctrine")
	}
}

func TestSymfonyDoctrineEntityConventionTable(t *testing.T) {
	src := []byte(`<?php
use Doctrine\ORM\Mapping as ORM;

#[ORM\Entity]
class BlogPost
{
    #[ORM\Column(type: 'string')]
    private string $title;
}
`)
	lang := php.GetLanguage()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		t.Fatal(err)
	}
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "BlogPost.php", Kind: basetypes.KindFile,
		Name: "BlogPost.php", FilePath: "BlogPost.php",
	}
	result.AddNode(node)
	result.FileFactIndex = basetypes.BuildFileFactIndexWithSourceAndRoot(result, src, tree.RootNode())
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "BlogPost.php", FileID: "BlogPost.php", Language: basetypes.LanguagePHP, Result: result})
	NewPhpHandler().emitSymfonyDoctrineEntities(tree.RootNode(), src, "BlogPost.php", em)

	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable && strings.EqualFold(n.Name, "blog_posts") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected KindTable with convention name 'blog_posts'")
	}
}

func TestSymfonyDoctrineNoEntity(t *testing.T) {
	src := []byte(`<?php
class NotAnEntity
{
    private string $name;
}
`)
	lang := php.GetLanguage()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		t.Fatal(err)
	}
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "NotAnEntity.php", Kind: basetypes.KindFile,
		Name: "NotAnEntity.php", FilePath: "NotAnEntity.php",
	}
	result.AddNode(node)
	result.FileFactIndex = basetypes.BuildFileFactIndexWithSourceAndRoot(result, src, tree.RootNode())
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "NotAnEntity.php", FileID: "NotAnEntity.php", Language: basetypes.LanguagePHP, Result: result})
	NewPhpHandler().emitSymfonyDoctrineEntities(tree.RootNode(), src, "NotAnEntity.php", em)

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable {
			t.Fatal("expected no KindTable for non-entity class")
		}
	}
}
