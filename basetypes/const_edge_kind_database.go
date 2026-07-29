package basetypes

// Database edge kinds.
const (
	// EdgeQueries links code to the database table it queries.
	// Parsing priority: string SQL literals using basic text matching, then ORM models using structured parsing.
	EdgeQueries EdgeKind = "queries"

	// EdgeReadsCol and EdgeWritesCol capture reads and writes at the database column level.
	// If a concrete column cannot be parsed, the relation falls back to the table-level EdgeQueries edge.
	EdgeReadsCol  EdgeKind = "reads_col"
	EdgeWritesCol EdgeKind = "writes_col"

	// EdgeModelsTable links an ORM model type or class to the persistent table node (KindTable) it maps to.
	// Language-specific recognition rules:
	// Go: structs with gorm tags or a TableName() method
	// Python: SQLAlchemy or Django models with __tablename__ or class Meta: db_table
	// Ruby: classes extending ApplicationRecord or ActiveRecord::Base, including custom table names
	// Java: entity classes annotated with @Entity, including @Table table names
	// TypeScript: TypeORM entity classes using @Entity with an explicit table name
	//
	// This edge enables direct graph queries between models and their tables
	// without indirect inference through migrations or raw SQL.
	EdgeModelsTable EdgeKind = "models_table"
)
