package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractFunctionShape tests function shape extraction (parameters, return type, generics)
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

	// Check parameter nodes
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

	// Check generic parameter nodes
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

	// Check return type edges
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

// TestLanguage tests language name
func TestLanguage(t *testing.T) {
	extractor := NewJavaExtractor()
	if extractor.Language() != "java" {
		t.Errorf("expected language 'java', got %s", extractor.Language())
	}
}

// TestExtensions tests file extensions
func TestExtensions(t *testing.T) {
	extractor := NewJavaExtractor()
	exts := extractor.Extensions()
	if len(exts) != 1 || exts[0] != ".java" {
		t.Errorf("expected extensions ['.java'], got %v", exts)
	}
}

// TestExtractORM tests ORM detection (@Entity/@Table)
func TestExtractORM(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		expectORM bool
	}{
		{
			name: "class with @Entity annotation",
			src: `@Entity
public class User {
    @Id
    private Long id;
}`,
			expectORM: true,
		},
		{
			name: "class with @Entity and @Table annotations",
			src: `@Entity
@Table(name = "users")
public class User {
    @Id
    private Long id;
}`,
			expectORM: true,
		},
		{
			name: "regular class (no ORM annotation)",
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

// TestExtractSpringConfig tests Spring configuration detection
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

	// Check if there is a type node with spring_config_keys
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

// TestExtractAnonymousClass tests anonymous class extraction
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
