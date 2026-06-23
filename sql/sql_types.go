package sql

import "regexp"

// TableRef 表示一条解析得到的表引用信息。
type TableRef struct {
	Table  string // 去除引号后的表名；schema.table 格式仅保留最后一段
	Schema string // 可选模式名，无则为空字符串
	Op     string // 标准化操作类型：select、insert、update、delete、truncate
}

// ColumnRef 表示一条解析得到的字段引用信息。
// 若字段出现在查询列、WHERE、ORDER BY、GROUP BY 子句中，操作类型为 read（读）；
// 若出现在 INSERT 字段列表、UPDATE 赋值语句中，操作类型为 write（写）。
// Table 记录该字段所属表；对于多表联查，仅关联首个表引用，
// 因为精准匹配字段与表的归属关系需要完整的 SQL 解析器。
type ColumnRef struct {
	Schema string // 所属模式名
	Table  string // 所属表名
	Column string // 字段名
	Op     string // 操作类型：read 读 / write 写
}

// CreateColumn 表示建表语句中定义的字段。Type 字段会尽力提取首部的数据类型标识，
// 无法识别时则置为空字符串。
type CreateColumn struct {
	Name string
	Type string
}

// CreateTableDef 封装单条建表语句及其包含的所有字段。
// 该结构体与 TableRef 作用相近，专用于库结构采集场景；
// 适用于需要将字段作为独立图谱节点的场景，例如迁移文件、线上数据库 DDL。
type CreateTableDef struct {
	Schema  string
	Table   string
	Columns []CreateColumn
}

// createTableRe 用于匹配各类 CREATE TABLE [IF NOT EXISTS] 建表语句，
// 同时兼容四种主流的标识符引号格式。该正则供 ExtractCreateTables 解析迁移文件使用，
// 它和用于解析普通查询语句的 ExtractTables 用途不同。
var createTableRe = regexp.MustCompile(`(?i)\bCREATE\s+(?:GLOBAL\s+TEMPORARY\s+|LOCAL\s+TEMPORARY\s+|TEMPORARY\s+|TEMP\s+|UNLOGGED\s+)?TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`)

// insertColsRe 匹配 `INSERT INTO 表名(字段1, 字段2, …)` 语句，支持带模式前缀的表名。
var insertColsRe = regexp.MustCompile(`(?is)\bINSERT\s+INTO\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)\s*\(([^)]*)\)`)

// updateSetRe 匹配 `UPDATE 表名 SET 字段 = …, 字段2 = …` 语句，
// 捕获表名与 SET 子句内容，匹配范围直至 WHERE、RETURNING、分号或语句末尾。
var updateSetRe = regexp.MustCompile(`(?is)\bUPDATE\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)\s+SET\s+(.+?)(?:\bWHERE\b|\bRETURNING\b|;|$)`)

// selectFromRe 匹配单表查询语句 `SELECT 字段 FROM 表名`（不含联表 JOIN）。
// v1 版本无法区分多表查询中字段的所属表，因此联表查询不会生成字段关联关系。
var selectFromRe = regexp.MustCompile(`(?is)\bSELECT\s+(.+?)\s+FROM\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)\b`)

// joinDetectRe 用于检测语句中是否存在 JOIN，一旦命中则不再解析 SELECT 中的字段。
// v1 版本优先保证解析结果准确，而非覆盖全部场景。
var joinDetectRe = regexp.MustCompile(`(?i)\bJOIN\b`)

// selectNoFromRe 匹配不含 FROM 子句的 SELECT 语句（例如 SELECT 1 AS id）。
// 该正则仅作兜底使用，当语句完全没有 FROM 时才生效，selectFromRe 拥有更高优先级。
var selectNoFromRe = regexp.MustCompile(`(?is)\bSELECT\s+(.+?)\s*(?:;|$)`)

// tableConstraintHeads 存储建表语句中表级约束的起始关键字；
// 以这些关键字开头的内容，不会被识别为普通字段。
var tableConstraintHeads = map[string]bool{
	"PRIMARY": true, "FOREIGN": true, "CONSTRAINT": true, "UNIQUE": true,
	"CHECK": true, "EXCLUDE": true, "LIKE": true, "PARTITION": true,
	"INDEX": true, "KEY": true,
}

// tableRefPatterns 枚举所有会引用数据表的SQL子句。
// 每个正则表达式仅单独捕获表标识符，匹配不区分大小写；
// SQL 关键字通常会写成大写，本规则兼容大小写混用的写法。
var tableRefPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bFROM\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bJOIN\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bINSERT\s+INTO\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bUPDATE\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bDELETE\s+FROM\s+([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
	regexp.MustCompile(`(?i)\bTRUNCATE\s+(?:TABLE\s+)?([a-zA-Z_"\x60\[][a-zA-Z0-9_."\x60\]]*)`),
}
