package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type celeryTaskEvent struct {
	name string
	line int
}

func detectPyCeleryTasks(root *sitter.Node, src []byte) []celeryTaskEvent {
	var events []celeryTaskEvent
	walkPyNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "decorator" {
			return true
		}
		text := n.Content(src)
		text = strings.TrimSpace(strings.TrimPrefix(text, "@"))
		// Matches: @app.task, @celery.task, @shared_task
		if !strings.HasSuffix(text, ".task") && text != "shared_task" {
			return true
		}
		if text == "shared_task" || strings.HasSuffix(text, ".task") {
			events = append(events, celeryTaskEvent{
				name: text,
				line: int(n.StartPoint().Row) + 1,
			})
			return false
		}
		return true
	})
	return events
}

func emitPyCeleryTasks(events []celeryTaskEvent, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		taskID := string(basetypes.MakeToNodeEVENT("celery", "task").ToNodeID())
		if _, ok := seen[taskID]; ok {
			continue
		}
		seen[taskID] = struct{}{}
		taskNode := &basetypes.Node{
			ID:        basetypes.NodeString(taskID),
			Kind:      basetypes.KindEvent,
			Name:      "celery_task",
			FilePath:  em.FilePath,
			Language:  basetypes.LanguagePython,
			StartLine: e.line,
			EndLine:   e.line,
			Meta: map[string]any{
				basetypes.MetaEventKind: "task",
				basetypes.MetaFramework: "celery",
			},
		}
		em.Result.Nodes = append(em.Result.Nodes, taskNode)
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From:       em.FileID,
			To:         taskNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
		})
	}
}

func minePyCeleryTasks(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	events := detectPyCeleryTasks(root, src)
	emitPyCeleryTasks(events, em)
}
