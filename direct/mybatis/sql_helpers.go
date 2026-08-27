package mybatis

import (
	"bytes"
	"encoding/xml"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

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
