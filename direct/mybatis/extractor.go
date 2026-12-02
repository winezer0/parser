package mybatis

import (
	"bytes"
	"encoding/xml"
	"io"
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// MyBatisExtractor is a MyBatis Mapper extractor based on XML parsing.
// It does not go through tree-sitter; instead it parses XML directly and manages file nodes
// and extraction results locally. Implements the basetypes.Extractor interface and is
// registered uniformly via tsmgr.RegisterAll().
type MyBatisExtractor struct{}

func NewMyBatisExtractor() *MyBatisExtractor { return &MyBatisExtractor{} }

func (e *MyBatisExtractor) Language() string     { return "mybatis" }
func (e *MyBatisExtractor) Extensions() []string { return []string{".xml"} }

var myBatisStatementElems = map[string]bool{
	"select": true, "insert": true, "update": true, "delete": true,
}

// myBatisFragKeyPrefix is the deduplication key prefix for SQL fragments.
const myBatisFragKeyPrefix = "sql:"

// myBatisToNode constructs a ToNode for a MyBatis entity used as an edge target.
// Does not include FilePath/StartLine; intended for edge references only.
// A node's own ID should use myBatisResolvedNodeID (includes full position info → RSV prefix).
func myBatisToNode(namespace, id string, kind basetypes.NodeKind, pc *basetypes.ParserContext) basetypes.ToNode {
	toNode := basetypes.ToNode{
		NodeKind:   kind,
		Name:       id,
		PkgName:    namespace,
		Language:   "mybatis",
		IsResolved: true,
	}
	basetypes.ApplyParserContextToToNode(&toNode, pc)
	return toNode
}

// myBatisResolvedNodeID generates the ID for a resolved MyBatis node (used as Node.ID).
// Includes FilePath + StartLine, ensuring isComplete() returns true → RSV prefix.
func myBatisResolvedNodeID(filePath, namespace, id string, kind basetypes.NodeKind, startLine int, pc *basetypes.ParserContext) string {
	toNode := basetypes.ToNode{
		NodeKind:   kind,
		Name:       id,
		PkgName:    namespace,
		Language:   "mybatis",
		FilePath:   filePath,
		StartLine:  startLine,
		IsResolved: true,
	}
	return basetypes.ToNodeIDWithContext(toNode, pc)
}

// myBatisUnresolvedToNode constructs a ToNode for an unresolved MyBatis reference
// (creates edges uniformly via NodeEmitter.Edge).
func myBatisUnresolvedToNode(namespace, id string, pc *basetypes.ParserContext) basetypes.ToNode {
	toNode := basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       id,
		PkgName:    namespace,
		QualName:   "mybatis",
		IsResolved: false,
	}
	basetypes.ApplyParserContextToToNode(&toNode, pc)
	return toNode
}

func IsMyBatisMapper(src []byte) bool {
	head := src
	const headCap = 8 * 1024
	if len(head) > headCap {
		head = head[:headCap]
	}
	lower := bytes.ToLower(head)
	if bytes.Contains(lower, []byte("mybatis.org//dtd mapper")) {
		return true
	}
	if i := bytes.Index(lower, []byte("<mapper")); i >= 0 {
		rest := lower[i:]
		if end := bytes.IndexByte(rest, '>'); end >= 0 {
			rest = rest[:end]
		}
		if bytes.Contains(rest, []byte("namespace")) {
			return true
		}
	}
	return false
}

// Extract parses MyBatis XML using the parser context.
//
// Parameters:
//   - filePath is the path to the XML file to parse.
//   - src is the XML source code.
//   - pc is the read-only parser context; may be nil.
//
// Returns: the single-file extraction result, or a parse error.
type myBatisExtractionState struct {
	filePath    string
	src         []byte
	pc          *basetypes.ParserContext
	result      *basetypes.ExtractionResult
	fileNode    *basetypes.Node
	em          *tsemitter.NodeEmitter
	decoder     *xml.Decoder
	namespace   string
	currentStmt string
	seenID      map[string]bool
	databaseID  string
}

func newMyBatisExtractionState(filePath string, src []byte, pc *basetypes.ParserContext) *myBatisExtractionState {
	result := &basetypes.ExtractionResult{}
	fileNode := basetypes.PrepareFileNode(basetypes.FileNodeSpec{
		Name:     path.Base(filePath),
		FilePath: filePath,
		EndLine:  bytes.Count(src, []byte{'\n'}) + 1,
		Language: "mybatis",
	}, pc)
	result.AddNode(fileNode)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: filePath, Language: "mybatis", Result: result, Context: pc})

	dec := xml.NewDecoder(bytes.NewReader(src))
	dec.Strict = false
	return &myBatisExtractionState{
		filePath: filePath,
		src:      src,
		pc:       pc,
		result:   result,
		fileNode: fileNode,
		em:       em,
		decoder:  dec,
		seenID:   map[string]bool{},
	}
}

// Extract parses MyBatis XML using the parser context.
//
// Parameters:
//   - filePath is the path to the XML file to parse.
//   - src is the XML source code.
//   - pc is the read-only parser context; may be nil.
//
// Returns: the single-file extraction result, or a parse error.
func (e *MyBatisExtractor) Extract(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	filePath = basetypes.NormalizePhysicalPath(filePath)
	state := newMyBatisExtractionState(filePath, src, pc)
	if IsMyBatisMapper(src) {
		state.extractMapper()
		state.bindLocalReferences()
	}
	fileFactBuilder := basetypes.NewFileFactIndexBuilder(state.result, src, nil)
	state.result.FileFactIndex = fileFactBuilder.Freeze(nil, nil)
	return state.result, nil
}

func (s *myBatisExtractionState) extractMapper() {
	for {
		tok, err := s.decoder.Token()
		if err == io.EOF || err != nil {
			return
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		s.handleStartElement(se)
	}
}

func (s *myBatisExtractionState) handleStartElement(se xml.StartElement) {
	local := strings.ToLower(se.Name.Local)
	if local == "mapper" {
		s.handleMapperElement(se)
		return
	}

	elemLine := s.currentElementLine()
	switch {
	case local == "sql":
		s.handleSQLFragment(se, elemLine)
	case local == "resultmap":
		s.handleResultMap(se, elemLine)
	case local == "include":
		s.handleInclude(se, elemLine)
	case myBatisStatementElems[local]:
		s.handleStatement(se, local)
	}
}

func (s *myBatisExtractionState) handleMapperElement(se xml.StartElement) {
	ns := myBatisAttr(se, "namespace")
	if ns == "" {
		return
	}
	s.namespace = ns
	s.databaseID = myBatisAttr(se, "databaseId")
	if s.fileNode.Meta == nil {
		s.fileNode.Meta = make(map[string]any)
	}
	s.fileNode.Meta[basetypes.MetaMybatisNamespace] = ns
	if s.databaseID != "" {
		s.fileNode.Meta[basetypes.MetaMybatisDatabaseID] = s.databaseID
		s.fileNode.Meta[basetypes.MetaDialect] = s.databaseID
	}
}

func (s *myBatisExtractionState) currentElementLine() int {
	offset := myBatisClampOffset(s.decoder.InputOffset(), len(s.src))
	return 1 + bytes.Count(s.src[:offset], []byte{'\n'})
}

func (s *myBatisExtractionState) handleSQLFragment(se xml.StartElement, elemLine int) {
	fragID := myBatisAttr(se, "id")
	if fragID == "" || s.namespace == "" {
		return
	}
	fragNodeID := myBatisResolvedNodeID(s.filePath, s.namespace, fragID, basetypes.KindFunction, elemLine, s.pc)
	rawSQL := myBatisStatementBody(s.src, s.decoder.InputOffset(), "sql")
	if !s.seenID[myBatisFragKeyPrefix+fragID] {
		s.seenID[myBatisFragKeyPrefix+fragID] = true
		s.emitSQLFragment(fragID, fragNodeID, elemLine, rawSQL)
	}
	s.currentStmt = fragNodeID
}

func (s *myBatisExtractionState) emitSQLFragment(fragID, fragNodeID string, elemLine int, rawSQL []byte) {
	node := s.em.Node(tsemitter.NodeSpec{
		OwnedByCurrentModule: true,
		ID:                   fragNodeID,
		Kind:                 basetypes.KindFunction,
		Name:                 fragID,
		PkgName:              s.namespace,
		FilePath:             s.filePath,
		StartLine:            elemLine,
		EndLine:              elemLine,
		Language:             "mybatis",
		Meta: map[string]any{
			basetypes.MetaMybatisNamespace: s.namespace,
			basetypes.MetaMybatisFragment:  true,
			basetypes.MetaMybatisSQL:       normaliseMyBatisSQL(rawSQL),
		},
	})
	applyMyBatisSQLMeta(node.Meta, rawSQL)
	s.result.AddNode(node)
	toNode := myBatisToNode(s.namespace, fragID, basetypes.KindFunction, s.pc)
	edge := s.em.Edge(tsemitter.EdgeSpec{From: s.fileNode.ID, To: toNode, Kind: basetypes.EdgeDefines, Line: elemLine})
	s.result.AddEdge(edge)
}

func (s *myBatisExtractionState) handleResultMap(se xml.StartElement, elemLine int) {
	id := myBatisAttr(se, "id")
	if id == "" || s.namespace == "" || s.seenID["resultmap:"+id] {
		return
	}
	s.seenID["resultmap:"+id] = true
	nodeID := myBatisResolvedNodeID(s.filePath, s.namespace, id, basetypes.KindResource, elemLine, s.pc)
	node := s.em.Node(tsemitter.NodeSpec{
		OwnedByCurrentModule: true,
		ID:                   nodeID, Kind: basetypes.KindResource, Name: id, FilePath: s.filePath,
		PkgName:   s.namespace,
		StartLine: elemLine, EndLine: elemLine, Language: "mybatis",
		Meta: map[string]any{
			basetypes.MetaMybatisNamespace: s.namespace,
			basetypes.MetaMybatisResultMap: id,
			basetypes.MetaFramework:        "mybatis",
		},
	})
	if s.databaseID != "" {
		node.Meta[basetypes.MetaMybatisDatabaseID] = s.databaseID
		node.Meta[basetypes.MetaDialect] = s.databaseID
	}
	s.result.AddNode(node)
	edge := s.em.Edge(tsemitter.EdgeSpec{From: s.fileNode.ID, To: myBatisToNode(s.namespace, id, basetypes.KindResource, s.pc), Kind: basetypes.EdgeDefines, Line: elemLine})
	s.result.AddEdge(edge)
}

func (s *myBatisExtractionState) handleInclude(se xml.StartElement, elemLine int) {
	refid := myBatisAttr(se, "refid")
	if refid == "" || s.currentStmt == "" {
		return
	}
	target := myBatisReferenceToNode(s.namespace, refid, basetypes.KindFunction, s.pc)
	edge := s.em.Edge(tsemitter.EdgeSpec{
		From: s.currentStmt, To: target,
		Kind: basetypes.EdgeReferences, Line: elemLine,
		Vias: []string{basetypes.ViaMybatisInclude},
		Meta: map[string]any{basetypes.MetaMybatisRefID: refid},
	})
	s.result.AddEdge(edge)
}

func myBatisSplitRefID(defaultNamespace, refid string) (string, string) {
	if i := strings.LastIndexByte(refid, '.'); i >= 0 {
		return refid[:i], refid[i+1:]
	}
	return defaultNamespace, refid
}

func (s *myBatisExtractionState) handleStatement(se xml.StartElement, local string) {
	stmtID := myBatisAttr(se, "id")
	if stmtID == "" || s.namespace == "" || s.seenID[stmtID] {
		return
	}
	s.seenID[stmtID] = true

	stmtOffset := int(myBatisClampOffset(s.decoder.InputOffset(), len(s.src)))
	startLine := 1 + bytes.Count(s.src[:stmtOffset], []byte{'\n'})
	sql := myBatisStatementSQL(s.src, stmtOffset)
	rawSQL := myBatisStatementBody(s.src, int64(stmtOffset), local)
	stmtNodeID := myBatisResolvedNodeID(s.filePath, s.namespace, stmtID, basetypes.KindMethod, startLine, s.pc)

	stmt := s.buildStatementNode(se, local, stmtID, stmtNodeID, startLine, sql)
	applyMyBatisSQLMeta(stmt.Meta, rawSQL)
	s.result.AddNode(stmt)
	s.currentStmt = stmtNodeID
	s.emitStatementEdges(stmtID, stmtNodeID, startLine)
	if resultMap := myBatisAttr(se, "resultMap"); resultMap != "" {
		edge := s.em.Edge(tsemitter.EdgeSpec{From: stmtNodeID, To: myBatisReferenceToNode(s.namespace, resultMap, basetypes.KindResource, s.pc), Kind: basetypes.EdgeReferences, Line: startLine, Vias: []string{basetypes.ViaMybatisMapper}, Meta: map[string]any{basetypes.MetaMybatisResultMap: resultMap}})
		s.result.AddEdge(edge)
	}
}

func (s *myBatisExtractionState) buildStatementNode(se xml.StartElement, local, stmtID, stmtNodeID string, startLine int, sql string) *basetypes.Node {
	stmt := s.em.Node(tsemitter.NodeSpec{
		OwnedByCurrentModule: true,
		ID:                   stmtNodeID,
		Kind:                 basetypes.KindMethod,
		Name:                 stmtID,
		PkgName:              s.namespace,
		FilePath:             s.filePath,
		StartLine:            startLine,
		EndLine:              startLine,
		Language:             "mybatis",
		Meta: map[string]any{
			basetypes.MetaMybatisNamespace: s.namespace,
			basetypes.MetaMybatisStatement: stmtID,
			basetypes.MetaMybatisSQLKind:   local,
			basetypes.MetaMybatisSQL:       sql,
		},
	})
	s.enrichStatementMeta(stmt, se)
	return stmt
}

func (s *myBatisExtractionState) enrichStatementMeta(stmt *basetypes.Node, se xml.StartElement) {
	if rt := myBatisAttr(se, "resultType"); rt != "" {
		stmt.Meta[basetypes.MetaMybatisResultType] = rt
	}
	if rm := myBatisAttr(se, "resultMap"); rm != "" {
		stmt.Meta[basetypes.MetaMybatisResultMap] = rm
	}
	if pt := myBatisAttr(se, "parameterType"); pt != "" {
		stmt.Meta[basetypes.MetaMybatisParameterType] = pt
	}
	if databaseID := myBatisAttr(se, "databaseId"); databaseID != "" {
		stmt.Meta[basetypes.MetaMybatisDatabaseID] = databaseID
		stmt.Meta[basetypes.MetaDialect] = databaseID
	} else if s.databaseID != "" {
		stmt.Meta[basetypes.MetaMybatisDatabaseID] = s.databaseID
		stmt.Meta[basetypes.MetaDialect] = s.databaseID
	}
	if lang := myBatisAttr(se, "lang"); lang != "" {
		stmt.Meta[basetypes.MetaMybatisLang] = lang
	}
}

func (s *myBatisExtractionState) emitStatementEdges(stmtID, stmtNodeID string, startLine int) {
	stmtToNode := myBatisToNode(s.namespace, stmtID, basetypes.KindMethod, s.pc)
	definesEdge := s.em.Edge(tsemitter.EdgeSpec{From: s.fileNode.ID, To: stmtToNode, Kind: basetypes.EdgeDefines, Line: startLine})
	s.result.AddEdge(definesEdge)
	edge := s.em.Edge(tsemitter.EdgeSpec{
		From: stmtNodeID, To: myBatisUnresolvedToNode(s.namespace, stmtID, s.pc),
		Kind: basetypes.EdgeCalls, Line: startLine,
		Vias: []string{basetypes.ViaMybatisMapper},
		Meta: map[string]any{
			basetypes.MetaMybatisNamespace: s.namespace,
			basetypes.MetaMybatisStatement: stmtID,
		},
	})
	s.result.AddEdge(edge)
}

// Compile-time check: ensures MyBatisExtractor fully implements the basetypes.Extractor interface.
var _ basetypes.Extractor = (*MyBatisExtractor)(nil)
