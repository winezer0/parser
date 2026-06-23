// Package sql 包用于解析代码中的SQL字符串常量，提取其中引用的数据表。
// 主要供各类语言解析器使用：当检测到程序调用数据库执行接口（如 db.Query、db.Exec、sqlx.NamedExec 等）
// 且首个入参为字符串常量时，会通过 ExtractTables 提取表名；
// 再由调用方生成表节点与查询关联边。
//
// 版本v1实现方案：基于正则表达式，解析 FROM / JOIN / INSERT INTO / UPDATE / DELETE FROM 等子句中的表。
// 该方案仅匹配常规写法，无需引入完整SQL解析器。
//
// 优缺点说明：
//
//   - 通过字符串拼接、查询构造器动态生成的SQL无法被识别。对此类场景，工具会降级使用文本检索；
//     这也是v1版本针对复杂提取场景的统一策略。
//
//   - 支持带引号的标识符（"foo"、[foo]）以及带模式的大小写敏感表名（schema.table）；
//     正则会自动去除标识符外层引号，并保留模式信息存入元数据。
//
//   - 若将SQL关键字用作标识符（如 FROM "from"），会被误判为关键字。
//     后续版本可增加关键字过滤逻辑优化，v1版本暂保留该问题。
//
//   - 依据规范，该功能默认关闭，需手动开启SQL检测开关；
//     由于字面量SQL误报较多，采用按需启用的设计更为合理。
package sql

import (
	"regexp"
	"strings"
)

// canonicalOp 将 SQL 子句关键字转换为统一的操作标识，
// 方便后续按操作类型做筛选查询（例如：找出所有执行清空表操作的服务）。
func canonicalOp(clauseHead string) string {
	switch strings.ToUpper(strings.Fields(clauseHead)[0]) {
	case "FROM", "JOIN":
		return "select"
	case "INSERT":
		return "insert"
	case "UPDATE":
		return "update"
	case "DELETE":
		return "delete"
	case "TRUNCATE":
		return "truncate"
	}
	return ""
}

// stripQuoting 移除 SQL 标识符的三类引号：ANSI 标准双引号、MySQL 反引号、T-SQL 方括号。
// 若无合法包裹引号，则直接返回原内容。
func stripQuoting(name string) string {
	name = strings.TrimSpace(name)
	if len(name) >= 2 {
		first, last := name[0], name[len(name)-1]
		switch {
		case first == '"' && last == '"',
			first == '`' && last == '`',
			first == '[' && last == ']':
			return name[1 : len(name)-1]
		}
	}
	return name
}

// balancedParenBody 截取字符串中，从起始位置 `from` 开始遇到的第一个左括号，
// 及其匹配的右括号之间的内容。若无合法成对括号（例如 CREATE TABLE ... AS SELECT、
// CREATE TABLE x LIKE y 这类语句），则返回空字符串。
func balancedParenBody(s string, from int) string {
	open := strings.IndexByte(s[from:], '(')
	if open < 0 {
		return ""
	}
	start := from + open
	depth := 0
	inSingle, inDouble := false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		switch {
		case inSingle:
			if c == '\'' {
				inSingle = false
			}
		case inDouble:
			if c == '"' {
				inDouble = false
			}
		case c == '\'':
			inSingle = true
		case c == '"':
			inDouble = true
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return s[start+1 : i]
			}
		}
	}
	return ""
}

// isPlainSQLIdent 判断字符串是否为合法的纯 SQL 标识符：首字符为字母或下划线，
// 后续字符可使用字母、数字、下划线。该方法会过滤函数调用、通配符、算术表达式等内容。
func isPlainSQLIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isAlpha {
				return false
			}
		} else if !isAlpha && !isDigit {
			return false
		}
	}
	return true
}

// lastTopLevelAS 返回字符串中**括号层级为0**的最后一个 ` AS ` 关键字的字节下标，
// 未找到则返回 -1，匹配不区分大小写。
// 可避免把类型转换语句（如 CAST(x AS int)）内部的 AS，误判为查询列别名的 AS。
func lastTopLevelAS(seg string) int {
	upper := strings.ToUpper(seg)
	depth := 0
	last := -1
	for i := 0; i+4 <= len(upper); i++ {
		switch upper[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		}
		if depth == 0 && upper[i:i+4] == " AS " {
			last = i
		}
	}
	return last
}

// splitColumnList 解析逗号分隔的字段列表（适用于 INSERT 和 SELECT 查询列），返回纯字段名。
// 若字段带有别名（col AS alias），会还原为原始字段名；函数调用与表达式会被过滤，不做返回。
func splitColumnList(list string) []string {
	out := []string{}
	depth := 0
	cur := strings.Builder{}
	flush := func() {
		s := strings.TrimSpace(cur.String())
		cur.Reset()
		if s == "" {
			return
		}
		// Strip trailing AS alias.
		if idx := strings.LastIndex(strings.ToUpper(s), " AS "); idx >= 0 {
			s = strings.TrimSpace(s[:idx])
		}
		// Strip table prefix `tbl.col` → `col`.
		if idx := strings.LastIndex(s, "."); idx >= 0 {
			s = s[idx+1:]
		}
		s = strings.TrimSpace(stripQuoting(s))
		// Reject bare expressions (function calls, arithmetic, *).
		if s == "" || s == "*" || !isPlainSQLIdent(s) {
			return
		}
		out = append(out, s)
	}
	for i := 0; i < len(list); i++ {
		c := list[i]
		switch c {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				flush()
				continue
			}
		}
		cur.WriteByte(c)
	}
	flush()
	return out
}

// splitSetAssignments 解析 UPDATE 语句的 SET 子句（如 `col = ?, col2 = fn(x)`），
// 返回被写入的字段名。会忽略等号右侧的表达式；形如 `表名.字段名` 的引用，仅保留字段名部分。
func splitSetAssignments(set string) []string {
	out := []string{}
	depth := 0
	cur := strings.Builder{}
	flush := func() {
		seg := strings.TrimSpace(cur.String())
		cur.Reset()
		if seg == "" {
			return
		}
		eq := strings.Index(seg, "=")
		if eq < 0 {
			return
		}
		name := strings.TrimSpace(seg[:eq])
		if idx := strings.LastIndex(name, "."); idx >= 0 {
			name = name[idx+1:]
		}
		name = strings.TrimSpace(stripQuoting(name))
		if name != "" && isPlainSQLIdent(name) {
			out = append(out, name)
		}
	}
	for i := 0; i < len(set); i++ {
		c := set[i]
		switch c {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				flush()
				continue
			}
		}
		cur.WriteByte(c)
	}
	flush()
	return out
}

// splitSchemaTable 拆分 `模式.表名` 格式的字符串。
// 对于 `库.模式.表名` 这类多段名称，仅保留后两段作为模式和表名；
// 最左侧的库层级在图谱查询中一般无实际用处。
func splitSchemaTable(name string) (schema, table string) {
	if i := strings.LastIndex(name, "."); i >= 0 {
		schema = name[:i]
		table = name[i+1:]
		// If the schema piece itself has a database segment, keep
		// only the immediate parent.
		if j := strings.LastIndex(schema, "."); j >= 0 {
			schema = schema[j+1:]
		}
		return strings.TrimSpace(stripQuoting(schema)), strings.TrimSpace(stripQuoting(table))
	}
	return "", strings.TrimSpace(name)
}

// parseColumnDefs 将建表语句的括号内容按**顶层逗号**拆分，
// 把每条非约束项的首个标识符解析为字段。
func parseColumnDefs(body string) []CreateColumn {
	var cols []CreateColumn
	seen := make(map[string]struct{})
	for _, seg := range splitTopLevel(body, ',') {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		fields := strings.Fields(seg)
		if len(fields) == 0 {
			continue
		}
		if tableConstraintHeads[strings.ToUpper(stripQuoting(fields[0]))] {
			continue
		}
		name := stripQuoting(fields[0])
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		typ := ""
		if len(fields) > 1 {
			typ = fields[1]
		}
		cols = append(cols, CreateColumn{Name: name, Type: typ})
	}
	return cols
}

// splitTopLevel 在括号层级为 0 的位置，使用分隔符拆分字符串；
// 忽略单/双引号、括号内部出现的分隔符。
func splitTopLevel(s string, sep byte) []string {
	var parts []string
	depth := 0
	inSingle, inDouble := false, false
	last := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inSingle:
			if c == '\'' {
				inSingle = false
			}
		case inDouble:
			if c == '"' {
				inDouble = false
			}
		case c == '\'':
			inSingle = true
		case c == '"':
			inDouble = true
		case c == '(':
			depth++
		case c == ')':
			if depth > 0 {
				depth--
			}
		case c == sep && depth == 0:
			parts = append(parts, s[last:i])
			last = i + 1
		}
	}
	return append(parts, s[last:])
}

// deleteFromMaskRe maskDeleteFromForFromPattern 将语句 "DELETE FROM" 里的 FROM 替换为自定义占位符，
// 防止单独匹配 FROM 的正则重复捕获同一张表引用。
// 占位符 __GFOX_FROM__ 不会出现在正常 SQL 中，且可被正则字符集正常忽略；
// 而匹配 DELETE FROM 的正则仍会基于原始语句正常完成匹配。
func maskDeleteFromForFromPattern(query string) string {
	var deleteFromMaskRe = regexp.MustCompile(`(?i)\b(DELETE)\s+FROM\b`)
	return deleteFromMaskRe.ReplaceAllString(query, "$1 __GFOX_FROM__")
}

// splitProjectionList 解析 SELECT 查询列列表，返回结果集中的字段名：
// 存在别名则取别名，无别名则使用原始字段名。
// 本函数与 splitColumnList 不同：后者会把 `col AS alias` 还原为原始字段名（用于追溯源表读写），
// 而本场景下，别名本身就是查询输出的字段名。
func splitProjectionList(list string) []string {
	out := []string{}
	depth := 0
	cur := strings.Builder{}
	flush := func() {
		seg := strings.TrimSpace(cur.String())
		cur.Reset()
		if seg == "" {
			return
		}
		if idx := lastTopLevelAS(seg); idx >= 0 {
			alias := strings.TrimSpace(stripQuoting(strings.TrimSpace(seg[idx+4:])))
			if isPlainSQLIdent(alias) {
				out = append(out, alias)
			}
			return
		}
		// No alias: strip a `tbl.` qualifier, require a bare identifier.
		s := seg
		if i := strings.LastIndex(s, "."); i >= 0 {
			s = s[i+1:]
		}
		s = strings.TrimSpace(stripQuoting(s))
		if s != "" && s != "*" && isPlainSQLIdent(s) {
			out = append(out, s)
		}
	}
	for i := 0; i < len(list); i++ {
		c := list[i]
		switch c {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				flush()
				continue
			}
		}
		cur.WriteByte(c)
	}
	flush()
	return out
}
