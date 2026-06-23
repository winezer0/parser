package java

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractClass 测试类提取
func TestExtractClass(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		expectClass string
		expectKind  string
	}{
		{
			name: "简单类",
			src: `public class User {
    private String name;
    
    public String getName() {
        return name;
    }
}`,
			expectClass: "User",
			expectKind:  string(basetypes.KindType),
		},
		{
			name: "带泛型的类",
			src: `public class Container<T> {
    private T value;
}`,
			expectClass: "Container",
			expectKind:  string(basetypes.KindType),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewJavaExtractor()
			result, err := extractor.Extract("test.java", []byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}

			var found bool
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindType && n.Name == tt.expectClass {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected class node '%s' not found", tt.expectClass)
			}
		})
	}
}

// TestExtractMethod 测试方法提取
func TestExtractMethod(t *testing.T) {
	tests := []struct {
		name         string
		src          string
		expectMethod string
	}{
		{
			name: "简单方法",
			src: `public class User {
    public String getName() {
        return "user";
    }
}`,
			expectMethod: "getName",
		},
		{
			name: "带参数的方法",
			src: `public class Calculator {
    public int add(int a, int b) {
        return a + b;
    }
}`,
			expectMethod: "add",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewJavaExtractor()
			result, err := extractor.Extract("test.java", []byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}

			var found bool
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindMethod && n.Name == tt.expectMethod {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected method node '%s' not found", tt.expectMethod)
			}
		})
	}
}

func TestExtractMethodArgCount(t *testing.T) {
	src := []byte(`public class Calculator {
    public int add(int a, int b) {
        return a + b;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "add" {
			if n.ArgCount == nil || *n.ArgCount != 2 {
				t.Fatalf("expected arg count 2, got %#v", n.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected method node 'add' not found")
}

// TestExtractInterface 测试接口提取
func TestExtractInterface(t *testing.T) {
	src := []byte(`public interface Reader {
    void read(byte[] buffer);
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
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

// TestExtractImport 测试导入提取
func TestExtractImport(t *testing.T) {
	src := []byte(`import java.util.List;

public class User {
    private List<String> names;
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	hasImportEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports {
			hasImportEdge = true
			break
		}
	}
	if !hasImportEdge {
		t.Fatal("expected import edge not found")
	}
}

// TestExtractEnum 测试枚举提取
func TestExtractEnum(t *testing.T) {
	src := []byte(`public enum Color {
    RED, GREEN, BLUE
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Color" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum node 'Color' not found")
	}
}

// TestExtractExtends 测试继承边提取
func TestExtractExtends(t *testing.T) {
	src := []byte(`public class Child extends Parent {
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	hasExtendsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeExtends {
			hasExtendsEdge = true
			break
		}
	}
	if !hasExtendsEdge {
		t.Error("expected extends edge not found")
	}
}

// TestExtractImplements 测试实现边提取
func TestExtractImplements(t *testing.T) {
	src := []byte(`public class User implements Serializable {
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	hasImplementsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImplements {
			hasImplementsEdge = true
			break
		}
	}
	if !hasImplementsEdge {
		t.Error("expected implements edge not found")
	}
}

// TestExtractAnnotations 测试注解边提取
func TestExtractAnnotations(t *testing.T) {
	src := []byte(`@RestController
public class UserController {
    
    @GetMapping("/users")
    public List<User> getUsers() {
        return null;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	hasAnnotationEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeAnnotated {
			hasAnnotationEdge = true
			break
		}
	}
	if !hasAnnotationEdge {
		t.Error("expected annotation edge not found")
	}
}

// TestExtractThrows 测试 throws 边提取
func TestExtractThrows(t *testing.T) {
	src := []byte(`public class UserService {
    public void saveUser() throws IOException, SQLException {
        // implementation
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	throwsCount := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeThrows {
			throwsCount++
		}
	}
	if throwsCount < 1 {
		t.Error("expected at least one throws edge")
	}
}

// TestExtractFunctionShape 测试函数形状提取（参数、返回类型、泛型）
func TestExtractFunctionShape(t *testing.T) {
	src := []byte(`public class GenericService<T> {
    public <E> List<E> process(List<E> input, String name) {
        return null;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	// 检查参数节点
	hasParam := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam {
			hasParam = true
			break
		}
	}
	if !hasParam {
		t.Error("expected param node not found")
	}

	// 检查泛型参数节点
	hasGenericParam := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam {
			hasGenericParam = true
			break
		}
	}
	if !hasGenericParam {
		t.Error("expected generic param node not found")
	}

	// 检查返回类型边
	hasReturnEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturns {
			hasReturnEdge = true
			break
		}
	}
	if !hasReturnEdge {
		t.Error("expected returns edge not found")
	}
}

// TestLanguage 测试语言名称
func TestLanguage(t *testing.T) {
	extractor := NewJavaExtractor()
	if extractor.Language() != "java" {
		t.Errorf("expected language 'java', got %s", extractor.Language())
	}
}

// TestExtensions 测试文件扩展名
func TestExtensions(t *testing.T) {
	extractor := NewJavaExtractor()
	exts := extractor.Extensions()
	if len(exts) != 1 || exts[0] != ".java" {
		t.Errorf("expected extensions ['.java'], got %v", exts)
	}
}

// TestExtractORM 测试 ORM 检测（@Entity/@Table）
func TestExtractORM(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		expectORM bool
	}{
		{
			name: "带 @Entity 注解的类",
			src: `@Entity
public class User {
    @Id
    private Long id;
}`,
			expectORM: true,
		},
		{
			name: "带 @Entity 和 @Table 注解的类",
			src: `@Entity
@Table(name = "users")
public class User {
    @Id
    private Long id;
}`,
			expectORM: true,
		},
		{
			name: "普通类（无 ORM 注解）",
			src: `public class User {
    private String name;
}`,
			expectORM: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewJavaExtractor()
			result, err := extractor.Extract("test.java", []byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}

			hasORMEdge := false
			for _, e := range result.Edges {
				if e.Kind == basetypes.EdgeModelsTable {
					hasORMEdge = true
					break
				}
			}
			if hasORMEdge != tt.expectORM {
				t.Errorf("expected ORM edge: %v, got: %v", tt.expectORM, hasORMEdge)
			}
		})
	}
}

// TestExtractSpringConfig 测试 Spring 配置检测
func TestExtractSpringConfig(t *testing.T) {
	src := []byte(`@Service
public class UserService {
    @Value("${database.url}")
    private String dbUrl;
    
    @Value("${app.name:default}")
    private String appName;
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	// 检查是否有类型节点带有 spring_config_keys
	hasSpringConfig := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType {
			if n.Meta != nil {
				if keys, ok := n.Meta[basetypes.MetaSpringConfigKeys].([]string); ok && len(keys) > 0 {
					hasSpringConfig = true
					break
				}
			}
		}
	}
	if !hasSpringConfig {
		t.Error("expected spring_config_keys metadata not found")
	}
}

// TestExtractAnonymousClass 测试匿名类提取
func TestExtractAnonymousClass(t *testing.T) {
	src := []byte(`public class UserService {
    public void process() {
        Runnable r = new Runnable() {
            @Override
            public void run() {
                System.out.println("hello");
            }
        };
    }
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	hasAnonymousClass := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Meta != nil {
			if anon, ok := n.Meta[basetypes.MetaAnonymous].(bool); ok && anon {
				hasAnonymousClass = true
				break
			}
		}
	}
	if !hasAnonymousClass {
		t.Error("expected anonymous class node not found")
	}
}

// TestExtractInterfaceMethods 测试接口方法列表
// TestExtractFieldReads 测试字段读取边
func TestExtractFieldReads(t *testing.T) {
	src := []byte(`public class User {
    private String name;
    public String getName() {
        return this.name;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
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
	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads && e.To == fieldNode.ID {
			if e.Meta != nil && e.Meta["receiver_type"] == "User" {
				foundRead = true
				break
			}
		}
	}
	if !foundRead {
		t.Fatal("expected EdgeReads to field 'name' with receiver_type=User")
	}
}

// TestExtractFieldWrites 测试字段写入边
func TestExtractFieldWrites(t *testing.T) {
	src := []byte(`public class User {
    private String name;
    public void setName(String n) {
        this.name = n;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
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
	var foundWrite bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeWrites && e.To == fieldNode.ID {
			if e.Meta != nil && e.Meta["receiver_type"] == "User" {
				foundWrite = true
				break
			}
		}
	}
	if !foundWrite {
		t.Fatal("expected EdgeWrites to field 'name' with receiver_type=User")
	}
}

// TestExtractFieldAccessOnLocalVar 测试局部变量的字段读取
func TestExtractFieldAccessOnLocalVar(t *testing.T) {
	src := []byte(`public class User {
    public String name;
}
public class Service {
    public void process() {
        User u = new User();
        System.out.println(u.name);
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "name" && n.Meta != nil {
			if r, _ := n.Meta[basetypes.MetaReceiver].(string); r == "User" {
				fieldNode = n
				break
			}
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'User.name' not found")
	}
	var foundRead bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads && e.To == fieldNode.ID {
			if e.Meta != nil && e.Meta["receiver_type"] == "User" {
				foundRead = true
				break
			}
		}
	}
	if !foundRead {
		t.Fatal("expected EdgeReads to User.name via local var with receiver_type=User")
	}
}

func TestExtractInterfaceMethods(t *testing.T) {
	src := []byte(`public interface UserService {
    void saveUser(User user);
    User findUser(Long id);
    void deleteUser(Long id);
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "UserService" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'UserService' not found")
	}

	if ifaceNode.Meta == nil {
		t.Fatal("expected interface meta not found")
	}

	methods, ok := ifaceNode.Meta["methods"].([]string)
	if !ok || len(methods) != 3 {
		t.Errorf("expected 3 methods, got %v", methods)
	}
}

func TestJavaGenericClass(t *testing.T) {
	src := []byte(`class Box<T> {
    private T value;
    public T getValue() { return value; }
    public void setValue(T v) { this.value = v; }
}
`)
	result, err := NewJavaExtractor().Extract("Box.java", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundTParam bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam && n.Name == "T" {
			foundTParam = true
			break
		}
	}
	if !foundTParam {
		t.Fatal("expected KindGenericParam node for T")
	}
}

func TestJavaGenericMethod(t *testing.T) {
	src := []byte(`class Utils {
    public static <T> T identity(T value) { return value; }
}
`)
	result, err := NewJavaExtractor().Extract("Utils.java", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundTParam bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam && n.Name == "T" {
			foundTParam = true
			if n.Meta != nil {
				if bound, ok := n.Meta["bound"].(string); ok && bound != "" {
					t.Fatalf("expected no bound on T, got %s", bound)
				}
			}
			break
		}
	}
	if !foundTParam {
		t.Fatal("expected KindGenericParam node for T on identity method")
	}
}

func TestJavaGenericWithBound(t *testing.T) {
	src := []byte(`import java.io.Serializable;

class Repository<T extends Serializable> {
    private T data;
}
`)
	result, err := NewJavaExtractor().Extract("Repo.java", src)
	if err != nil {
		t.Fatal(err)
	}
	foundBound := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam && n.Name == "T" {
			if n.Meta != nil {
				if b, ok := n.Meta["bound"].(string); ok && strings.Contains(b, "Serializable") {
					foundBound = true
				}
			}
			break
		}
	}
	if !foundBound {
		t.Fatal("expected bound Serializable on generic param T")
	}
}

func TestJavaGenericMultipleParams(t *testing.T) {
	src := []byte(`class Pair<K, V> {
    private K key;
    private V value;
}
`)
	result, err := NewJavaExtractor().Extract("Pair.java", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundK, foundV bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam {
			if n.Name == "K" {
				foundK = true
			}
			if n.Name == "V" {
				foundV = true
			}
		}
	}
	if !foundK || !foundV {
		t.Fatalf("expected generic params K and V, found K=%v V=%v", foundK, foundV)
	}
}

func TestExtractConstructor(t *testing.T) {
	src := []byte(`public class App {
    public App(String name, int version) {
        this.name = name;
    }
    private String name;
}
`)
	result, err := NewJavaExtractor().Extract("App.java", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) == 0 {
		t.Fatal("expected nodes from class with constructor, got none")
	}
}

func TestExtractStaticMethod(t *testing.T) {
	src := []byte(`public class Util {
    public static String format(String input) {
        return input.trim();
    }
}
`)
	result, err := NewJavaExtractor().Extract("Util.java", src)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "format" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected method node 'format' not found")
	}
}
