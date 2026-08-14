package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

type celeryTaskEvent struct {
	name string
	line int
}

func (h *PyHandler) detectPyCeleryTasks(index *langutils.SyntaxNodeIndex, src []byte) []celeryTaskEvent {
	var events []celeryTaskEvent
	for _, n := range index.Nodes("decorator") {
		text := n.Content(src)
		text = strings.TrimSpace(strings.TrimPrefix(text, "@"))
		// Matches: @app.task, @celery.task, @shared_task
		if !strings.HasSuffix(text, ".task") && text != "shared_task" {
			continue
		}
		if text == "shared_task" || strings.HasSuffix(text, ".task") {
			events = append(events, celeryTaskEvent{
				name: text,
				line: int(n.StartPoint().Row) + 1,
			})
		}
	}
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

func (h *PyHandler) minePyCeleryTasks(src []byte, em *tsemitter.NodeEmitter, index *langutils.SyntaxNodeIndex) {
	events := h.detectPyCeleryTasks(index, src)
	h.emitPyCeleryTasks(events, em)
}
