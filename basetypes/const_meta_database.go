package basetypes

// ORM and database metadata keys.
const (
	MetaDerivation  = "derivation"   // ORM derivation mode such as convention or annotation.
	MetaDialect     = "dialect"      // SQL dialect.
	MetaORM         = "orm"          // ORM framework name such as gorm or entity_framework.
	MetaSchema      = "schema"       // Database schema name.
	MetaTable       = "table"        // Database table name.
	MetaColumn      = "column"       // Database column name.
	MetaSQLFunction = "sql_function" // SQL function name.
	MetaDbContext   = "dbcontext"    // Database context type name.

	// MyBatis specific metadata.
	MetaMybatisNamespace     = "mybatis_namespace"      // MyBatis namespace.
	MetaMybatisSQLKind       = "mybatis_sql_kind"       // MyBatis SQL statement kind.
	MetaMybatisParameterType = "mybatis_parameter_type" // MyBatis parameter type.
	MetaMybatisResultMap     = "mybatis_result_map"     // MyBatis resultMap.
	MetaMybatisResultType    = "mybatis_result_type"    // MyBatis resultType.
	MetaMybatisStatement     = "mybatis_statement"      // MyBatis statement marker.
	MetaMybatisFragment      = "mybatis_fragment"       // MyBatis SQL fragment marker.
	MetaMybatisSQL           = "mybatis_sql"            // MyBatis SQL text.
	MetaMybatisRefID         = "refid"                  // MyBatis include refid.
)
