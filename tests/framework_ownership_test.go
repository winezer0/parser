package tests_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/typescript"
)

// TestFrameworkDefinitionsRetainOwnership distinguishes executable definitions from resource references.
func TestFrameworkDefinitionsRetainOwnership(t *testing.T) {
	tests := []struct {
		name, file, source, event string
		extractor                 basetypes.Extractor
	}{
		{"trpc provider", "server.ts", "const appRouter = createTRPCRouter({user: publicProcedure.query(() => 1)});", "user", typescript.NewTypeScriptExtractor()},
		{"nestjs gateway", "server.ts", "import { WebSocketGateway, SubscribeMessage } from '@nestjs/websockets';\n@WebSocketGateway('chat')\nexport class Gateway {\n  @SubscribeMessage('message')\n  handle(client: unknown, payload: unknown) { return payload; }\n}\n", "/chat/message", typescript.NewTypeScriptExtractor()},
		{"celery definition", "tasks.py", "@app.task\ndef send():\n    return 1\n", "celery_task", python.NewPythonExtractor()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, class := range []basetypes.ModuleClass{basetypes.ModuleUnknown, basetypes.ModuleLocalProject, basetypes.ModuleDependency} {
				result, err := tt.extractor.Extract(tt.file, []byte(tt.source), &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: class}})
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, node := range result.Nodes {
					if node.Kind != basetypes.KindEvent || node.Name != tt.event {
						continue
					}
					found = true
					if node.ModuleClass != class {
						t.Fatalf("definition %s: class = %v, want %v", tt.event, node.ModuleClass, class)
					}
				}
				if !found {
					t.Fatalf("missing definition %s", tt.event)
				}
			}
		})
	}
}
