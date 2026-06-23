package langutils

import (
	"bytes"
	"encoding/xml"
	"io"
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

type MyBatisExtractor struct{}

func NewMyBatisExtractor() *MyBatisExtractor { return &MyBatisExtractor{} }

func (e *MyBatisExtractor) Language() string     { return "mybatis" }
func (e *MyBatisExtractor) Extensions() []string { return []string{".xml"} }

var myBatisStatementElems = map[string]bool{
	"select": true, "insert": true, "update": true, "delete": true,
}

// myBatisNodeID 生成 MyBatis 节点 ID（统一 ToNode 格式）
func myBatisNodeID(namespace, id string, kind basetypes.NodeKind) string {
	return string(basetypes.ToNode{
		NodeKind:   kind,
		Name:       id,
		Package:    namespace,
		Language:   "mybatis",
		IsResolved: true,
	}.ToNodeID())
}

// myBatisUnresolvedRefID 生成 MyBatis 未解析引用 ID（统一 ToNode 格式）
func myBatisUnresolvedRefID(namespace, id string) string {
	return string(basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       id,
		Package:    namespace,
		QualName:   "mybatis",
		IsResolved: false,
	}.ToNodeID())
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

func (e *MyBatisExtractor) Extract(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	result := &basetypes.ExtractionResult{}
	fileNode := &basetypes.Node{
		ID:       basetypes.NodeString(filePath),
		Kind:     basetypes.KindFile,
		Name:     path.Base(filePath),
		FilePath: filePath,
		Language: "mybatis",
	}
	result.Nodes = append(result.Nodes, fileNode)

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
				fileNode.Meta = map[string]any{"mybatis_namespace": ns}
			}
			continue
		}

		elemLine := 1 + bytes.Count(src[:myBatisClampOffset(dec.InputOffset(), len(src))], []byte{'\n'})

		if local == "sql" {
			fragID := myBatisAttr(se, "id")
			if fragID == "" || namespace == "" {
				continue
			}
			fragNodeID := myBatisNodeID(namespace, fragID, basetypes.KindFunction)
			if !seenID["sql:"+fragID] {
				seenID["sql:"+fragID] = true
				result.Nodes = append(result.Nodes, &basetypes.Node{
					ID: basetypes.NodeString(fragNodeID), Kind: basetypes.KindFunction, Name: fragID,
					FilePath:  filePath,
					StartLine: elemLine, EndLine: elemLine, Language: "mybatis",
					Meta: map[string]any{
						"mybatis_namespace": namespace,
						"mybatis_fragment":  true,
					},
				})
				result.Edges = append(result.Edges, &basetypes.Edge{
					From: basetypes.NodeString(filePath), To: basetypes.NodeString(fragNodeID), Kind: basetypes.EdgeDefines,
					SourceFile: filePath, Line: elemLine,
				})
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
			target := myBatisNodeID(ns, id, basetypes.KindFunction)
			result.Edges = append(result.Edges, &basetypes.Edge{
				From: basetypes.NodeString(currentStmt), To: basetypes.NodeString(target), Kind: basetypes.EdgeReferences,
				SourceFile: filePath, Line: elemLine,
				Meta: map[string]any{"via": "mybatis.include", "refid": refid},
			})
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

		stmtNodeID := myBatisNodeID(namespace, stmtID, basetypes.KindMethod)
		stmt := &basetypes.Node{
			ID:        basetypes.NodeString(stmtNodeID),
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
		result.Nodes = append(result.Nodes, stmt)
		currentStmt = stmtNodeID

		result.Edges = append(result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(filePath), To: basetypes.NodeString(stmtNodeID), Kind: basetypes.EdgeDefines,
			SourceFile: filePath, Line: startLine,
		})

		result.Edges = append(result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(stmtNodeID),
			To:   basetypes.NodeString(myBatisUnresolvedRefID(namespace, stmtID)),
			Kind: basetypes.EdgeCalls,
			Meta: map[string]any{
				"via":               "mybatis.mapper",
				"mybatis_namespace": namespace,
				"mybatis_statement": stmtID,
			},
			SourceFile: filePath,
			Line:       startLine,
		})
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
