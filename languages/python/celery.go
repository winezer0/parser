package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type celeryTaskEvent struct {
	name string
	line int
}

func (h *PyHandler) detectPyCeleryTasks(root *sitter.Node, src []byte) []celeryTaskEvent {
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

func (h *PyHandler) emitPyCeleryTasks(events []celeryTaskEvent, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		if _, ok := seen["task"]; ok {
			continue
		}
		seen["task"] = struct{}{}
		taskNode := &basetypes.Node{
			Kind:      basetypes.KindEvent,
			Name:      "celery_task",
			FilePath:  em.FilePath,
			Language:  basetypes.LanguagePython,
			StartLine: e.line,
			EndLine:   e.line,
			Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindTask,
				basetypes.MetaFramework: basetypes.FrameworkCelery,
			},
		}
		em.PrepareNode(taskNode)
		em.Result.AddNode(em.PrepareNode(taskNode))
		edge := &basetypes.Edge{
			From:       em.FileID,
			To:         taskNode.ID,
			Kind:       basetypes.EdgeDefines,
			SourceFile: em.FilePath,
			Line:       e.line,
			Origin:     basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func (h *PyHandler) minePyCeleryTasks(src []byte, em *tsemitter.NodeEmitter) {
	events := h.detectPyCeleryTasks(em.Root, src)
	h.emitPyCeleryTasks(events, em)
}
