package basetypes

// Generic short identifier keys reused across many different contexts.
// These are single-word keys whose meaning is determined by the surrounding metadata domain.
const (
	MetaName       = "name"        // Generic name of a symbol, variable, or capture.
	MetaMethod     = "method"      // Method or operation name, for example a framework route or call.
	MetaSource     = "source"      // Data source marker such as config, env, or inline.
	MetaType       = "type"        // Type identifier such as a generic binding or type parameter.
	MetaTarget     = "target"      // Target identifier such as a dispatch or property target.
	MetaValue      = "value"       // Value marker, typically in string contexts.
	MetaKey        = "key"         // Config key marker.
	MetaField      = "field"       // Field name identifier.
	MetaEvent      = "event"       // Event name identifier.
	MetaModule     = "module"      // Module name identifier.
	MetaVersion    = "version"     // Version identifier.
	MetaToken      = "token"       // Token identifier.
	MetaTemplate   = "template"    // Template marker.
	MetaRole       = "role"        // Role marker such as pubsub or symfony.
	MetaOp         = "op"          // Operation kind such as config or flags read/write/register.
	MetaPosition   = "position"    // Positional index such as a function parameter position.
	MetaLevel      = "level"       // Log level.
	MetaDefault    = "default"     // Default value marker.
	MetaTag        = "tag"         // Tag name.
	MetaTags       = "tags"        // Tag list.
	MetaSourceAttr = "source_attr" // Source attribute.
)
