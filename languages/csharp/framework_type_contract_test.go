package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp/framework"
)

// TestCSharpDbSetEntityRequiresExactGenericType rejects similarly named or nested container types.
func TestCSharpDbSetEntityRequiresExactGenericType(t *testing.T) {
	for _, tc := range []struct{ typ, want string }{
		{"DbSet<Entity>", "Entity"}, {"Microsoft.EntityFrameworkCore.DbSet<Domain.Entity>", "Domain.Entity"},
		{"DbSetCache<Entity>", ""}, {"List<DbSet<Entity>>", ""}, {"DbSet", ""}, {"DbSet<>", ""}, {"DbSet<Entity", ""},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			if got := framework.DbSetEntityType(tc.typ); got != tc.want {
				t.Errorf("entity=%q want=%q", got, tc.want)
			}
		})
	}
}

// TestCSharpEFCoreRejectsLookalikeProperty preserves only explicit DbSet entity relationships.
func TestCSharpEFCoreRejectsLookalikeProperty(t *testing.T) {
	const source = `using Microsoft.EntityFrameworkCore;
class Database : DbContext {
 public DbSet<Entity> Entities { get; set; }
 public DbSetCache<Fake> Cache { get; set; }
 public List<DbSet<Fake>> Nested { get; set; }
 public string Label { get; set; }
}
class Entity {}
class Fake {}`
	result, err := NewCSharpExtractor().Extract("db.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeConsumes || edge.Meta[basetypes.MetaDbContext] != "Database" {
			continue
		}
		if edge.Meta[basetypes.MetaEntityType] != "Entity" {
			t.Errorf("false entity=%v", edge.Meta)
		}
		seen = true
	}
	if !seen {
		t.Fatal("missing DbSet entity relationship")
	}
}
