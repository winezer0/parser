package basetypes

// Import binding constants are shared by parsers, semantic enrichers, and graph stores.
const (
	ImportBindingKindGoDefault  = "go_default"
	ImportBindingKindParser     = "parser"
	ImportBindingKindSideEffect = "side_effect"
	ImportBindingKindDynamic    = "dynamic"
	ImportBindingKindWildcard   = "wildcard"
	ImportBindingKindReExport   = "re_export"

	ImportBindingSourceUserConfig      = "user_config"
	ImportBindingSourceParserHeuristic = "parser_heuristic"
	ImportBindingSourceGoPackages      = "go_packages"

	ImportBindingConfidenceExact     = "exact"
	ImportBindingConfidenceHeuristic = "heuristic"
)
