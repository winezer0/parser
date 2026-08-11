// Package sql parses SQL string constants embedded in source code and extracts the
// referenced tables. It is primarily used by language extractors: when a database
// execution call (e.g. db.Query, db.Exec, sqlx.NamedExec) is detected with a string
// literal as its first argument, ExtractTables extracts the table names, and the caller
// generates table nodes and query association edges.
//
// v1 implementation: regex-based parsing of tables in FROM / JOIN / INSERT INTO / UPDATE
// / DELETE FROM clauses. This approach matches only conventional SQL and requires no
// full SQL parser.
//
// Trade-offs:
//
//   - SQL dynamically generated via string concatenation or query builders cannot be
//     recognized. For such cases, the tool falls back to text search; this is the v1
//     unified strategy for complex extraction scenarios.
//
//   - Supports quoted identifiers ("foo", [foo]) and schema-qualified case-sensitive
//     table names (schema.table). The regex automatically strips outer quotes and
//     preserves schema information in metadata.
//
//   - SQL keywords used as identifiers (e.g. FROM "from") are misclassified as keywords.
//     A future version may add keyword filtering; v1 leaves this as-is.
//
//   - By design, this feature is disabled by default and must be explicitly enabled,
//     because literal-SQL false positives are common and an opt-in approach is more
//     appropriate.
package gosqlutils

import (
	"regexp"
	"strings"
)

// canonicalOp converts SQL clause keywords into a canonical operation identifier,
// enabling downstream filtering by operation type (e.g. finding all services that
// execute table-truncation operations).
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

// stripQuoting removes the three styles of SQL identifier quoting: ANSI double quotes,
// MySQL backticks, and T-SQL square brackets. If no valid surrounding quotes are found,
// the original string is returned unchanged.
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

// balancedParenBody extracts the content between the first opening parenthesis found
// starting at position `from` and its matching closing parenthesis. If no valid paired
// parentheses exist (e.g. CREATE TABLE ... AS SELECT, CREATE TABLE x LIKE y), it returns
// an empty string.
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

// isPlainSQLIdent reports whether a string is a valid bare SQL identifier: the first
// character must be a letter or underscore; subsequent characters may be letters,
// digits, or underscores. This method filters out function calls, wildcards, arithmetic
// expressions, etc.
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

// lastTopLevelAS returns the byte index of the last ` AS ` keyword at parenthesis
// depth 0 in the string, or -1 if not found. Matching is case-insensitive. This avoids
// misclassifying the AS inside type-cast expressions (e.g. CAST(x AS int)) as a column
// alias AS.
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

// splitColumnList parses a comma-separated column list (for INSERT and SELECT lists),
// returning bare column names. Aliased columns (col AS alias) are reduced to the original
// column name. Function calls and expressions are filtered out.
func splitColumnList(list string) []string {
	var out []string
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

// splitSetAssignments parses the SET clause of an UPDATE statement (e.g. `col = ?,
// col2 = fn(x)`), returning the written column names. Expressions to the right of the
// equals sign are ignored; references of the form `table.column` retain only the column
// portion.
func splitSetAssignments(set string) []string {
	var out []string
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

// splitSchemaTable splits a `schema.table` formatted string. For multi-segment names
// such as `database.schema.table`, only the last two segments are kept as schema and
// table; the leftmost database segment is generally not useful in graph queries.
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

// parseColumnDefs splits the parenthesized body of a CREATE TABLE statement at top-level
// commas and parses the first identifier of each non-constraint entry as a column.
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

// splitTopLevel splits a string at separator positions where the parenthesis depth is 0,
// ignoring separators inside single/double quotes or nested parentheses.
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

// maskDeleteFromForFromPattern replaces the FROM in "DELETE FROM" with a custom
// placeholder to prevent the standalone FROM regex from double-matching the same table
// reference. The placeholder __GFOX_FROM__ does not appear in normal SQL and is safely
// ignored by the regex character classes; the DELETE FROM regex still matches against
// the original statement.
func maskDeleteFromForFromPattern(query string) string {
	var deleteFromMaskRe = regexp.MustCompile(`(?i)\b(DELETE)\s+FROM\b`)
	return deleteFromMaskRe.ReplaceAllString(query, "$1 __GFOX_FROM__")
}

// splitProjectionList parses a SELECT projection list, returning the output column names:
// aliased columns use the alias; unaliased columns use the raw name. This function
// differs from splitColumnList: the latter reduces `col AS alias` to the original name
// (for tracing source-table reads/writes), whereas here the alias itself is the output
// column name.
func splitProjectionList(list string) []string {
	var out []string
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
