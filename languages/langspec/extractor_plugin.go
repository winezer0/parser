package langspec

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/config"
	"github.com/winezer0/parser/tsmgr"
	"go.uber.org/zap"
)

const defaultExtractorPluginTimeout = 5000 * time.Millisecond

type pluginNode struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	Name      string         `json:"name"`
	FilePath  string         `json:"file_path"`
	StartLine int            `json:"start_line"`
	EndLine   int            `json:"end_line"`
	Language  string         `json:"language"`
	Meta      map[string]any `json:"meta"`
}

type pluginEdge struct {
	From     string         `json:"from"`
	To       string         `json:"to"`
	Kind     string         `json:"kind"`
	FilePath string         `json:"file_path"`
	Line     int            `json:"line"`
	Meta     map[string]any `json:"meta"`
}

type pluginDocument struct {
	Nodes []pluginNode `json:"nodes"`
	Edges []pluginEdge `json:"edges"`
}

type SubprocessExtractor struct {
	language string
	exts     []string
	command  string
	args     []string
	timeout  time.Duration
	log      *zap.Logger
	dropOnce sync.Once
}

func NewSubprocessExtractor(spec config.ExtractorPluginSpec, log *zap.Logger) *SubprocessExtractor {
	if log == nil {
		log = zap.NewNop()
	}
	timeout := defaultExtractorPluginTimeout
	if spec.TimeoutMs > 0 {
		timeout = time.Duration(spec.TimeoutMs) * time.Millisecond
	}
	return &SubprocessExtractor{
		language: strings.TrimSpace(spec.Language),
		exts:     normalizeGrammarExtensions(spec.Extensions),
		command:  strings.TrimSpace(spec.Command),
		args:     append([]string(nil), spec.Args...),
		timeout:  timeout,
		log:      log,
	}
}

func (e *SubprocessExtractor) Language() string { return e.language }

func (e *SubprocessExtractor) Extensions() []string { return e.exts }

func (e *SubprocessExtractor) fileNode(filePath string, src []byte) *basetypes.Node {
	return &basetypes.Node{
		ID:        basetypes.NodeString(filePath),
		Kind:      basetypes.KindFile,
		Name:      filePath,
		FilePath:  filePath,
		StartLine: 1,
		EndLine:   bytes.Count(src, []byte("\n")) + 1,
		Language:  e.language,
	}
}

func (e *SubprocessExtractor) Extract(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	result := &basetypes.ExtractionResult{}
	fileNode := e.fileNode(filePath, src)
	result.Nodes = append(result.Nodes, fileNode)
	if e.command == "" {
		return result, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, e.command, e.args...) //nolint:gosec
	cmd.Stdin = bytes.NewReader(src)
	cmd.Env = append(os.Environ(), "GORTEX_FILE_PATH="+filePath)
	var out bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		e.log.Warn("extractor plugin: command failed — degraded to file node only",
			zap.String("language", e.language), zap.String("file", filePath),
			zap.String("stderr", strings.TrimSpace(errBuf.String())), zap.Error(err))
		return result, nil
	}
	var doc pluginDocument
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		e.log.Warn("extractor plugin: invalid JSON output — degraded to file node only",
			zap.String("language", e.language), zap.String("file", filePath), zap.Error(err))
		return result, nil
	}
	for _, pn := range doc.Nodes {
		node := e.toNode(filePath, pn)
		if node != nil {
			result.Nodes = append(result.Nodes, node)
		}
	}
	for _, pe := range doc.Edges {
		edge := e.toEdge(filePath, pe)
		if edge != nil {
			result.Edges = append(result.Edges, edge)
		}
	}
	return result, nil
}

func (e *SubprocessExtractor) toNode(filePath string, pn pluginNode) *basetypes.Node {
	kind := basetypes.NodeKind(strings.TrimSpace(pn.Kind))
	if !basetypes.ValidNodeKind(kind) {
		e.dropOnce.Do(func() {
			e.log.Warn("extractor plugin: dropping node(s) with invalid kind",
				zap.String("language", e.language), zap.String("kind", pn.Kind))
		})
		return nil
	}
	fp := pn.FilePath
	if fp == "" {
		fp = filePath
	}
	lang := pn.Language
	if lang == "" {
		lang = e.language
	}
	id := strings.TrimSpace(pn.ID)
	if id == "" {
		id = string(basetypes.BuildNodeID(fp, pn.StartLine, 0, kind, pn.Name))
	}
	return &basetypes.Node{
		ID:        basetypes.NodeString(id),
		Kind:      kind,
		Name:      pn.Name,
		FilePath:  fp,
		StartLine: pn.StartLine,
		EndLine:   pn.EndLine,
		Language:  lang,
		Meta:      pn.Meta,
	}
}

func (e *SubprocessExtractor) toEdge(filePath string, pe pluginEdge) *basetypes.Edge {
	from := strings.TrimSpace(pe.From)
	to := strings.TrimSpace(pe.To)
	kind := strings.TrimSpace(pe.Kind)
	if from == "" || to == "" || kind == "" {
		return nil
	}
	fp := pe.FilePath
	if fp == "" {
		fp = filePath
	}
	return &basetypes.Edge{
		From:       basetypes.NodeString(from),
		To:         basetypes.NodeString(to),
		Kind:       basetypes.EdgeKind(kind),
		SourceFile: fp,
		Line:       pe.Line,
		Meta:       pe.Meta,
	}
}

func RegisterExtractorPlugins(reg *tsmgr.Registry, specs []config.ExtractorPluginSpec, log *zap.Logger) {
	if reg == nil {
		return
	}
	if log == nil {
		log = zap.NewNop()
	}
	for _, spec := range specs {
		lang := strings.TrimSpace(spec.Language)
		exts := normalizeGrammarExtensions(spec.Extensions)
		if lang == "" || strings.TrimSpace(spec.Command) == "" || len(exts) == 0 {
			log.Warn("extractor plugin: skipped — language, command and extensions are all required",
				zap.String("language", spec.Language), zap.String("command", spec.Command))
			continue
		}
		if _, exists := reg.GetByLanguage(lang); exists {
			log.Warn("extractor plugin: skipped — language already registered by a built-in extractor",
				zap.String("language", lang))
			continue
		}
		if conflict := firstClaimedExtension(reg, exts); conflict != "" {
			log.Warn("extractor plugin: skipped — extension already claimed by a built-in extractor",
				zap.String("language", lang), zap.String("extension", conflict))
			continue
		}
		spec.Extensions = exts
		reg.Register(NewSubprocessExtractor(spec, log))
		log.Info("extractor plugin registered",
			zap.String("language", lang), zap.Strings("extensions", exts),
			zap.String("command", spec.Command))
	}
}
