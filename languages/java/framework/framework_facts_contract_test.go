package framework_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestJavaFrameworkConfigFacts checks distinct Spring and environment keys.
func TestJavaFrameworkConfigFacts(t *testing.T) {
	src := []byte(`@ConfigurationProperties(prefix = "service")
class Settings {
 @Value("${service.token:unset}") String token;
 String load() { return System.getenv("API_TOKEN"); }
}`)
	result, err := java.NewJavaExtractor().Extract("Settings.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"service.*": false, "service.token": false, "API_TOKEN": false}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindConfigKey {
			continue
		}
		if _, ok := want[node.Name]; ok {
			want[node.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("missing config key %q", name)
		}
	}
}

// TestJavaSpringConfigOwnerAndDedup keeps repeated keys on the declaring type.
func TestJavaSpringConfigOwnerAndDedup(t *testing.T) {
	const source = `@ConfigurationProperties(prefix = "app")
class Settings {
 @Value("${app.key:first}") String first;
 @Value("${app.key:second}") String second;
}
class Other {
 @Value("${other.key}") String value;
}`
	result, err := java.NewJavaExtractor().Extract("config-owners.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]bool{
		"Settings": {"app.*": false, "app.key": false},
		"Other":    {"other.key": false},
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReadsConfig {
			continue
		}
		owner := basetypes.ToNodeFromID(edge.From).Name
		key := basetypes.ToNodeFromID(edge.To).Name
		keys, ok := want[owner]
		if !ok {
			t.Errorf("unexpected config owner %q", owner)
			continue
		}
		if _, ok := keys[key]; !ok || keys[key] {
			t.Errorf("unexpected or duplicate config key %s::%s", owner, key)
			continue
		}
		keys[key] = true
	}
	for owner, keys := range want {
		for key, found := range keys {
			if !found {
				t.Errorf("missing config key %s::%s", owner, key)
			}
		}
	}
}

// TestJavaFabricManagerFacts checks React Native component and prop identity.
func TestJavaFabricManagerFacts(t *testing.T) {
	src := []byte(`@ReactModule(name = "FancyView")
class ViewManager {
 @ReactProp(name = "title") void setTitle(String value) {}
 @ReactProp(name = "enabled") void setEnabled(boolean value) {}
}`)
	result, err := java.NewJavaExtractor().Extract("ViewManager.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindType || node.Meta[basetypes.MetaFabricComponent] != "FancyView" {
			continue
		}
		props, ok := node.Meta[basetypes.MetaFabricProps].([]string)
		if !ok || len(props) != 2 || props[0] != "title" || props[1] != "enabled" {
			t.Fatalf("Fabric props=%#v", node.Meta[basetypes.MetaFabricProps])
		}
		return
	}
	t.Fatal("missing Fabric manager type")
}
