package rust

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractFunction Tests function extraction
func TestExtractFunction(t *testing.T) {
	src := []byte(`fn get_user(id: i32) -> String {
    String::from("user")
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "get_user" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'get_user' not found")
	}
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(1) {
		t.Fatalf("expected arg count 1, got %#v", funcNode.ArgCount)
	}
	params, ok := funcNode.Meta[basetypes.MetaParams].([]string)
	if !ok || len(params) != 1 || params[0] != "id" {
		t.Fatalf("unexpected params meta: %#v", funcNode.Meta[basetypes.MetaParams])
	}
	if funcNode.Meta[basetypes.MetaReturnType] != "String" {
		t.Fatalf("expected return_type String, got %#v", funcNode.Meta[basetypes.MetaReturnType])
	}
	assertRustTypeShapeTargetKind(t, result.Edges, funcNode.ID, basetypes.EdgeReturns, "String")
	assertRustTypeShapeTargetKind(t, result.Edges, "", basetypes.EdgeTypedAs, "i32")
}

func assertRustTypeShapeTargetKind(t *testing.T, edges []*basetypes.Edge, from string, kind basetypes.EdgeKind, name string) {
	t.Helper()
	for _, edge := range edges {
		if edge == nil || edge.Kind != kind {
			continue
		}
		if from != "" && edge.From != from {
			continue
		}
		if strings.Contains(edge.To, "::[type]::["+name+"]") {
			return
		}
		if strings.Contains(edge.To, "::[function]::["+name+"]") {
			t.Fatalf("%s target %q must use KindType, not KindFunction", kind, edge.To)
		}
	}
	t.Fatalf("expected %s target type %q", kind, name)
}

// TestExtractStruct Tests struct extraction
func TestExtractStruct(t *testing.T) {
	src := []byte(`struct User {
    name: String,
    age: u32,
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var structNode *basetypes.Node
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			structNode = n
		}
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
		}
	}
	if structNode == nil {
		t.Fatal("expected struct node 'User' not found")
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}
	if fieldNode.Meta[basetypes.MetaReceiver] != "User" {
		t.Fatalf("expected field receiver User, got %#v", fieldNode.Meta[basetypes.MetaReceiver])
	}
	if fieldNode.Meta[basetypes.MetaFieldType] != "String" {
		t.Fatalf("expected field_type String, got %#v", fieldNode.Meta[basetypes.MetaFieldType])
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == fieldNode.ID {
			return
		}
	}
	t.Fatal("expected member_of edge for field not found")
}

// TestExtractEnum Tests enum extraction
func TestExtractEnum(t *testing.T) {
	src := []byte(`enum Color {
    Red,
    Green,
    Blue,
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	var variantNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Color" {
			enumNode = n
		}
		if n.Kind == basetypes.KindEnumMember && n.Name == "Red" {
			variantNode = n
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum node 'Color' not found")
	}
	if variantNode == nil {
		t.Fatal("expected variant node 'Red' not found")
	}
	if variantNode.Meta[basetypes.MetaReceiver] != "Color" {
		t.Fatalf("expected variant receiver Color, got %#v", variantNode.Meta[basetypes.MetaReceiver])
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == variantNode.ID {
			return
		}
	}
	t.Fatal("expected member_of edge for variant not found")
}

// TestExtractTrait Tests trait extraction
func TestExtractTrait(t *testing.T) {
	src := []byte(`trait Readable {
    fn read(&self) -> String;
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var traitNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Readable" {
			traitNode = n
			break
		}
	}
	if traitNode == nil {
		t.Fatal("expected trait node 'Readable' not found")
	}
}

// TestExtractUse Tests use import extraction
func TestExtractUse(t *testing.T) {
	src := []byte(`use std::collections::HashMap;

fn main() {
    let map = HashMap::new();
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var useNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindImport {
			useNode = n
			break
		}
	}
	if useNode == nil {
		t.Fatal("expected use node not found")
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "std::collections" || result.ImportBindingFacts[0].ImportedName != "HashMap" {
		t.Fatalf("unexpected import binding facts: %#v", result.ImportBindingFacts)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeImports {
			return
		}
	}
	t.Fatal("expected use imports edge not found")
}

func TestExtractExternalModuleDeclaration(t *testing.T) {
	extractor := NewRustExtractor()
	result, err := extractor.Extract("main.rs", []byte("mod alpha;\nfn main() { alpha::run(); }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := basetypes.ImportBindingFact{
		RawImportPath: "alpha", ImportPath: "alpha", LocalName: "alpha",
		UnitHint:  basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule, LogicalPath: "alpha", DisplayName: "alpha"},
		StartLine: 1, StartCol: 0, BindingKind: basetypes.ImportBindingKindNamespace,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved,
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0] != want {
		t.Fatalf("external module binding = %#v, want %#v", result.ImportBindingFacts, want)
	}
}

func TestExtractUseAlias(t *testing.T) {
	src := []byte(`use crate::model::User as Account;

fn build() {
    Account::new();
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "crate::model" || result.ImportBindingFacts[0].LocalName != "Account" {
		t.Fatalf("unexpected aliased import binding facts: %#v", result.ImportBindingFacts)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindImport && node.Name == "Account" {
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeImports && edge.Alias == "Account" {
					return
				}
			}
			t.Fatal("expected aliased use edge not found")
		}
	}
	t.Fatal("expected aliased use node not found")
}

// TestExtractConst Tests constant extraction
func TestExtractConst(t *testing.T) {
	src := []byte(`const MAX_SIZE: usize = 1024;
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var constNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindConstant && n.Name == "MAX_SIZE" {
			constNode = n
			break
		}
	}
	if constNode == nil {
		t.Fatal("expected const node 'MAX_SIZE' not found")
	}
}

// TestLanguage Tests language name
func TestLanguage(t *testing.T) {
	extractor := NewRustExtractor()
	if extractor.Language() != "rust" {
		t.Errorf("expected language 'rust', got %s", extractor.Language())
	}
}

func TestExtractTracingInfoEvent(t *testing.T) {
	src := []byte(`fn handle() {
    info!("user logged in");
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundEvent bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaLevel] == "info" && n.Meta[basetypes.MetaMessage] == "user logged in" {
			foundEvent = true
			break
		}
	}
	if !foundEvent {
		t.Fatal("expected KindEvent node with level=info and message='user logged in' not found")
	}

	var foundEmits bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits {
			foundEmits = true
			break
		}
	}
	if !foundEmits {
		t.Fatal("expected EdgeEmits edge for tracing event not found")
	}
}

func TestExtractConsoleMacroCall(t *testing.T) {
	result, err := NewRustExtractor().Extract("test.rs", []byte(`fn main() {
    println!("noise");
}
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.NodeKind == basetypes.KindFunction && target.Name == "println" &&
			target.SystemLayer == basetypes.SystemLayerStdlib && target.PkgName == rustStdPackage && target.Language == basetypes.LanguageRust {
			return
		}
	}
	t.Fatal("expected println! to emit a synthetic stdlib call")
}

func TestExtractTracingErrorEvent(t *testing.T) {
	src := []byte(`fn process() {
    error!("failed to process: {}", err);
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundEvent bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaLevel] == "error" && n.Name == "log.error" {
			foundEvent = true
			break
		}
	}
	if !foundEvent {
		t.Fatal("expected KindEvent node with level=error not found")
	}
}

func TestExtractChannelSendEvent(t *testing.T) {
	src := []byte(`fn publish(tx: Sender<String>) {
    tx.send("hello");
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundEmits bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits {
			foundEmits = true
			break
		}
	}
	if !foundEmits {
		t.Fatal("expected EdgeEmits edge for channel send not found")
	}
}

func TestExtractChannelRecvEvent(t *testing.T) {
	src := []byte(`fn consume(rx: Receiver<String>) {
    rx.recv();
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundListens bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeListensOn {
			foundListens = true
			break
		}
	}
	if !foundListens {
		t.Fatal("expected EdgeListensOn edge for channel recv not found")
	}
}

func TestExtractIndexRead(t *testing.T) {
	src := []byte(`fn get() -> i32 {
    let map: HashMap<String, i32> = HashMap::new();
    let val = map["key"];
    val
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads {
			foundRead = true
			break
		}
	}
	if !foundRead {
		t.Fatal("expected EdgeReads for map index read")
	}
}

func TestExtractIndexWrite(t *testing.T) {
	src := []byte(`fn set() {
    let map: HashMap<String, i32> = HashMap::new();
    map["key"] = 42;
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundWrite bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeWrites {
			foundWrite = true
			break
		}
	}
	if !foundWrite {
		t.Fatal("expected EdgeWrites for map index write")
	}
}

// TestExtensions Tests file extensions
func TestExtensions(t *testing.T) {
	extractor := NewRustExtractor()
	exts := extractor.Extensions()
	if len(exts) != 1 || exts[0] != ".rs" {
		t.Errorf("expected extensions ['.rs'], got %v", exts)
	}
}

func TestRustAxumRoute(t *testing.T) {
	src := []byte(`use axum::Router;

async fn handler() -> &'static str { "hello" }

#[tokio::main]
async fn main() {
    let app = Router::new().route("/users", axum::routing::get(handler));
}
`)
	result, err := NewRustExtractor().Extract("main.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkAxum {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Axum route event")
	}
	hasProvides := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeProvides {
			hasProvides = true
			break
		}
	}
	if !hasProvides {
		t.Fatal("expected EdgeProvides for Axum route handler")
	}
}

func TestRustActixRoute(t *testing.T) {
	src := []byte(`use actix_web::get;

fn handler() -> &'static str { "hello" }
`)
	result, err := NewRustExtractor().Extract("main.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = result
}

func TestRustActixRouteRegistrationDoesNotEmitCall(t *testing.T) {
	result, err := NewRustExtractor().Extract("main.rs", []byte(`use actix_web::get;

#[get("/users")]
async fn handler() -> &'static str { "ok" }`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls {
			t.Fatalf("Actix route registration emitted EdgeCalls: %#v", edge)
		}
	}
}

func TestRustActixResourceRoute(t *testing.T) {
	result, err := NewRustExtractor().Extract("main.rs", []byte(`use actix_web::{web, App};

fn handler() -> &'static str { "ok" }
fn configure(cfg: &mut web::ServiceConfig) {
    cfg.service(web::resource("/users").route(web::get().to(handler)));
}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkActix && node.Meta[basetypes.MetaHTTPMethod] == "GET" {
			return
		}
	}
	t.Fatal("missing Actix resource route")
}
