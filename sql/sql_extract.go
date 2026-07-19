package sql

import (
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// TableNodeID 生成表引用的标准唯一标识ID。
// 使用 ToNode 统一格式，让表的命名空间与其他节点 ID 保持一致。
//
// dialect 为 SQL 方言标识，如 postgres、mysql、sqlite、generic。
// 将方言纳入ID，可在同一关系图中区分不同数据库里的同名表；
// 若调用方无法确定方言，则默认使用 generic。
func TableNodeID(dialect, schema, table string) string {
	return TableNodeIDWithContext(dialect, schema, table, nil)
}

// TableNodeIDWithContext 生成带 ParserContext 的表节点 ID。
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

// ColumnNodeID 生成字段的标准唯一标识 ID。
func ColumnNodeID(dialect, schema, table, column string) string {
	return ColumnNodeIDWithContext(dialect, schema, table, column, nil)
}

// ColumnNodeIDWithContext 生成带 ParserContext 的字段节点 ID。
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

// ExtractTables 遍历 SQL 语句，返回去重后的表引用集合。
// 结果顺序与表在原文本中出现的顺序保持一致，保证多次执行同一条查询语句时，结果可比对差异。
func ExtractTables(query string) []TableRef {
	if query == "" {
		return nil
	}
	seen := make(map[string]struct{})
	var refs []TableRef

	// `DELETE FROM` 既会被 DELETE FROM 规则正常匹配，也会被单独的 FROM 规则错误匹配，
	// 导致同一张表同时被标记为查询和删除操作。因此先处理组合关键字，
	// 对对应内容做掩码处理，避免被 FROM 正则重复匹配，再解析其余内容。
	working := maskDeleteFromForFromPattern(query)

	for i, re := range tableRefPatterns {
		// 索引为0的 FROM 规则使用掩码后的文本进行匹配；
		// 索引为4的 DELETE FROM 规则使用原始文本优先完成自身匹配。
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

// ExtractColumns 遍历 SQL 语句，提取其中涉及的所有字段引用。
// 通过 Op 字段区分读、写操作，供上层生成字段读关联边与字段写关联边。
//
// v1 版本设计限制：
//   - 使用 SELECT * 通配符时，不生成字段关联；
//   - 包含 JOIN 的多表查询，不解析任何字段；
//   - 查询项为函数、表达式、CASE 语句时，对应字段不生成关联；
//   - WHERE 子句仅在条件右侧为纯字段名时，才会提取字段读取关系。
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

	// INSERT INTO tbl (col1, col2, …) → writes.
	for _, m := range insertColsRe.FindAllStringSubmatch(query, -1) {
		schema, table := splitSchemaTable(stripQuoting(m[1]))
		if table == "" {
			continue
		}
		for _, c := range splitColumnList(m[2]) {
			add(ColumnRef{Schema: schema, Table: table, Column: c, Op: "write"})
		}
	}

	// UPDATE tbl SET col = …, col2 = … → writes.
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

// ExtractCreateTables 提取 SQL 文件中由 CREATE TABLE 语句定义的数据表。
// 带模式前缀的名称会保留模式信息，同时自动移除标识符外层引号，操作类型固定为 create。
//
// 该函数专门用于解析数据库迁移脚本这类 DDL 文件，而非代码中内嵌的查询语句。
// 函数刻意不解析删表、改表语句：执行删表操作的迁移脚本不会为项目提供可用表结构；
// 而追踪改表带来的增量变化，还需要维护迁移执行顺序，超出了 v1 版本的设计范围。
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

// ExtractCreateTablesWithColumns 从SQL数据定义语句中解析建表语句及对应的字段列表。
// 解析时会跟踪括号层级与引号范围，保证 VARCHAR(255)、NUMERIC(10,2) 这类带括号的类型完整保留；
// 仅在顶层逗号处分割内容，并将非约束类条目的首个标识符识别为字段。
// 本函数采用试探性解析方案，不依赖专业SQL解析器，与包内其他组件设计保持一致。
// 最终结果会按「模式+表名」去重，并以固定顺序返回。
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

// ProjectionColumns 获取查询语句最终输出的字段名，也就是该查询结果集包含的字段。
// 它和 ExtractColumns 不同：后者用于识别查询读写源表中的字段，本函数用于提取查询返回的结果字段。
// 主要供 dbt、SQLMesh 这类数据模型解析器使用，用于记录模型自身的字段。
//
// 解析规则：若查询项设置了别名（如 total AS order_total），则取别名作为输出字段名；
// 无别名时则提取原始字段名（如 customers.id 仅保留 id）。
// 纯表达式、无别名的函数调用，以及 *、表名.* 这类通配符，均不会提取出字段名。
//
// 启发式解析规则（与包内 v1 版本正则方案保持一致）：
// 取语句中最后一组 SELECT ... FROM 作为最终输出列——公用表表达式（CTE）和子查询一般写在前面，
// 最外层最后的 SELECT 才是整条语句的返回结果。若语句完全不含 FROM 子句，则取末尾的 SELECT 部分。
// 对于查询项为子查询、或最终查询包含联表（JOIN）的场景，会尽力提取可识别的纯字段名。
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
