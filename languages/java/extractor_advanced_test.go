package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractFunctionShape 测试函数形状提取（参数、返回类型、泛型）
func TestExtractFunctionShape(t *testing.T) {
	src := []byte(`public class GenericService<T> {
    public <E> List<E> process(List<E> input, String name) {
        return null;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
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
			result, err := extractor.Extract("test.java", []byte(tt.src), nil)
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
	result, err := extractor.Extract("test.java", src, nil)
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
	result, err := extractor.Extract("test.java", src, nil)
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
