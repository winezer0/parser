package sql

import "strings"

// MigrationNodeID 生成迁移文件节点的标准唯一标识 ID。
// 路径部分可直接定位到源文件；前缀与数据库表、模块依赖所使用的标识规则保持统一。
func MigrationNodeID(path string) string {
	return "migration::" + path
}

// IsMigrationPath 判断文件路径是否为 SQL 迁移文件。
// 识别规则：只要后缀为 .sql，且所在目录名包含 migrate 或 migration（不区分大小写）。
// 可适配 Rails、golang-migrate、Alembic 及多数 ORM 工具生成的迁移文件。
func IsMigrationPath(filePath string) bool {
	if !strings.HasSuffix(strings.ToLower(filePath), ".sql") {
		return false
	}
	lower := strings.ToLower(filePath)
	for _, segment := range []string{"/migrate/", "/migrations/", "/migrate.", "/migrations."} {
		if strings.Contains(lower, segment) {
			return true
		}
	}
	return strings.HasPrefix(lower, "migrate/") ||
		strings.HasPrefix(lower, "migrations/") ||
		strings.HasPrefix(lower, "db/migrate/") ||
		strings.HasPrefix(lower, "db/migrations/")
}
