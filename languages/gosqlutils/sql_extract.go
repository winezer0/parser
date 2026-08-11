package gosqlutils

import (
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// TableNodeID generates a canonical unique identifier for a table reference.
// It uses the unified ToNode format so that table namespaces are consistent with
// other node IDs.
//
// dialect is the SQL dialect identifier, e.g. postgres, mysql, sqlite, generic.
// Including the dialect in the ID allows distinguishing same-named tables across
// different databases within the same relation graph. When the caller cannot
// determine the dialect, "generic" is used as the default.
func TableNodeID(dialect, schema, table string) string {
	return TableNodeIDWithContext(dialect, schema, table, nil)
}

// TableNodeIDWithContext generates a table node ID with the given ParserContext.
func TableNodeIDWithContext(dialect, schema, table string, pc *basetypes.ParserContext) string {
	if dialect == "" {
		dialect = "generic"
	}
	return basetypes.ToNodeIDWithContext(basetypes.ToNode{
		NodeKind:   basetypes.KindTable,
		Name:       table,
		QualName:   sqlQualifiedName(schema, table),
		PkgName:    dialect,
		IsResolved: true,
	}, pc)
}

// ColumnNodeID generates a canonical unique identifier for a column.
func ColumnNodeID(dialect, schema, table, column string) string {
	return ColumnNodeIDWithContext(dialect, schema, table, column, nil)
}

// ColumnNodeIDWithContext generates a column node ID with the given ParserContext.
func ColumnNodeIDWithContext(dialect, schema, table, column string, pc *basetypes.ParserContext) string {
	if dialect == "" {
		dialect = "generic"
	}
	tableName := sqlQualifiedName(schema, table)
	return basetypes.ToNodeIDWithContext(basetypes.ToNode{
		NodeKind:   basetypes.KindColumn,
		Name:       column,
		QualName:   sqlQualifiedName(tableName, column),
		PkgName:    dialect,
		TypeName:   tableName,
		IsResolved: true,
	}, pc)
}

func sqlQualifiedName(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, ".")
}

// ExtractTables scans a SQL statement and returns the deduplicated set of table
// references. The result order matches the order in which tables appear in the
// original text, ensuring comparable results across repeated executions.
func ExtractTables(query string) []TableRef {
	if query == "" {
		return nil
	}
	seen := make(map[string]struct{})
	var refs []TableRef

	// `DELETE FROM` would be matched both by the DELETE FROM pattern and incorrectly
	// by the standalone FROM pattern, causing the same table to be marked as both a
	// select and a delete. Therefore, compound keywords are processed first: the
	// relevant text is masked to prevent the FROM regex from double-matching.
	working := maskDeleteFromForFromPattern(query)

	for i, re := range tableRefPatterns {
		// The FROM pattern (index 0) matches against the masked text;
		// the DELETE FROM pattern (index 4) matches against the original text first.
		text := query
		if i == 0 {
			text = working
		}
		matches := re.FindAllStringSubmatch(text, -1)
		for _, m := range matches {
			if len(m) < 2 {
				continue
			}
			schema, table := splitSchemaTable(stripQuoting(m[1]))
			if table == "" {
				continue
			}
			op := canonicalOp(m[0])
			key := op + "::" + schema + "::" + table
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			refs = append(refs, TableRef{
				Table:  table,
				Schema: schema,
				Op:     op,
			})
		}
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].Op != refs[j].Op {
			return refs[i].Op < refs[j].Op
		}
		if refs[i].Schema != refs[j].Schema {
			return refs[i].Schema < refs[j].Schema
		}
		return refs[i].Table < refs[j].Table
	})
	return refs
}

// ExtractColumns scans a SQL statement and extracts all column references.
// The Op field distinguishes read vs. write operations, enabling callers to generate
// column-read and column-write association edges.
//
// v1 design limitations:
//   - SELECT * wildcards produce no column associations.
//   - Multi-table queries containing JOINs produce no column parsing.
//   - Columns that are functions, expressions, or CASE statements produce no associations.
//   - WHERE clauses only extract column-read relations when the right-hand side is a bare column name.
func ExtractColumns(query string) []ColumnRef {
	if query == "" {
		return nil
	}
	var out []ColumnRef
	seen := map[string]struct{}{}
	add := func(c ColumnRef) {
		key := c.Op + "::" + c.Schema + "::" + c.Table + "::" + c.Column
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, c)
	}

	// INSERT INTO tbl (col1, col2, ...) → writes.
	for _, m := range insertColsRe.FindAllStringSubmatch(query, -1) {
		schema, table := splitSchemaTable(stripQuoting(m[1]))
		if table == "" {
			continue
		}
		for _, c := range splitColumnList(m[2]) {
			add(ColumnRef{Schema: schema, Table: table, Column: c, Op: "write"})
		}
	}

	// UPDATE tbl SET col = ..., col2 = ... → writes.
	for _, m := range updateSetRe.FindAllStringSubmatch(query, -1) {
		schema, table := splitSchemaTable(stripQuoting(m[1]))
		if table == "" {
			continue
		}
		for _, c := range splitSetAssignments(m[2]) {
			add(ColumnRef{Schema: schema, Table: table, Column: c, Op: "write"})
		}
	}

	// SELECT col1, col2 FROM tbl (single-table) → reads.
	if !joinDetectRe.MatchString(query) {
		for _, m := range selectFromRe.FindAllStringSubmatch(query, -1) {
			projection := strings.TrimSpace(m[1])
			schema, table := splitSchemaTable(stripQuoting(m[2]))
			if table == "" {
				continue
			}
			if projection == "*" || projection == "" {
				continue
			}
			for _, c := range splitColumnList(projection) {
				add(ColumnRef{Schema: schema, Table: table, Column: c, Op: "read"})
			}
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Op != out[j].Op {
			return out[i].Op < out[j].Op
		}
		if out[i].Schema != out[j].Schema {
			return out[i].Schema < out[j].Schema
		}
		if out[i].Table != out[j].Table {
			return out[i].Table < out[j].Table
		}
		return out[i].Column < out[j].Column
	})
	return out
}

// ExtractCreateTables extracts tables defined by CREATE TABLE statements in a SQL file.
// Schema-qualified names preserve the schema information; outer identifier quotes are
// automatically stripped; the operation type is always "create".
//
// This function is specifically designed for parsing DDL files such as database migration
// scripts, not inline query statements in code. It intentionally does not parse DROP TABLE
// or ALTER TABLE statements: DROP TABLE migrations contribute no usable schema, and tracking
// incremental ALTER TABLE changes would require maintaining migration execution order,
// which is beyond the v1 design scope.
func ExtractCreateTables(source string) []TableRef {
	if source == "" {
		return nil
	}
	matches := createTableRe.FindAllStringSubmatch(source, -1)
	seen := make(map[string]struct{})
	var refs []TableRef
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		schema, table := splitSchemaTable(stripQuoting(m[1]))
		if table == "" {
			continue
		}
		key := schema + "::" + table
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		refs = append(refs, TableRef{
			Table:  table,
			Schema: schema,
			Op:     "create",
		})
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].Schema != refs[j].Schema {
			return refs[i].Schema < refs[j].Schema
		}
		return refs[i].Table < refs[j].Table
	})
	return refs
}

// ExtractCreateTablesWithColumns parses CREATE TABLE statements and their column lists
// from SQL DDL. It tracks parenthesis depth and quote ranges so that parenthesized types
// like VARCHAR(255) and NUMERIC(10,2) are preserved intact. It splits only at top-level
// commas and identifies the first identifier of each non-constraint entry as a column.
// This function uses a heuristic parsing approach with no dependency on a full SQL parser,
// consistent with the design of other components in this package. Results are deduplicated
// by "schema + table" and returned in a stable order.
func ExtractCreateTablesWithColumns(source string) []CreateTableDef {
	if source == "" {
		return nil
	}
	locs := createTableRe.FindAllStringSubmatchIndex(source, -1)
	seen := make(map[string]struct{})
	var out []CreateTableDef
	for _, loc := range locs {
		if len(loc) < 4 || loc[2] < 0 {
			continue
		}
		schema, table := splitSchemaTable(stripQuoting(source[loc[2]:loc[3]]))
		if table == "" {
			continue
		}
		key := schema + "::" + table
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		def := CreateTableDef{Schema: schema, Table: table}
		if body := balancedParenBody(source, loc[3]); body != "" {
			def.Columns = parseColumnDefs(body)
		}
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Schema != out[j].Schema {
			return out[i].Schema < out[j].Schema
		}
		return out[i].Table < out[j].Table
	})
	return out
}

// ProjectionColumns returns the final output column names of a query, i.e. the columns
// contained in the result set. It differs from ExtractColumns: the latter identifies
// columns read from or written to source tables, while this function extracts the columns
// returned by the query. It is primarily used by data-model parsers such as dbt and SQLMesh
// to record the model's own columns.
//
// Parsing rules: if a select item has an alias (e.g. total AS order_total), the alias is
// used as the output column name; otherwise the raw column name is extracted (e.g.
// customers.id yields only "id"). Pure expressions, unaliased function calls, and
// wildcards (*, table.*) produce no column names.
//
// Heuristic parsing rules (consistent with the v1 regex approach in this package):
// the last SELECT ... FROM group in the statement is taken as the output columns — CTEs
// and subqueries typically appear earlier, and the outermost final SELECT is what the
// statement returns. If the statement has no FROM clause at all, the trailing SELECT
// portion is used. For subquery select items or final queries containing JOINs, the
// function makes a best-effort extraction of recognizable bare column names.
func ProjectionColumns(query string) []string {
	if query == "" {
		return nil
	}
	var projection string
	if all := selectFromRe.FindAllStringSubmatch(query, -1); len(all) > 0 {
		projection = strings.TrimSpace(all[len(all)-1][1])
	} else if m := selectNoFromRe.FindStringSubmatch(query); m != nil {
		projection = strings.TrimSpace(m[1])
	}
	if projection == "" || projection == "*" {
		return nil
	}
	cols := splitProjectionList(projection)
	seen := make(map[string]struct{}, len(cols))
	out := cols[:0]
	for _, c := range cols {
		if _, dup := seen[c]; dup {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	return out
}
