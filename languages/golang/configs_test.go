package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoConfigs_ViperRead(t *testing.T) {
	src := []byte(`package foo

import "github.com/spf13/viper"

func GetPort() int {
	return viper.GetInt("server.port")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	configKeys := nodesOfKind(result.Nodes, basetypes.KindConfigKey)
	if len(configKeys) == 0 {
		t.Fatal("expected KindConfigKey node")
	}

	found := false
	for _, n := range configKeys {
		if n.Name == "server.port" {
			if n.StartLine != 6 || n.EndLine != 6 {
				t.Errorf("config node location = %d-%d, want 6-6", n.StartLine, n.EndLine)
			}
			found = true
			break
		}
	}
	if !found {
		t.Error("expected config key 'server.port'")
	}

	readsConfig := edgesOfKind(result.Edges, basetypes.EdgeReadsConfig)
	if len(readsConfig) == 0 {
		t.Fatal("expected EdgeReadsConfig edge")
	}
}

func TestGoConfigs_ViperWrite(t *testing.T) {
	src := []byte(`package foo

import "github.com/spf13/viper"

func SetPort(port int) {
	viper.Set("server.port", port)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	writesConfig := edgesOfKind(result.Edges, basetypes.EdgeWritesConfig)
	if len(writesConfig) == 0 {
		t.Fatal("expected EdgeWritesConfig edge")
	}
}

func TestGoConfigs_OsGetenv(t *testing.T) {
	src := []byte(`package foo

import "os"

func GetPort() string {
	return os.Getenv("PORT")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	configKeys := nodesOfKind(result.Nodes, basetypes.KindConfigKey)
	if len(configKeys) == 0 {
		t.Fatal("expected KindConfigKey node")
	}

	found := false
	for _, n := range configKeys {
		if n.Name == "PORT" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected config key 'PORT'")
	}
}

func TestGoConfigs_NoConfig(t *testing.T) {
	src := []byte(`package foo

func DoSomething() {
	fmt.Println("hello")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	configKeys := nodesOfKind(result.Nodes, basetypes.KindConfigKey)
	if len(configKeys) > 0 {
		t.Errorf("expected no KindConfigKey nodes, got %d", len(configKeys))
	}
}

func TestGoConfigs_DynamicKeySkipped(t *testing.T) {
	src := []byte(`package foo

import "github.com/spf13/viper"

func GetConfig(key string) string {
	return viper.GetString(key)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	configKeys := nodesOfKind(result.Nodes, basetypes.KindConfigKey)
	if len(configKeys) > 0 {
		t.Errorf("expected no KindConfigKey nodes for dynamic key, got %d", len(configKeys))
	}
}

func TestGoConfigs_SourceMeta(t *testing.T) {
	src := []byte(`package foo

import "github.com/spf13/viper"

func GetPort() int {
	return viper.GetInt("server.port")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	configKeys := nodesOfKind(result.Nodes, basetypes.KindConfigKey)
	if len(configKeys) == 0 {
		t.Fatal("expected KindConfigKey node")
	}

	if configKeys[0].Meta == nil {
		t.Fatal("expected Meta on KindConfigKey node")
	}
	if source, ok := configKeys[0].Meta[basetypes.MetaSource].(string); !ok || source != "viper" {
		t.Errorf("expected source 'viper', got %v", configKeys[0].Meta[basetypes.MetaSource])
	}
}

func TestGoConfigs_NodeID(t *testing.T) {
	result := goConfigNodeID("viper", "server.port", nil)
	expected := basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: "viper", Name: "server.port", IsResolved: true}.ToNodeID()
	if result != expected {
		t.Errorf("goConfigNodeID('viper', 'server.port') = %q, want %q", result, expected)
	}
}
