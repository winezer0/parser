package gosqlutils

import "regexp"

// TableRef represents a parsed table reference.
type TableRef struct {
	Table  string // Table name with quotes stripped; for schema.table, only the last segment is kept.
	Schema string // Optional schema name; empty string if none.
	Op     string // Canonical operation type: select, insert, update, delete, truncate.
}

// ColumnRef represents a parsed column reference.
// If the column appears in a select list, WHERE, ORDER BY, or GROUP BY clause, the
// operation type is "read". If it appears in an INSERT column list or UPDATE assignment,
// the operation type is "write". Table records the owning table; for multi-table JOIN
// queries, only the first table reference is associated, because precise column-to-table
// attribution requires a full SQL parser.
type ColumnRef struct {
	Schema string // Schema name.
	Table  string // Table name.
	Column string // Column name.
	Op     string // Operation type: read / write.
}

// CreateColumn represents a column defined in a CREATE TABLE statement. The Type field
// attempts to extract the leading data type identifier; it is set to empty when unrecognized.
type CreateColumn struct {
	Name string
	Type string
}

// CreateTableDef encapsulates a single CREATE TABLE statement and all its columns.
// Similar in purpose to TableRef, it is dedicated to schema-collection scenarios where
// columns need to be treated as independent graph nodes, such as migration files or
// production database DDL.
type CreateTableDef struct {
	Schema  string
	Table   string
	Columns []CreateColumn
}

// createTableRe matches various CREATE TABLE [IF NOT EXISTS] statements, supporting four
// common identifier quoting styles. This regex is used by ExtractCreateTables for parsing
// migration files; it serves a different purpose than ExtractTables, which parses queries.
var createTableRe = regexp.MustCompile(`(?i)\bCREATE\s+(?:GLOBAL\s+TEMPORARY\s+|LOCAL\s+TEMPORARY\s+|TEMPORARY\s+|TEMP\s+|UNLOGGED\s+)?TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`)

// insertColsRe matches `INSERT INTO table(col1, col2, ...)` statements, supporting
// schema-qualified table names.
var insertColsRe = regexp.MustCompile(`(?is)\bINSERT\s+INTO\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)\s*\(([^)]*)\)`)

// updateSetRe matches `UPDATE table SET col = ..., col2 = ...` statements, capturing
// the table name and SET clause content. Matching stops at WHERE, RETURNING, semicolon,
// or end of statement.
var updateSetRe = regexp.MustCompile(`(?is)\bUPDATE\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)\s+SET\s+(.+?)(?:\bWHERE\b|\bRETURNING\b|;|$)`)

// selectFromRe matches single-table query statements `SELECT cols FROM table` (without
// JOINs). The v1 implementation cannot attribute columns to their owning tables in
// multi-table queries, so JOIN queries produce no column associations.
var selectFromRe = regexp.MustCompile(`(?is)\bSELECT\s+(.+?)\s+FROM\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)\b`)

// joinDetectRe detects whether a statement contains a JOIN; if so, SELECT columns are
// not parsed. The v1 implementation prioritizes accuracy over coverage.
var joinDetectRe = regexp.MustCompile(`(?i)\bJOIN\b`)

// selectNoFromRe matches SELECT statements without a FROM clause (e.g. SELECT 1 AS id).
// This regex is a fallback that only applies when the statement has no FROM at all;
// selectFromRe takes priority.
var selectNoFromRe = regexp.MustCompile(`(?is)\bSELECT\s+(.+?)\s*(?:;|$)`)

// tableConstraintHeads holds the leading keywords of table-level constraints in CREATE
// TABLE statements. Entries starting with these keywords are not treated as columns.
var tableConstraintHeads = map[string]bool{
	"PRIMARY": true, "FOREIGN": true, "CONSTRAINT": true, "UNIQUE": true,
	"CHECK": true, "EXCLUDE": true, "LIKE": true, "PARTITION": true,
	"INDEX": true, "KEY": true,
}

// tableRefPatterns enumerates all SQL clauses that reference tables. Each regex captures
// only the table identifier; matching is case-insensitive. SQL keywords are conventionally
// uppercase, but the patterns accept mixed-case input.
var tableRefPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bFROM\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bJOIN\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bINSERT\s+INTO\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bUPDATE\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bDELETE\s+FROM\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bTRUNCATE\s+(?:TABLE\s+)?([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
}
