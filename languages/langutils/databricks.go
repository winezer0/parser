package langutils

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// Databricks source-format notebook cell enrichment.

var (
	databricksSepRe  sync.Map
	databricksHeader sync.Map
)

func databricksSep(marker string) *regexp.Regexp {
	if cached, ok := databricksSepRe.Load(marker); ok {
		return cached.(*regexp.Regexp)
	}
	re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(marker) + `\s*COMMAND\s*-+\s*$`)
	actual, _ := databricksSepRe.LoadOrStore(marker, re)
	return actual.(*regexp.Regexp)
}

func databricksMagicHeader(marker string) *regexp.Regexp {
	if cached, ok := databricksHeader.Load(marker); ok {
		return cached.(*regexp.Regexp)
	}
	re := regexp.MustCompile(`(?i)^\s*` + regexp.QuoteMeta(marker) + `\s*Databricks notebook source`)
	actual, _ := databricksHeader.LoadOrStore(marker, re)
	return actual.(*regexp.Regexp)
}

// DatabricksLangFromExt maps a Databricks source-format extension to its host language.
func DatabricksLangFromExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".py":
		return "python"
	case ".scala":
		return "scala"
	case ".sql":
		return "sql"
	case ".r":
		return "r"
	}
	return ""
}

// DatabricksCommentMarker returns the line-comment marker for a Databricks extension.
func DatabricksCommentMarker(ext string) string {
	switch strings.ToLower(ext) {
	case ".py", ".r":
		return "#"
	case ".scala":
		return "//"
	case ".sql":
		return "--"
	}
	return ""
}

// IsDatabricksSourceFile reports whether src is a Databricks source-format notebook.
func IsDatabricksSourceFile(filePath string, src []byte) bool {
	ext := filepath.Ext(filePath)
	if DatabricksLangFromExt(ext) == "" {
		return false
	}
	marker := DatabricksCommentMarker(ext)
	if marker == "" {
		return false
	}
	trimmed := bytes.TrimLeft(src, " \t\r\n")
	if i := bytes.IndexByte(trimmed, '\n'); i >= 0 {
		trimmed = trimmed[:i]
	}
	return databricksMagicHeader(marker).Match(trimmed)
}

type databricksCell struct {
	startLine int
	body      string
}

// splitDatabricksCells splits src into cells by COMMAND separators.
func splitDatabricksCells(src []byte, marker string) []databricksCell {
	sep := databricksSep(marker)
	lines := strings.Split(string(src), "\n")
	startIdx := 0
	skippedHeader := false
	for startIdx < len(lines) {
		line := strings.TrimSpace(lines[startIdx])
		if line == "" {
			startIdx++
			continue
		}
		if !skippedHeader && strings.HasPrefix(line, marker) {
			skippedHeader = true
			startIdx++
			continue
		}
		break
	}
	var sepIdx []int
	for i := startIdx; i < len(lines); i++ {
		if sep.MatchString(lines[i]) {
			sepIdx = append(sepIdx, i)
		}
	}
	var cells []databricksCell
	cellStart := startIdx
	addCell := func(from, to int) {
		for from < to && strings.TrimSpace(lines[from]) == "" {
			from++
		}
		if from >= to {
			return
		}
		body := strings.TrimRight(strings.Join(lines[from:to], "\n"), "\n")
		if strings.TrimSpace(body) == "" {
			return
		}
		cells = append(cells, databricksCell{startLine: from + 1, body: body})
	}
	for _, idx := range sepIdx {
		addCell(cellStart, idx)
		cellStart = idx + 1
	}
	addCell(cellStart, len(lines))
	return cells
}

func databricksMagicLang(s string) string {
	switch s {
	case "py", "python":
		return "python"
	case "scala":
		return "scala"
	case "r":
		return "r"
	case "sql":
		return "sql"
	case "md", "markdown":
		return "markdown"
	case "sh", "bash":
		return "bash"
	}
	return strings.ToLower(s)
}

func classifyDatabricksCell(body, marker, hostLang string) (cellLang, cleanBody string) {
	lines := strings.Split(body, "\n")
	magicPrefix := marker + " MAGIC"
	magicPrefixAlt := marker + "MAGIC"
	isMagicLine := func(line string) bool {
		s := strings.TrimLeft(line, " \t")
		return strings.HasPrefix(s, magicPrefix) || strings.HasPrefix(s, magicPrefixAlt)
	}
	stripMagic := func(line string) string {
		s := strings.TrimLeft(line, " \t")
		if rest, ok := strings.CutPrefix(s, magicPrefix); ok {
			s = rest
		} else if rest, ok := strings.CutPrefix(s, magicPrefixAlt); ok {
			s = rest
		}
		return strings.TrimLeft(s, " \t")
	}
	if len(lines) == 0 || !isMagicLine(lines[0]) {
		return hostLang, body
	}
	first := stripMagic(lines[0])
	lang := hostLang
	if token, ok := strings.CutPrefix(first, "%"); ok {
		if i := strings.IndexAny(token, " \t"); i >= 0 {
			token = token[:i]
		}
		lang = strings.ToLower(strings.TrimSpace(token))
	}
	var out []string
	for i, line := range lines {
		if isMagicLine(line) {
			stripped := stripMagic(line)
			if i == 0 && strings.HasPrefix(stripped, "%") {
				continue
			}
			out = append(out, stripped)
			continue
		}
		out = append(out, line)
	}
	return databricksMagicLang(lang), strings.Join(out, "\n")
}

func notebookBodyLines(body string) int {
	if body == "" {
		return 0
	}
	count := 1
	for i := 0; i < len(body); i++ {
		if body[i] == '\n' {
			count++
		}
	}
	return count
}

// MaybeEnrichDatabricks adds Databricks cell-level nodes to result when filePath
// is a Databricks source-format notebook. Returns true when cells were emitted.
func MaybeEnrichDatabricks(src []byte, em *tsemitter.NodeEmitter) bool {
	if em == nil || em.Result == nil {
		return false
	}
	filePath := em.FilePath
	fileID := em.FileID
	result := em.Result
	ext := filepath.Ext(filePath)
	hostLang := DatabricksLangFromExt(ext)
	if hostLang == "" {
		return false
	}
	if !IsDatabricksSourceFile(filePath, src) {
		return false
	}
	marker := DatabricksCommentMarker(ext)
	cells := splitDatabricksCells(src, marker)
	for i, cell := range cells {
		cellLang, body := classifyDatabricksCell(cell.body, marker, hostLang)
		cellKind := "code"
		if cellLang == "markdown" {
			cellKind = "markdown"
		}
		kind := basetypes.KindFunction
		if cellKind != "code" {
			kind = basetypes.KindVariable
		}
		endLine := cell.startLine
		if n := notebookBodyLines(body); n > 0 {
			endLine = cell.startLine + n - 1
		}
		cellName := fmt.Sprintf("dbx_cell_%d", i)
		node := em.Node(tsemitter.NodeSpec{
			Kind: kind, Name: cellName, FilePath: filePath,
			StartLine: cell.startLine, EndLine: endLine, Language: cellLang,
			Meta: map[string]any{
				basetypes.MetaCellIndex:    i,
				basetypes.MetaCellKind:     cellKind,
				basetypes.MetaCellLanguage: cellLang,
				basetypes.MetaNotebook:     "databricks",
				basetypes.MetaHostLanguage: hostLang,
			},
		})
		node = em.PrepareNode(node)
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: fileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
			Kind: basetypes.EdgeDefines, SourceFile: filePath, Line: cell.startLine,
		}))
	}
	return len(cells) > 0
}
