package framework_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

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
			extractor := java.NewJavaExtractor()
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
	extractor := java.NewJavaExtractor()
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
