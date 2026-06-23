package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractUseImports(t *testing.T) {
	tests := []struct {
		name         string
		src          []byte
		path         string
		alias        string
		importType   string
		importedName string
	}{
		{name: "alias use", src: []byte("<?php\nuse App\\Services\\Mailer as MailAlias;"), path: "App\\Services\\Mailer", alias: "MailAlias", importType: basetypes.ImportTypeModule, importedName: "Mailer"},
		{name: "function use", src: []byte("<?php\nuse function App\\Helpers\\slugify;"), path: "App\\Helpers\\slugify", alias: "", importType: "function", importedName: "slugify"},
		{name: "const use", src: []byte("<?php\nuse const App\\Config\\APP_ENV;"), path: "App\\Config\\APP_ENV", alias: "", importType: "const", importedName: "APP_ENV"},
		{name: "group use first member", src: []byte("<?php\nuse App\\Http\\{Request, Response as Resp};"), path: "App\\Http\\Request", alias: "", importType: basetypes.ImportTypeModule, importedName: "Request"},
		{name: "group use aliased member", src: []byte("<?php\nuse App\\Http\\{Request, Response as Resp};"), path: "App\\Http\\Response", alias: "Resp", importType: basetypes.ImportTypeModule, importedName: "Response"},
		{name: "group function use", src: []byte("<?php\nuse function App\\Helpers\\{slugify, sanitize as clean};"), path: "App\\Helpers\\sanitize", alias: "clean", importType: "function", importedName: "sanitize"},
		{name: "group const use", src: []byte("<?php\nuse const App\\Config\\{APP_ENV, APP_DEBUG as DEBUG};"), path: "App\\Config\\APP_DEBUG", alias: "DEBUG", importType: "const", importedName: "APP_DEBUG"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewPHPExtractor()
			result, err := extractor.Extract("test.php", tt.src)
			if err != nil {
				t.Fatal(err)
			}
			var matchedNode *basetypes.Node
			for _, n := range result.Nodes {
				if n.Kind != basetypes.KindImport || n.Meta[basetypes.MetaPath] != tt.path {
					continue
				}
				matchedNode = n
				break
			}
			if matchedNode == nil {
				t.Fatalf("expected import node path=%s not found", tt.path)
			}
			if tt.alias != "" && matchedNode.Meta[basetypes.MetaAlias] != tt.alias {
				t.Fatalf("expected alias %s, got %v", tt.alias, matchedNode.Meta[basetypes.MetaAlias])
			}
			for _, e := range result.Edges {
				if e.Kind != basetypes.EdgeImports {
					continue
				}
				toNode := basetypes.ParseToNode(e.To)
				if toNode.Name != tt.importedName || toNode.ImportType != tt.importType {
					continue
				}
				return
			}
			t.Fatalf("expected import edge importedName=%s importType=%s not found", tt.importedName, tt.importType)
		})
	}
}

func TestExtractClass(t *testing.T) {
	src := []byte(`<?php
class User {
    private string $name;
    
    public function getName(): string {
        return $this->name;
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var classNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			classNode = n
			break
		}
	}
	if classNode == nil {
		t.Fatal("expected class node 'User' not found")
	}
}

func TestExtractMethod(t *testing.T) {
	src := []byte(`<?php
class User {
    public function getName(): string {
        return "user";
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getName" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'getName' not found")
	}
	if methodNode.ArgCount == nil || *methodNode.ArgCount != 0 {
		t.Fatalf("expected method arg count 0, got %#v", methodNode.ArgCount)
	}
}

func TestExtractFunctionArgCount(t *testing.T) {
	src := []byte(`<?php
function loadUser($id, $active) {
    return $id;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "loadUser" {
			if node.ArgCount == nil || *node.ArgCount != 2 {
				t.Fatalf("expected function arg count 2, got %#v", node.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected function node 'loadUser' not found")
}

func TestExtractTopLevelCall(t *testing.T) {
	src := []byte(`<?php
function greet($name) {
    return "Hello " . $name;
}

function run() {
    greet("World");
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls {
			continue
		}
		if string(e.From) != string(runFunc.ID) {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		if toNode.Name != "greet" {
			continue
		}
		foundCall = true
		if e.ArgCount == nil || *e.ArgCount != 1 {
			t.Fatalf("expected call edge arg count 1, got %#v", e.ArgCount)
		}
	}
	if !foundCall {
		t.Fatal("expected call edge from 'run' to 'greet' not found")
	}
}

func TestExtractMethodCall(t *testing.T) {
	src := []byte(`<?php
class User {
    public function getName() {
        return "user";
    }

    public function greet($salute, $name) {
        return $salute . " " . $name;
    }
}

function run() {
    $u = new User();
    $u->getName();
    $u->greet("Hello", "World");
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundGetName, foundGreet bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || string(e.From) != string(runFunc.ID) {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		// 成员方法调用的方法名在 Method 字段中
		methodName := toNode.Method
		if methodName == "" {
			methodName = toNode.Name
		}
		switch methodName {
		case "getName":
			foundGetName = true
			if e.ArgCount == nil || *e.ArgCount != 0 {
				t.Fatalf("expected getName call edge arg count 0, got %#v", e.ArgCount)
			}
		case "greet":
			foundGreet = true
			if e.ArgCount == nil || *e.ArgCount != 2 {
				t.Fatalf("expected greet call edge arg count 2, got %#v", e.ArgCount)
			}
		}
	}
	if !foundGetName {
		t.Fatal("expected call edge to 'getName' not found")
	}
	if !foundGreet {
		t.Fatal("expected call edge to 'greet' not found")
	}
}

func TestExtractStaticCall(t *testing.T) {
	src := []byte(`<?php
class MathHelper {
    public static function add($a, $b, $c) {
        return $a + $b + $c;
    }
}

function run() {
    MathHelper::add(1, 2, 3);
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || string(e.From) != string(runFunc.ID) {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		methodName := toNode.Method
		if methodName == "" {
			methodName = toNode.Name
		}
		if methodName == "add" && e.ArgCount != nil && *e.ArgCount == 3 {
			foundCall = true
		}
	}
	if !foundCall {
		t.Fatal("expected static call edge from 'run' to 'MathHelper::add' with arg count 3 not found")
	}
}

func TestExtractNewCall(t *testing.T) {
	src := []byte(`<?php
class User {
    public function __construct($name, $age) {
    }
}

function run() {
    $u = new User("Alice", 30);
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || string(e.From) != string(runFunc.ID) {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		if toNode.Name == "User" && e.ArgCount != nil && *e.ArgCount == 2 {
			foundCall = true
			break
		}
	}
	if !foundCall {
		t.Fatal("expected new call edge from 'run' to 'User' with arg count 2 not found")
	}
}

func TestExtractMethodBodyCalls(t *testing.T) {
	src := []byte(`<?php
class User {
    public function getName() {
        return $this->format("user");
    }

    private function format($value) {
        return trim($value);
    }
}

function trim($str) {
    return $str;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	// getName 方法体内部有 $this->format("user") 调用
	var getNameNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getName" {
			getNameNode = n
			break
		}
	}
	if getNameNode == nil {
		t.Fatal("expected method node 'getName' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || string(e.From) != string(getNameNode.ID) {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		methodName := toNode.Method
		if methodName == "" {
			methodName = toNode.Name
		}
		if methodName == "format" && e.ArgCount != nil && *e.ArgCount == 1 {
			foundCall = true
			break
		}
	}
	if !foundCall {
		t.Fatal("expected call edge from 'getName' to 'format' with arg count 1 not found")
	}
}

func TestExtractInterface(t *testing.T) {
	src := []byte(`<?php
interface Reader {
    public function read(): string;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Reader" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'Reader' not found")
	}
}

// TestPhpDocFunctionTypeEdges 测试 PHPDoc @param 和 @return 类型边
func TestPhpDocFunctionTypeEdges(t *testing.T) {
	src := []byte(`<?php
/**
 * Calculate the total price.
 *
 * @param float $price The unit price
 * @param int $quantity The quantity
 * @return float The total price
 */
function calculateTotal($price, $quantity) {
    return $price * $quantity;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "calculateTotal" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'calculateTotal' not found")
	}

	// 查找从函数发出的 TypedAs 边（指向 float 和 int）
	var typedAsEdges []*basetypes.Edge
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs && string(e.From) == string(funcNode.ID) {
			typedAsEdges = append(typedAsEdges, e)
		}
	}
	if len(typedAsEdges) < 2 {
		t.Fatalf("expected at least 2 TypedAs edges from function, got %d", len(typedAsEdges))
	}
	// 验证 @param float
	var foundFloat, foundInt bool
	for _, e := range typedAsEdges {
		toNode := basetypes.ParseToNode(e.To)
		if toNode.Name == "float" {
			foundFloat = true
		}
		if toNode.Name == "int" {
			foundInt = true
		}
	}
	if !foundFloat {
		t.Fatal("expected TypedAs edge to 'float' (from @param float $price)")
	}
	if !foundInt {
		t.Fatal("expected TypedAs edge to 'int' (from @param int $quantity)")
	}

	// 查找从函数发出的 References 边（指向 @return 类型）
	var foundReturnRef bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReferences && string(e.From) == string(funcNode.ID) {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "float" {
				foundReturnRef = true
				break
			}
		}
	}
	if !foundReturnRef {
		t.Fatal("expected References edge from function to 'float' (from @return float)")
	}
}

// TestPhpDocMethodTypeEdges 测试方法 PHPDoc 类型边
func TestPhpDocMethodTypeEdges(t *testing.T) {
	src := []byte(`<?php
class Calculator {
    /**
     * Add two numbers.
     *
     * @param int $a First number
     * @param int $b Second number
     * @return int The sum
     */
    public function add($a, $b) {
        return $a + $b;
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "add" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'add' not found")
	}

	var typedAsCount int
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs && string(e.From) == string(methodNode.ID) {
			typedAsCount++
		}
	}
	if typedAsCount < 1 {
		t.Fatalf("expected at least 1 TypedAs edge from method, got %d", typedAsCount)
	}
}

func TestExtractFieldRead(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $x = $u->name;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReads || string(e.From) != string(runFunc.ID) {
			continue
		}
		// $u = new User() 解析后, $u 的类型为 User => 边目标应为 unresolved::User.name
		if string(e.To) == string(basetypes.MakeToNodeUNRESOLVED("User.name").ToNodeID()) && e.Meta[basetypes.MetaReceiverType] == "User" {
			foundRead = true
			break
		}
	}
	if !foundRead {
		t.Fatal("expected reads edge from 'run' to 'unresolved::User.name' with receiver_type=User not found")
	}
}

func TestExtractFieldWrite(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $u->name = "Alice";
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundWrite bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeWrites || string(e.From) != string(runFunc.ID) {
			continue
		}
		// $u = new User() 解析后, $u 的类型为 User => 边目标应为 unresolved::User.name
		if string(e.To) == string(basetypes.MakeToNodeUNRESOLVED("User.name").ToNodeID()) && e.Meta[basetypes.MetaReceiverType] == "User" {
			foundWrite = true
			break
		}
	}
	if !foundWrite {
		t.Fatal("expected writes edge from 'run' to 'unresolved::User.name' with receiver_type=User not found")
	}
}

func TestExtractFieldReadWithTypeEnv(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $x = $u->name;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReads || string(e.From) != string(runFunc.ID) {
			continue
		}
		// $u = new User() => tenv["$u"] = "User" => 应解析到 unresolved::User.name
		if string(e.To) == string(basetypes.MakeToNodeUNRESOLVED("User.name").ToNodeID()) && e.Meta[basetypes.MetaReceiverType] == "User" {
			foundRead = true
			break
		}
	}
	if !foundRead {
		t.Fatal("expected reads edge from 'run' to 'unresolved::User.name' with receiver_type=User not found")
	}
}

func TestExtractFieldWriteWithTypeEnv(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $u->name = "Alice";
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundWrite bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeWrites || string(e.From) != string(runFunc.ID) {
			continue
		}
		if string(e.To) == string(basetypes.MakeToNodeUNRESOLVED("User.name").ToNodeID()) && e.Meta[basetypes.MetaReceiverType] == "User" {
			foundWrite = true
			break
		}
	}
	if !foundWrite {
		t.Fatal("expected writes edge from 'run' to 'unresolved::User.name' with receiver_type=User not found")
	}
}

func TestExtractFieldReadInsideMethod(t *testing.T) {
	src := []byte(`<?php
class User {
    private string $name;

    public function getName() {
        return $this->name;
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var getNameNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getName" {
			getNameNode = n
			break
		}
	}
	if getNameNode == nil {
		t.Fatal("expected method node 'getName' not found")
	}

	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReads || string(e.From) != string(getNameNode.ID) {
			continue
		}
		if string(e.To) == string(basetypes.MakeToNodeUNRESOLVED("$this.name").ToNodeID()) {
			foundRead = true
			break
		}
	}
	if !foundRead {
		t.Fatalf("expected reads edge from 'getName' to 'unresolved::$this.name'")
	}
}

func TestExtractFieldBothReadAndWrite(t *testing.T) {
	src := []byte(`<?php
class User {
    public string $name;
}

function run() {
    $u = new User();
    $u->name = "Alice";
    $x = $u->name;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var runFunc *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			runFunc = n
			break
		}
	}
	if runFunc == nil {
		t.Fatal("expected function node 'run' not found")
	}

	var foundWrite, foundRead bool
	for _, e := range result.Edges {
		if string(e.From) != string(runFunc.ID) {
			continue
		}
		if e.Kind == basetypes.EdgeWrites && string(e.To) == string(basetypes.MakeToNodeUNRESOLVED("User.name").ToNodeID()) {
			foundWrite = true
		}
		if e.Kind == basetypes.EdgeReads && string(e.To) == string(basetypes.MakeToNodeUNRESOLVED("User.name").ToNodeID()) {
			foundRead = true
		}
	}
	if !foundWrite {
		t.Fatal("expected writes edge not found")
	}
	if !foundRead {
		t.Fatal("expected reads edge not found")
	}
}

// TestPhpDocPropertyVar 测试属性 @var 类型边
func TestPhpDocPropertyVar(t *testing.T) {
	src := []byte(`<?php
class User {
    /**
     * @var string $name
     */
    private string $name;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}

	var foundTypedAs bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs && string(e.From) == string(fieldNode.ID) {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "string" {
				foundTypedAs = true
				break
			}
		}
	}
	if !foundTypedAs {
		t.Fatal("expected TypedAs edge from field 'name' to 'string' (from @var string)")
	}
}

// TestLaravelRouteGet 测试 Laravel Route::get 路由检测
func TestLaravelRouteGet(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\UserController;

Route::get('/users', 'UserController@index');
`)
	result, err := NewPHPExtractor().Extract("web.php", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := string(e.To)
			if contains(to, "UserController") && contains(to, "index") {
				found = true
				if e.Meta == nil || e.Meta["via"] != "laravel.route" {
					t.Fatalf("expected via=laravel.route, got %v", e.Meta["via"])
				}
				if e.Meta == nil || e.Meta["route_method"] != "get" {
					t.Fatalf("expected route_method=get, got %v", e.Meta["route_method"])
				}
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls to UserController::index from Route::get")
	}
}

// TestLaravelRoutePost 测试 Laravel Route::post 路由检测
func TestLaravelRoutePost(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\PostController;

Route::post('/posts', 'PostController@store');
`)
	result, err := NewPHPExtractor().Extract("web.php", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls && contains(string(e.To), "PostController") && contains(string(e.To), "store") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls to PostController::store from Route::post")
	}
}

// TestLaravelRouteResource 测试 Laravel Route::resource 路由检测
func TestLaravelRouteResource(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\PhotoController;

Route::resource('/photos', 'PhotoController');
`)
	result, err := NewPHPExtractor().Extract("web.php", src)
	if err != nil {
		t.Fatal(err)
	}
	resourceActions := []string{"index", "create", "store", "show", "edit", "update", "destroy"}
	for _, action := range resourceActions {
		found := false
		for _, e := range result.Edges {
			if e.Kind == basetypes.EdgeCalls && contains(string(e.To), "PhotoController") && contains(string(e.To), action) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected EdgeCalls for resource action %s", action)
		}
	}
}

// TestLaravelRouteNoMatch 测试非路由调用不误报
func TestLaravelRouteNoMatch(t *testing.T) {
	src := []byte(`<?php

$result = Calculator::add(1, 2);
`)
	result, err := NewPHPExtractor().Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			if e.Meta != nil && e.Meta["via"] == "laravel.route" {
				t.Fatalf("unexpected laravel.route edge for non-Route call: %s", e.To)
			}
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsStr(s, substr)
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestExtractTrait(t *testing.T) {
	src := []byte(`<?php
trait Loggable {
    public function log($msg) {
        echo $msg;
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var traitNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Loggable" {
			traitNode = n
			break
		}
	}
	if traitNode == nil {
		t.Fatal("expected trait node 'Loggable' not found")
	}
}

func TestExtractNamespace(t *testing.T) {
	src := []byte(`<?php
namespace App\Services;

class UserService {
    public function find() {}
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var classNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "UserService" {
			classNode = n
			break
		}
	}
	if classNode == nil {
		t.Fatal("expected class node 'UserService' under namespace not found")
	}
}

func TestExtractRequireInclude(t *testing.T) {
	src := []byte(`<?php
require_once 'config.php';
include 'helpers.php';
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}
	var importCount int
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports {
			importCount++
		}
	}
	if importCount < 2 {
		t.Fatalf("expected at least 2 import edges (require+include), got %d", importCount)
	}
}

func TestExtractPhpEnum(t *testing.T) {
	src := []byte(`<?php
enum Status {
    case Active;
    case Inactive;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Status" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum type node 'Status' not found")
	}
}
