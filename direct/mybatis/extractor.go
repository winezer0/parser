package mybatis

import (
	"bytes"
	"encoding/xml"
	"io"
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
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

// myBatisToNode constructs a ToNode for a MyBatis entity (used as the edge target in MakeEdge).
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
// (creates edges uniformly via MakeEdge).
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
		Language: "mybatis",
	}, pc)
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
			basetypes.MetaMybatisSQL:       normaliseMyBatisSQL(rawSQL),
		},
	}
	applyMyBatisSQLMeta(node.Meta, rawSQL)
	basetypes.ApplyParserContextToNode(node, s.pc)
	s.result.AddNode(node)
	toNode := myBatisToNode(s.namespace, fragID, basetypes.KindFunction, s.pc)
	edge := basetypes.MakeEdge(s.fileNode.ID, toNode, basetypes.EdgeDefines, s.filePath, elemLine)
	basetypes.ApplyParserContextToEdge(edge, s.pc)
	s.result.AddEdge(edge)
}

func (s *myBatisExtractionState) handleResultMap(se xml.StartElement, elemLine int) {
	id := myBatisAttr(se, "id")
	if id == "" || s.namespace == "" || s.seenID["resultmap:"+id] {
		return
	}
	s.seenID["resultmap:"+id] = true
	nodeID := myBatisResolvedNodeID(s.filePath, s.namespace, id, basetypes.KindResource, elemLine, s.pc)
	node := &basetypes.Node{
		ID: nodeID, Kind: basetypes.KindResource, Name: id, FilePath: s.filePath,
		StartLine: elemLine, EndLine: elemLine, Language: "mybatis",
		Meta: map[string]any{
			basetypes.MetaMybatisNamespace: s.namespace,
			basetypes.MetaMybatisResultMap: id,
			basetypes.MetaFramework:        "mybatis",
		},
	}
	if s.databaseID != "" {
		node.Meta[basetypes.MetaMybatisDatabaseID] = s.databaseID
		node.Meta[basetypes.MetaDialect] = s.databaseID
	}
	basetypes.ApplyParserContextToNode(node, s.pc)
	s.result.AddNode(node)
	edge := basetypes.MakeEdge(s.fileNode.ID, myBatisToNode(s.namespace, id, basetypes.KindResource, s.pc), basetypes.EdgeDefines, s.filePath, elemLine)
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
	edge.Vias = []string{basetypes.ViaMybatisInclude}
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
	rawSQL := myBatisStatementBody(s.src, int64(stmtOffset), local)
	stmtNodeID := myBatisResolvedNodeID(s.filePath, s.namespace, stmtID, basetypes.KindMethod, startLine, s.pc)

	stmt := s.buildStatementNode(se, local, stmtID, stmtNodeID, startLine, sql)
	applyMyBatisSQLMeta(stmt.Meta, rawSQL)
	basetypes.ApplyParserContextToNode(stmt, s.pc)
	s.result.AddNode(stmt)
	s.currentStmt = stmtNodeID
	s.emitStatementEdges(stmtID, stmtNodeID, startLine)
	if resultMap := myBatisAttr(se, "resultMap"); resultMap != "" {
		edge := basetypes.MakeEdgeWithMeta(stmtNodeID, myBatisToNode(s.namespace, resultMap, basetypes.KindResource, s.pc), basetypes.EdgeReferences, s.filePath, startLine, map[string]any{basetypes.MetaMybatisResultMap: resultMap})
		basetypes.ApplyParserContextToEdge(edge, s.pc)
		s.result.AddEdge(edge)
	}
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
	edge.Vias = []string{basetypes.ViaMybatisMapper}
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
	return normaliseMyBatisSQL(myBatisStatementBody(src, int64(elemEndOffset), ""))
}

func myBatisStatementBody(src []byte, elemEndOffset int64, element string) []byte {
	if elemEndOffset < 0 || elemEndOffset >= int64(len(src)) {
		return nil
	}
	rest := src[elemEndOffset:]
	lower := bytes.ToLower(rest)
	endRel := -1
	if element != "" {
		endRel = bytes.Index(lower, []byte("</"+strings.ToLower(element)+">"))
	}
	if endRel < 0 {
		for _, name := range []string{"select", "insert", "update", "delete", "sql"} {
			if i := bytes.Index(lower, []byte("</"+name+">")); i >= 0 && (endRel < 0 || i < endRel) {
				endRel = i
			}
		}
	}
	if endRel < 0 {
		endRel = len(rest)
	}
	return rest[:endRel]
}

func applyMyBatisSQLMeta(meta map[string]any, raw []byte) {
	if meta == nil {
		return
	}
	tags, params, binds := myBatisDynamicSQLMeta(raw)
	if len(tags) > 0 {
		meta[basetypes.MetaMybatisDynamicTags] = tags
	}
	if len(params) > 0 {
		meta[basetypes.MetaMybatisParameterRefs] = params
	}
	if len(binds) > 0 {
		meta[basetypes.MetaMybatisBindVars] = binds
	}
}

func myBatisDynamicSQLMeta(raw []byte) (tags, params, binds []string) {
	text := string(raw)
	seenTags := map[string]bool{}
	for _, tag := range []string{"if", "choose", "when", "otherwise", "foreach", "trim", "where", "set", "bind", "include"} {
		if strings.Contains(strings.ToLower(text), "<"+tag) && !seenTags[tag] {
			seenTags[tag] = true
			tags = append(tags, tag)
		}
	}
	for i := 0; i < len(text); {
		start := strings.IndexAny(text[i:], "#$")
		if start < 0 {
			break
		}
		start += i
		if start+1 >= len(text) || text[start+1] != '{' {
			i = start + 1
			continue
		}
		close := strings.IndexByte(text[start+2:], '}')
		if close < 0 {
			break
		}
		value := strings.TrimSpace(text[start+2 : start+2+close])
		if value != "" {
			parts := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ':' || r == ' ' })
			if len(parts) > 0 && !containsString(params, parts[0]) {
				params = append(params, parts[0])
			}
		}
		i = start + close + 3
	}
	for offset := 0; ; {
		i := strings.Index(strings.ToLower(text[offset:]), "<bind")
		if i < 0 {
			break
		}
		i += offset
		name := strings.Index(strings.ToLower(text[i:]), "name=")
		if name < 0 {
			break
		}
		name += i + len("name=")
		if name >= len(text) {
			break
		}
		quote := text[name]
		if quote != '\'' && quote != '"' {
			break
		}
		end := strings.IndexByte(text[name+1:], quote)
		if end < 0 {
			break
		}
		value := strings.TrimSpace(text[name+1 : name+1+end])
		if value != "" && !containsString(binds, value) {
			binds = append(binds, value)
		}
		offset = name + end + 1
	}
	for _, collection := range myBatisTagAttributeValues(text, "foreach", "collection") {
		if collection != "" && !containsString(params, collection) {
			params = append(params, collection)
		}
	}
	return tags, params, binds
}

func myBatisTagAttributeValues(text, tag, attr string) []string {
	lower := strings.ToLower(text)
	needle := "<" + strings.ToLower(tag)
	attrNeedle := strings.ToLower(attr) + "="
	var values []string
	for offset := 0; ; {
		start := strings.Index(lower[offset:], needle)
		if start < 0 {
			break
		}
		start += offset
		end := strings.IndexByte(lower[start:], '>')
		if end < 0 {
			break
		}
		end += start
		segment := lower[start:end]
		attrPos := strings.Index(segment, attrNeedle)
		if attrPos >= 0 {
			valueStart := start + attrPos + len(attrNeedle)
			if valueStart < len(text) && (text[valueStart] == '\'' || text[valueStart] == '"') {
				quote := text[valueStart]
				valueEnd := strings.IndexByte(text[valueStart+1:end], quote)
				if valueEnd >= 0 {
					value := strings.TrimSpace(text[valueStart+1 : valueStart+1+valueEnd])
					if value != "" && !containsString(values, value) {
						values = append(values, value)
					}
				}
			}
		}
		offset = end + 1
	}
	return values
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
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

// Compile-time check: ensures MyBatisExtractor fully implements the basetypes.Extractor interface.
var _ basetypes.Extractor = (*MyBatisExtractor)(nil)
