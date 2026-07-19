package mybatis

import (
	"bytes"
	"encoding/xml"
	"io"
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// MyBatisExtractor 基于 XML 解析的 MyBatis Mapper 提取器
// 不经过 tree-sitter，直接解析 XML，本地管理文件节点和提取结果。
// 实现 basetypes.Extractor 接口，通过 tsmgr.RegisterAll() 统一注册。
type MyBatisExtractor struct{}

func NewMyBatisExtractor() *MyBatisExtractor { return &MyBatisExtractor{} }

func (e *MyBatisExtractor) Language() string     { return "mybatis" }
func (e *MyBatisExtractor) Extensions() []string { return []string{".xml"} }

var myBatisStatementElems = map[string]bool{
	"select": true, "insert": true, "update": true, "delete": true,
}

// myBatisFragKeyPrefix sql 片段去重 key 前缀
const myBatisFragKeyPrefix = "sql:"

// myBatisToNode 构造 MyBatis 实体的 ToNode（用于 MakeEdge 的边目标）
// 不含 FilePath/StartLine，仅供边引用使用。
// 节点自身的 ID 应使用 myBatisResolvedNodeID（含完整位置信息→RSV 前缀）。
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

// myBatisResolvedNodeID 生成 MyBatis 已解析节点的 ID（用于 Node.ID）
// 包含 FilePath+StartLine，确保 isComplete() 返回 true → RSV 前缀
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

// myBatisUnresolvedToNode 构造 MyBatis 未解析引用的 ToNode（通过 MakeEdge 统一创建边）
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

// Extract 使用 parser 上下文解析 MyBatis XML。
//
// 入参说明：
//   - filePath 是待解析 XML 文件路径。
//   - src 是 XML 源码。
//   - pc 是只读 parser 上下文，可为 nil。
//
// 返回值说明：返回单文件提取结果或解析错误。
type myBatisExtractionState struct {
	filePath    string
	src         []byte
	pc          *basetypes.ParserContext
	result      *basetypes.ExtractionResult
	fileNode    *basetypes.Node
	decoder     *xml.Decoder
	namespace   string
	currentStmt string
	seenID      map[string]bool
}

func newMyBatisExtractionState(filePath string, src []byte, pc *basetypes.ParserContext) *myBatisExtractionState {
	result := &basetypes.ExtractionResult{}
	fileNode := &basetypes.Node{
		Kind:     basetypes.KindFile,
		Name:     path.Base(filePath),
		FilePath: filePath,
		Language: "mybatis",
	}
	basetypes.ApplyParserContextToNode(fileNode, pc)
	fileNode.InitID()
	result.AddNode(fileNode)

	dec := xml.NewDecoder(bytes.NewReader(src))
	dec.Strict = false
	return &myBatisExtractionState{
		filePath: filePath,
		src:      src,
		pc:       pc,
		result:   result,
		fileNode: fileNode,
		decoder:  dec,
		seenID:   map[string]bool{},
	}
}

// Extract 使用 parser 上下文解析 MyBatis XML。
//
// 入参说明：
//   - filePath 是待解析 XML 文件路径。
//   - src 是 XML 源码。
//   - pc 是只读 parser 上下文，可为 nil。
//
// 返回值说明：返回单文件提取结果或解析错误。
func (e *MyBatisExtractor) Extract(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	state := newMyBatisExtractionState(filePath, src, pc)
	if !IsMyBatisMapper(src) {
		return state.result, nil
	}
	state.extractMapper()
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
	if s.fileNode.Meta == nil {
		s.fileNode.Meta = make(map[string]any)
	}
	s.fileNode.Meta[basetypes.MetaMybatisNamespace] = ns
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
	if !s.seenID[myBatisFragKeyPrefix+fragID] {
		s.seenID[myBatisFragKeyPrefix+fragID] = true
		s.emitSQLFragment(fragID, fragNodeID, elemLine)
	}
	s.currentStmt = fragNodeID
}

func (s *myBatisExtractionState) emitSQLFragment(fragID, fragNodeID string, elemLine int) {
	node := &basetypes.Node{
		ID:        fragNodeID,
		Kind:      basetypes.KindFunction,
		Name:      fragID,
		FilePath:  s.filePath,
		StartLine: elemLine,
		EndLine:   elemLine,
		Language:  "mybatis",
		Meta: map[string]any{
			basetypes.MetaMybatisNamespace: s.namespace,
			basetypes.MetaMybatisFragment:  true,
		},
	}
	basetypes.ApplyParserContextToNode(node, s.pc)
	s.result.AddNode(node)
	toNode := myBatisToNode(s.namespace, fragID, basetypes.KindFunction, s.pc)
	edge := basetypes.MakeEdge(s.fileNode.ID, toNode, basetypes.EdgeDefines, s.filePath, elemLine)
	basetypes.ApplyParserContextToEdge(edge, s.pc)
	s.result.AddEdge(edge)
}

func (s *myBatisExtractionState) handleInclude(se xml.StartElement, elemLine int) {
	refid := myBatisAttr(se, "refid")
	if refid == "" || s.currentStmt == "" {
		return
	}
	ns, id := myBatisSplitRefID(s.namespace, refid)
	edge := basetypes.MakeEdgeWithMeta(
		s.currentStmt, myBatisToNode(ns, id, basetypes.KindFunction, s.pc),
		basetypes.EdgeReferences, s.filePath, elemLine,
		map[string]any{basetypes.MetaMybatisRefID: refid},
	)
	edge.Via = basetypes.ViaMybatisInclude
	basetypes.ApplyParserContextToEdge(edge, s.pc)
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
	stmtNodeID := myBatisResolvedNodeID(s.filePath, s.namespace, stmtID, basetypes.KindMethod, startLine, s.pc)

	stmt := s.buildStatementNode(se, local, stmtID, stmtNodeID, startLine, sql)
	basetypes.ApplyParserContextToNode(stmt, s.pc)
	s.result.AddNode(stmt)
	s.currentStmt = stmtNodeID
	s.emitStatementEdges(stmtID, stmtNodeID, startLine)
}

func (s *myBatisExtractionState) buildStatementNode(se xml.StartElement, local, stmtID, stmtNodeID string, startLine int, sql string) *basetypes.Node {
	stmt := &basetypes.Node{
		ID:        stmtNodeID,
		Kind:      basetypes.KindMethod,
		Name:      stmtID,
		FilePath:  s.filePath,
		StartLine: startLine,
		EndLine:   startLine,
		Language:  "mybatis",
		Meta: map[string]any{
			basetypes.MetaMybatisNamespace: s.namespace,
			basetypes.MetaMybatisStatement: stmtID,
			basetypes.MetaMybatisSQLKind:   local,
			basetypes.MetaMybatisSQL:       sql,
		},
	}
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
}

func (s *myBatisExtractionState) emitStatementEdges(stmtID, stmtNodeID string, startLine int) {
	stmtToNode := myBatisToNode(s.namespace, stmtID, basetypes.KindMethod, s.pc)
	definesEdge := basetypes.MakeEdge(s.fileNode.ID, stmtToNode, basetypes.EdgeDefines, s.filePath, startLine)
	basetypes.ApplyParserContextToEdge(definesEdge, s.pc)
	s.result.AddEdge(definesEdge)
	edge := basetypes.MakeEdgeWithMeta(
		stmtNodeID, myBatisUnresolvedToNode(s.namespace, stmtID, s.pc),
		basetypes.EdgeCalls, s.filePath, startLine,
		map[string]any{
			basetypes.MetaMybatisNamespace: s.namespace,
			basetypes.MetaMybatisStatement: stmtID,
		},
	)
	edge.Via = basetypes.ViaMybatisMapper
	basetypes.ApplyParserContextToEdge(edge, s.pc)
	s.result.AddEdge(edge)
}

func myBatisAttr(se xml.StartElement, local string) string {
	for _, a := range se.Attr {
		if a.Name.Local == local {
			return strings.TrimSpace(a.Value)
		}
	}
	return ""
}

func myBatisStatementSQL(src []byte, elemEndOffset int) string {
	if elemEndOffset < 0 || elemEndOffset >= len(src) {
		return ""
	}
	rest := src[elemEndOffset:]
	endRel := -1
	for _, ct := range [][]byte{
		[]byte("</select>"), []byte("</insert>"), []byte("</update>"), []byte("</delete>"),
		[]byte("</SELECT>"), []byte("</INSERT>"), []byte("</UPDATE>"), []byte("</DELETE>"),
	} {
		if i := bytes.Index(rest, ct); i >= 0 && (endRel < 0 || i < endRel) {
			endRel = i
		}
	}
	if endRel < 0 {
		endRel = len(rest)
	}
	body := rest[:endRel]
	return normaliseMyBatisSQL(body)
}

func normaliseMyBatisSQL(body []byte) string {
	var out []byte
	depth := 0
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case c == '<':
			depth++
		case c == '>' && depth > 0:
			depth--
		case depth == 0:
			out = append(out, c)
		}
	}
	return strings.Join(strings.Fields(string(out)), " ")
}

func myBatisClampOffset(offset int64, length int) int64 {
	if offset < 0 {
		return 0
	}
	if offset > int64(length) {
		return int64(length)
	}
	return offset
}

// 编译期校验：确保 MyBatisExtractor 完整实现 basetypes.Extractor 接口
var _ basetypes.Extractor = (*MyBatisExtractor)(nil)
