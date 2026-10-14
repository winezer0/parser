package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTypeORMEntityRequiresImportEvidence checks entity identity and table evidence.
func TestTypeORMEntityRequiresImportEvidence(t *testing.T) {
	cases := []struct {
		name, source, table string
	}{
		{"aliased string", `import { Entity as Model } from "typeorm"; @Model("users") class User {}`, "users"},
		{"multiline decorator", `import { Entity as Model } from "typeorm";
@Model("users")
class User {}`, "users"},
		{"exported decorated class", `import { Entity as Model } from "typeorm";
@Model("users")
export class User {}`, "users"},
		{"object name", `import { Entity } from "typeorm"; @Entity({name: "accounts"}) class Account {}`, "accounts"},
		{"quoted object name", `import { Entity } from "typeorm"; @Entity({"name": "quoted_accounts"}) class Account {}`, "quoted_accounts"},
		{"escaped table string", `import { Entity } from "typeorm"; @Entity("users\u005farchive") class Account {}`, ""},
		{"spread overrides name", `import { Entity } from "typeorm"; declare const options: {name: string}; @Entity({name: "wrong", ...options}) class Account {}`, ""},
		{"name overrides spread", `import { Entity } from "typeorm"; declare const options: {name: string}; @Entity({...options, name: "accounts"}) class Account {}`, "accounts"},
		{"dynamic key after name", `import { Entity } from "typeorm"; declare const key: string; @Entity({name: "wrong", [key]: "other"}) class Account {}`, ""},
		{"convention", `import { Entity } from "typeorm"; @Entity() class UserAccount {}`, "user_account"},
		{"empty options", `import { Entity } from "typeorm"; @Entity({}) class URLRecord {}`, "url_record"},
		{"dynamic object name", `import { Entity } from "typeorm"; @Entity({name: TABLE}) class User {}`, ""},
		{"other package", `import { Entity } from "./local"; @Entity("wrong") class User {}`, ""},
		{"dynamic name", `import { Entity } from "typeorm"; @Entity(TABLE) class User {}`, ""},
		{"shadowed import", `import { Entity } from "typeorm";
{ const Entity = (_name: string) => (_target: unknown) => {};
  @Entity("wrong") class User {}
}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractor().Extract("model.ts", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var tables int
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeModelsTable {
					continue
				}
				tables++
				if edge.Meta[basetypes.MetaTableName] != tc.table {
					t.Fatalf("table = %v, want %q", edge.Meta[basetypes.MetaTableName], tc.table)
				}
				found := false
				for _, node := range result.Nodes {
					if node.Kind == basetypes.KindTable && node.ID == edge.To && node.Name == tc.table {
						found = true
					}
				}
				if !found {
					t.Fatalf("missing table node for %q", tc.table)
				}
			}
			if tc.table == "" && tables != 0 {
				t.Fatalf("unexpected table facts: %d", tables)
			}
			if tc.table != "" && tables != 1 {
				t.Fatalf("table facts = %d, want 1", tables)
			}
		})
	}
}

// TestTypeORMSharedTableKeepsTwoModelEdges checks table node deduplication.
func TestTypeORMSharedTableKeepsTwoModelEdges(t *testing.T) {
	src := []byte(`import { Entity } from 'typeorm';
@Entity('shared') class First {}
@Entity('shared') class Second {}`)
	result, err := NewTypeScriptExtractor().Extract("shared-model.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	tableID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindTable && node.Name == "shared" {
			if tableID != "" {
				t.Fatal("duplicate shared table node")
			}
			tableID = node.ID
		}
	}
	if tableID == "" {
		t.Fatal("missing shared table node")
	}
	owners := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeModelsTable || edge.To != tableID {
			continue
		}
		owner := basetypes.ToNodeFromID(edge.From).Name
		owners[owner] = true
	}
	if len(owners) != 2 || !owners["First"] || !owners["Second"] {
		t.Fatalf("shared table owners = %v, want First and Second", owners)
	}
}
