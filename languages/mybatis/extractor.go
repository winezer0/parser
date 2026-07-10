package mybatis

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	sitter "github.com/winezer0/parser/tsitter"
)

type MyBatisExtractor struct{}

func NewMyBatisExtractor() *MyBatisExtractor { return &MyBatisExtractor{} }

func (e *MyBatisExtractor) Language() string     { return "mybatis" }
func (e *MyBatisExtractor) Extensions() []string { return []string{".xml"} }

var myBatisStatementElems = map[string]bool{
	"select": true, "insert": true, "update": true, "delete": true,
}

// myBatisToNode 构造 MyBatis 实体的 ToNode（通过 MakeEdge 统一创建边）
func myBatisToNode(namespace, id string, kind basetypes.NodeKind) basetypes.ToNode {
	return basetypes.ToNode{
		NodeKind:   kind,
		Name:       id,
		PkgName:    namespace,
		Language:   "mybatis",
		IsResolved: true,
	}
}

// myBatisNodeID 生成 MyBatis 节点 ID（用于 Node.ID 字段）
func myBatisNodeID(namespace, id string, kind basetypes.NodeKind) string {
	return myBatisToNode(namespace, id, kind).ToNodeID()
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

// myBatisUnresolvedRefID 生成 MyBatis 未解析引用 ID（用于 Node.ID / 比较等场景）
func myBatisUnresolvedRefID(namespace, id string) string {
	return myBatisUnresolvedToNode(namespace, id).ToNodeID()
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

// Extract 内部委托给 LightweightPipeline（grammar=nil，自管理 XML 解析）
func (e *MyBatisExtractor) Extract(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	lp := pipeline.NewLightweightPipeline("mybatis", []string{".xml"}, nil, e.doExtract)
	return lp.Extract(filePath, src)
}

// doExtract MyBatis 的提取实现，由 LightweightPipeline 在创建好 NodeEmitter 后调用
func (e *MyBatisExtractor) doExtract(root *sitter.Node, src []byte, em *basetypes.NodeEmitter) error {
	if !IsMyBatisMapper(src) {
		return nil
	}

	// 查找文件节点以写入 mybatis_namespace 元数据
	fileNode := em.Result.Nodes[0]

	dec := xml.NewDecoder(bytes.NewReader(src))
	dec.Strict = false
	namespace := ""
	currentStmt := ""
	seenID := map[string]bool{}
	filePath := em.FilePath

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
				fileNode.Meta["mybatis_namespace"] = ns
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
			fragNodeID := fragToNode.ToNodeID()
			if !seenID["sql:"+fragID] { //TODO 硬编码问题
				seenID["sql:"+fragID] = true
				node := &basetypes.Node{
					ID: fragNodeID, Kind: basetypes.KindFunction, Name: fragID,
					FilePath:  filePath,
					StartLine: elemLine, EndLine: elemLine, Language: "mybatis",
					Meta: map[string]any{
						"mybatis_namespace": namespace,
						"mybatis_fragment":  true,
					},
				}
				em.Result.AddNode(node)
				em.Result.AddEdge(basetypes.MakeEdge(filePath, fragToNode, basetypes.EdgeDefines, filePath, elemLine))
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
			em.Result.AddEdge(basetypes.MakeEdgeWithMeta(
				currentStmt, myBatisToNode(ns, id, basetypes.KindFunction),
				basetypes.EdgeReferences, filePath, elemLine,
				map[string]any{basetypes.MetaVia: "mybatis.include", "refid": refid},
			))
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

		startLine := 1 + bytes.Count(src[:myBatisClampOffset(dec.InputOffset(), len(src))], []byte{'\n'})
		sql := myBatisStatementSQL(src, startLine)

		stmtToNode := myBatisToNode(namespace, stmtID, basetypes.KindMethod)
		stmtNodeID := stmtToNode.ToNodeID()
		stmt := &basetypes.Node{
			ID:        stmtNodeID,
			Kind:      basetypes.KindMethod,
			Name:      stmtID,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   startLine,
			Language:  "mybatis",
			Meta: map[string]any{
				"mybatis_namespace": namespace,
				"mybatis_statement": stmtID,
				"mybatis_sql_kind":  local,
				"mybatis_sql":       sql,
			},
		}
		if rt := myBatisAttr(se, "resultType"); rt != "" {
			stmt.Meta["mybatis_result_type"] = rt
		}
		if rm := myBatisAttr(se, "resultMap"); rm != "" {
			stmt.Meta["mybatis_result_map"] = rm
		}
		if pt := myBatisAttr(se, "parameterType"); pt != "" {
			stmt.Meta["mybatis_parameter_type"] = pt
		}
		em.Result.AddNode(stmt)
		currentStmt = stmtNodeID

		em.Result.AddEdge(basetypes.MakeEdge(filePath, stmtToNode, basetypes.EdgeDefines, filePath, startLine))
		em.Result.AddEdge(basetypes.MakeEdgeWithMeta(
			stmtNodeID, myBatisUnresolvedToNode(namespace, stmtID),
			basetypes.EdgeCalls, filePath, startLine,
			map[string]any{
				basetypes.MetaVia:   "mybatis.mapper",
				"mybatis_namespace": namespace,
				"mybatis_statement": stmtID,
			},
		))
	}
	return nil
}

func myBatisAttr(se xml.StartElement, local string) string {
	for _, a := range se.Attr {
		if a.Name.Local == local {
			return strings.TrimSpace(a.Value)
		}
	}
	return ""
}

func myBatisStatementSQL(src []byte, startLine1 int) string {
	off := 0
	line := 1
	for off < len(src) && line < startLine1 {
		if src[off] == '\n' {
			line++
		}
		off++
	}
	gt := bytes.IndexByte(src[off:], '>')
	if gt < 0 {
		return ""
	}
	bodyStart := off + gt + 1
	rest := src[bodyStart:]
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
