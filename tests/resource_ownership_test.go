package tests_test

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
)

// TestResourceReferencesDoNotInheritModule distinguishes local readers from external keys and topics.
func TestResourceReferencesDoNotInheritModule(t *testing.T) {
	tests := []struct {
		name      string
		file      string
		source    string
		extractor basetypes.Extractor
		kind      basetypes.NodeKind
		resource  string
	}{
		{"csharp env", "Settings.cs", "class Settings { string Read() { return Environment.GetEnvironmentVariable(\"TOKEN\"); } }", csharp.NewCSharpExtractor(), basetypes.KindConfigKey, "TOKEN"},
		{"go env", "main.go", "package main\nimport \"os\"\nfunc read() string { return os.Getenv(\"TOKEN\") }", golang.NewGoExtractor(), basetypes.KindConfigKey, "TOKEN"},
		{"java env", "Settings.java", "class Settings { String read() { return System.getenv(\"TOKEN\"); } }", java.NewJavaExtractor(), basetypes.KindConfigKey, "TOKEN"},
		{"python env", "settings.py", "import os\ndef read():\n    return os.getenv('TOKEN')\n", python.NewPythonExtractor(), basetypes.KindConfigKey, "TOKEN"},
		{"rust env", "settings.rs", "fn read() { std::env::var(\"TOKEN\"); }", rust.NewRustExtractor(), basetypes.KindConfigKey, "TOKEN"},
		{"typescript env", "settings.ts", "function read() { return process.env.TOKEN; }", typescript.NewTypeScriptExtractor(), basetypes.KindConfigKey, "TOKEN"},
		{"typescript topic", "publisher.ts", "function publish(kafka: any) { kafka.publish('orders.created', {}); }", typescript.NewTypeScriptExtractor(), basetypes.KindEvent, "orders.created"},
		{"csharp topic", "Publisher.cs", "class Publisher { void Send() { KafkaProducer.Publish(\"orders.created\"); } }", csharp.NewCSharpExtractor(), basetypes.KindEvent, "orders.created"},
		{"java topic", "Publisher.java", "class Publisher { void send() { kafkaTemplate.send(\"orders.created\", value); } }", java.NewJavaExtractor(), basetypes.KindEvent, "orders.created"},
		{"go topic", "publisher.go", "package main\nfunc publish() { kafka.Publish(\"orders.created\") }", golang.NewGoExtractor(), basetypes.KindEvent, "orders.created"},
		{"python topic", "publisher.py", "def publish():\n    producer.produce('orders.created')\n", python.NewPythonExtractor(), basetypes.KindEvent, "orders.created"},
		{"rust topic", "publisher.rs", "fn publish() { kafka.publish(\"orders.created\"); }", rust.NewRustExtractor(), basetypes.KindEvent, "orders.created"},
		{"go table", "query.go", "package main\nfunc read() { db.Query(\"SELECT name FROM users\") }", golang.NewGoExtractor(), basetypes.KindTable, "users"},
		{"go column", "query.go", "package main\nfunc read() { db.Query(\"SELECT users.name FROM users\") }", golang.NewGoExtractor(), basetypes.KindColumn, "name"},
		{"typescript websocket reference", "client.ts", "function connect() { client.websocket('wss://remote.example/ws'); }", typescript.NewTypeScriptExtractor(), basetypes.KindEvent, "wss://remote.example/ws"},
		{"typescript rpc consumer", "client.ts", "function load() { return trpc.app.user.useQuery(); }", typescript.NewTypeScriptExtractor(), basetypes.KindEvent, "user"},
		{"python websocket client", "client.py", "from tornado.websocket import websocket_connect\nasync def run():\n    await websocket_connect('wss://remote.example/ws')\n", python.NewPythonExtractor(), basetypes.KindEvent, "wss://remote.example/ws"},
		{"python ws client", "client.py", "async def run():\n    await ws_connect('wss://remote.example/ws')\n", python.NewPythonExtractor(), basetypes.KindEvent, "wss://remote.example/ws"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, class := range []basetypes.ModuleClass{basetypes.ModuleUnknown, basetypes.ModuleLocalProject, basetypes.ModuleWorkspace, basetypes.ModuleStandardLibrary, basetypes.ModuleSystem, basetypes.ModuleDependency, basetypes.ModuleGenerated} {
				t.Run(fmt.Sprint(class), func(t *testing.T) {
					pc := &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: class}}
					result, err := tt.extractor.Extract(tt.file, []byte(tt.source), pc)
					if err != nil {
						t.Fatal(err)
					}
					assertResourceOwnership(t, result, tt.kind, tt.resource)
				})
			}
		})
	}
}

// assertResourceOwnership checks the complete resource identity before its class.
func assertResourceOwnership(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) {
	t.Helper()
	for _, node := range result.Nodes {
		if node.Kind != kind || node.Name != name {
			continue
		}
		if node.ModuleClass != basetypes.ModuleUnknown {
			t.Fatalf("resource %s %s inherited caller class %v", kind, name, node.ModuleClass)
		}
		return
	}
	t.Fatalf("missing resource %s %s", kind, name)
}
