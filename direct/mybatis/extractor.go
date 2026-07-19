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
func myBatisToNode(namespace, id string, kind basetypes.NodeKind) basetypes.ToNode {
	return basetypes.ToNode{
		NodeKind:   kind,
		Name:       id,
		PkgName:    namespace,
		Language:   "mybatis",
		IsResolved: true,
	}
}

// myBatisResolvedNodeID 生成 MyBatis 已解析节点的 ID（用于 Node.ID）
// 包含 FilePath+StartLine，确保 isComplete() 返回 true → RSV 前缀
func myBatisResolvedNodeID(filePath, namespace, id string, kind basetypes.NodeKind, startLine int) string {
	return basetypes.ToNode{
		NodeKind:   kind,
		Name:       id,
		PkgName:    namespace,
		Language:   "mybatis",
		FilePath:   filePath,
		StartLine:  startLine,
		IsResolved: true,
	}.ToNodeID()
}

// myBatisUnresolvedToNode 构造 MyBatis 未解析引用的 ToNode（通过 MakeEdge 统一创建边）
func myBatisUnresolvedToNode(namespace, id string) basetypes.ToNode {
	return basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       id,
		PkgName:    namespace,
		QualName:   "mybatis",
		IsResolved: false,
	}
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

// Extract 直接实现 basetypes.Extractor 接口，自管理 XML 解析和节点/边创建
func (e *MyBatisExtractor) Extract(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	return e.ExtractWithContext(filePath, src, nil)
}

// ExtractWithContext 使用 parser 上下文解析 MyBatis XML。
//
// 入参说明：
//   - filePath 是待解析 XML 文件路径。
//   - src 是 XML 源码。
//   - pc 是只读 parser 上下文，可为 nil。
//
// 返回值说明：返回单文件提取结果或解析错误。
func (e *MyBatisExtractor) ExtractWithContext(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	result := &basetypes.ExtractionResult{Context: pc}
	fileNode := &basetypes.Node{
		Kind:     basetypes.KindFile,
		Name:     path.Base(filePath),
		FilePath: filePath,
		Language: "mybatis",
	}
	basetypes.ApplyParserContextToNode(fileNode, pc)
	fileNode.InitID()
	result.AddNode(fileNode)

	if !IsMyBatisMapper(src) {
		return result, nil
	}

	dec := xml.NewDecoder(bytes.NewReader(src))
	dec.Strict = false
	namespace := ""
	currentStmt := ""
	seenID := map[string]bool{}

	for {
		tok, err := dec.Token()
		if err == io.EOF || err != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		local := strings.ToLower(se.Name.Local)

		if local == "mapper" {
			if ns := myBatisAttr(se, "namespace"); ns != "" {
				namespace = ns
				if fileNode.Meta == nil {
					fileNode.Meta = make(map[string]any)
				}
				fileNode.Meta[basetypes.MetaMybatisNamespace] = ns
			}
			continue
		}

		elemLine := 1 + bytes.Count(src[:myBatisClampOffset(dec.InputOffset(), len(src))], []byte{'\n'})

		if local == "sql" {
			fragID := myBatisAttr(se, "id")
			if fragID == "" || namespace == "" {
				continue
			}
			fragToNode := myBatisToNode(namespace, fragID, basetypes.KindFunction)
			fragNodeID := myBatisResolvedNodeID(filePath, namespace, fragID, basetypes.KindFunction, elemLine)
			if !seenID[myBatisFragKeyPrefix+fragID] {
				seenID[myBatisFragKeyPrefix+fragID] = true
				node := &basetypes.Node{
					ID: fragNodeID, Kind: basetypes.KindFunction, Name: fragID,
					FilePath:  filePath,
					StartLine: elemLine, EndLine: elemLine, Language: "mybatis",
					Meta: map[string]any{
						basetypes.MetaMybatisNamespace: namespace,
						basetypes.MetaMybatisFragment:  true,
					},
				}
				result.AddNode(node)
				result.AddEdge(basetypes.MakeEdge(filePath, fragToNode, basetypes.EdgeDefines, filePath, elemLine))
			}
			currentStmt = fragNodeID
			continue
		}

		if local == "include" {
			refid := myBatisAttr(se, "refid")
			if refid == "" || currentStmt == "" {
				continue
			}
			ns, id := namespace, refid
			if i := strings.LastIndexByte(refid, '.'); i >= 0 {
				ns = refid[:i]
				id = refid[i+1:]
			}
			edge := basetypes.MakeEdgeWithMeta(
				currentStmt, myBatisToNode(ns, id, basetypes.KindFunction),
				basetypes.EdgeReferences, filePath, elemLine,
				map[string]any{"refid": refid},
			)
			edge.Via = basetypes.ViaMybatisInclude
			result.AddEdge(edge)
			continue
		}

		if !myBatisStatementElems[local] {
			continue
		}
		stmtID := myBatisAttr(se, "id")
		if stmtID == "" || namespace == "" || seenID[stmtID] {
			continue
		}
		seenID[stmtID] = true

		stmtOffset := int(myBatisClampOffset(dec.InputOffset(), len(src)))
		startLine := 1 + bytes.Count(src[:stmtOffset], []byte{'\n'})
		sql := myBatisStatementSQL(src, stmtOffset)

		stmtToNode := myBatisToNode(namespace, stmtID, basetypes.KindMethod)
		stmtNodeID := myBatisResolvedNodeID(filePath, namespace, stmtID, basetypes.KindMethod, startLine)
		stmt := &basetypes.Node{
			ID:        stmtNodeID,
			Kind:      basetypes.KindMethod,
			Name:      stmtID,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   startLine,
			Language:  "mybatis",
			Meta: map[string]any{
				basetypes.MetaMybatisNamespace: namespace,
				basetypes.MetaMybatisStatement: stmtID,
				basetypes.MetaMybatisSQLKind:   local,
				basetypes.MetaMybatisSQL:       sql,
			},
		}
		if rt := myBatisAttr(se, "resultType"); rt != "" {
			stmt.Meta[basetypes.MetaMybatisResultType] = rt
		}
		if rm := myBatisAttr(se, "resultMap"); rm != "" {
			stmt.Meta[basetypes.MetaMybatisResultMap] = rm
		}
		if pt := myBatisAttr(se, "parameterType"); pt != "" {
			stmt.Meta[basetypes.MetaMybatisParameterType] = pt
		}
		result.AddNode(stmt)
		currentStmt = stmtNodeID

		result.AddEdge(basetypes.MakeEdge(filePath, stmtToNode, basetypes.EdgeDefines, filePath, startLine))
		edge := basetypes.MakeEdgeWithMeta(
			stmtNodeID, myBatisUnresolvedToNode(namespace, stmtID),
			basetypes.EdgeCalls, filePath, startLine,
			map[string]any{
				"mybatis_namespace": namespace,
				"mybatis_statement": stmtID,
			},
		)
		edge.Via = basetypes.ViaMybatisMapper
		result.AddEdge(edge)
	}
	return result, nil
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
var _ basetypes.ContextExtractor = (*MyBatisExtractor)(nil)
