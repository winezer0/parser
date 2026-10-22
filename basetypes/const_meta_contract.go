package basetypes

// ContractBindingStatus describes binding a contract to a source declaration.
type ContractBindingStatus string

// Contract binding states are shared by synthesis, resolution and persistence.
const (
	ContractBindingResolved  ContractBindingStatus = "resolved"
	ContractBindingAmbiguous ContractBindingStatus = "ambiguous"
	ContractBindingNotFound  ContractBindingStatus = "not_found"
	ContractBindingInvalid   ContractBindingStatus = "invalid"
)

// Contract and route specification metadata keys.
const (
	MetaContractID       = "contract_id"       // Canonical contract identifier such as http::GET::/api/users/{p1}.
	MetaHTTPHost         = "http_host"         // Host extracted from an absolute HTTP URL.
	MetaPathParams       = "path_params"       // List of path parameter names.
	MetaPathParamNames   = "path_param_names"  // Canonicalized list of path parameter names.
	MetaResponseEnvelope = "response_envelope" // Response envelope structure.
	MetaQueryParams      = "query_params"      // List of query parameter names.
	MetaStatusCodes      = "status_codes"      // List of HTTP status codes.
	MetaJSONTag          = "json_tag"          // JSON serialization tag.
	MetaWireName         = "wire_name"         // Serialized field name.
	MetaIsRequired       = "is_required"       // Whether a field is required.
	MetaIsRepeated       = "is_repeated"       // Whether a field is an array or slice.
	MetaFieldComment     = "field_comment"     // Field-level comment.

	// Semantic classification for business meaning on data-flow edges.
	MetaSemanticCategory          = "semantic_category"           // Semantic category key.
	MetaQueryKey                  = "query_key"                   // Query parameter key name.
	MetaBindingVar                = "binding_var"                 // Request-binding target variable name.
	MetaHelper                    = "helper"                      // Helper function or method name.
	MetaContractBindingStatus     = "contract_binding_status"     // Source-symbol binding status.
	MetaContractBindingCandidates = "contract_binding_candidates" // Candidate source node IDs.
	MetaContractBindingReason     = "contract_binding_reason"     // Why source binding was not authoritative.
)
