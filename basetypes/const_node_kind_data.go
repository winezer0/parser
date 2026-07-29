package basetypes

// Data and storage domain node kinds.
const (
	// KindTable represents a database table.
	// The node ID uses the unified ToNode format, with PkgName storing the SQL dialect
	// and QualName storing `schema.table`.
	// Data sources are prioritized as migration scripts, ORM models, then SQL strings.
	KindTable NodeKind = "table"

	// KindColumn represents a database table column.
	// The node ID uses the unified ToNode format, with PkgName storing the SQL dialect,
	// TypeName storing the owning table, and QualName storing `schema.table.column`.
	// EdgeMemberOf points to the table that owns the column.
	KindColumn NodeKind = "column"

	// KindMigration represents a database migration unit.
	// Node ID convention: `migration::<dialect>::<version>`.
	// The node records the tables and columns it creates and also references related database objects.
	KindMigration NodeKind = "migration"

	// KindConfigKey represents a configuration key name, including environment variables,
	// Viper configuration paths, CLI arguments, struct-tag-mapped fields,
	// and K8s configuration entries.
	// Node ID convention: `cfg::<source>::<hierarchical-path>`.
	// Supported source values are env, viper, flags, k8s_cm, k8s_secret, and struct_tag.
	KindConfigKey NodeKind = "config_key"

	// KindFlag represents a feature flag or rollout/experiment identifier.
	// Node ID convention: `flag::<provider>::<name>`.
	// Supported providers include growthbook, launchdarkly, unleash, internal, and env.
	KindFlag NodeKind = "flag"
)
