package java

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractInterfaceMethods tests interface method listing
// TestExtractFieldReads tests field read edges
func TestExtractFieldReads(t *testing.T) {
	src := []byte(`public class User {
    private String name;
    public String getName() {
        return this.name;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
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
			if e.Meta != nil && e.Meta[basetypes.MetaReceiverType] == "User" {
				foundRead = true
				break
			}
		}
	}
	if !foundRead {
		t.Fatal("expected EdgeReads to field 'name' with receiver_type=User")
	}
}

// TestExtractFieldWrites tests field write edges
func TestExtractFieldWrites(t *testing.T) {
	src := []byte(`public class User {
    private String name;
    public void setName(String n) {
        this.name = n;
    }
}

`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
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
			if e.Meta != nil && e.Meta[basetypes.MetaReceiverType] == "User" {
				foundWrite = true
				break
			}
		}
	}
	if !foundWrite {
		t.Fatal("expected EdgeWrites to field 'name' with receiver_type=User")
	}
}

// TestJavaFieldParameterReceiverIsOwnerScoped prevents same-name parameters from crossing methods.
func TestJavaFieldParameterReceiverIsOwnerScoped(t *testing.T) {
	source := []byte(`class A { int x; }
class B { int x; }
class Use {
  int first(A p) { return p.x; }
  int second(B p) { return p.x; }
}`)
	result, err := NewJavaExtractor().Extract("owners.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" {
			fields[node.TypeName] = node.ID
		}
	}
	if fields["A"] == "" || fields["B"] == "" {
		t.Fatalf("missing same-name fields: %#v", fields)
	}
	want := map[int]string{4: fields["A"], 5: fields["B"]}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads {
			continue
		}
		if target, ok := want[edge.Line]; ok {
			seen[edge.Line]++
			if edge.To != target || edge.SourceCol == 0 {
				t.Errorf("line %d field read = %#v, want %q", edge.Line, edge, target)
			}
		}
	}
	if seen[4] != 1 || seen[5] != 1 {
		t.Errorf("scoped field reads = %#v, want one each", seen)
	}
}

// TestExtractFieldAccessOnLocalVar tests field read on local variables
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
	result, err := extractor.Extract("test.java", src, nil)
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
			if e.Meta != nil && e.Meta[basetypes.MetaReceiverType] == "User" {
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
	result, err := extractor.Extract("test.java", src, nil)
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

	methods, ok := ifaceNode.Meta[basetypes.MetaMethods].([]string)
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
	result, err := NewJavaExtractor().Extract("Box.java", src, nil)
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
	result, err := NewJavaExtractor().Extract("Utils.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var foundTParam bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam && n.Name == "T" {
			foundTParam = true
			if n.Meta != nil {
				if bound, ok := n.Meta[basetypes.MetaBound].(string); ok && bound != "" {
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
	result, err := NewJavaExtractor().Extract("Repo.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	foundBound := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam && n.Name == "T" {
			if n.Meta != nil {
				if b, ok := n.Meta[basetypes.MetaBound].(string); ok && strings.Contains(b, "Serializable") {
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
	result, err := NewJavaExtractor().Extract("Pair.java", src, nil)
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
	result, err := NewJavaExtractor().Extract("App.java", src, nil)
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
	result, err := NewJavaExtractor().Extract("Util.java", src, nil)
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
