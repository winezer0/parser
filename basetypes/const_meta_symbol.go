package basetypes

// Symbol and node property metadata keys.
// These describe what a code symbol IS: its visibility, type, structure, modifiers, and classification.
const (
	MetaNamespace           = "namespace"             // Canonical language namespace at a declaration or call site.
	MetaLookupQualifiedName = "lookup_qualified_name" // Explicit lookup path retained independently from a resolved target's qualified name.
	// Allowed constants for MetaVisibility are defined in basetypes/const_visibility.go.
	MetaVisibility   = "visibility"    // Symbol visibility marker; values: public/private/protected.
	MetaFriendOwners = "friend_owners" // Type identities granted member access by the declaration owner.
	MetaDoc          = "doc"           // Temporarily stores a documentation comment string.
	MetaDocstring    = "docstring"     // Docstring.
	MetaSectionText  = "section_text"  // Descriptive text for a code section, used for grouped display.

	// Type and structure.
	MetaFieldType             = "field_type"              // Raw declared field type string; example: []int or *User.
	MetaDeclaredType          = "declared_type"           // Raw declared type string; example: *http.Request.
	MetaTypeShape             = "type_shape"              // Canonical declared type shape.
	MetaTypeModifier          = "type_modifier"           // Lightweight type modifier such as pointer.
	MetaPointerDepth          = "pointer_depth"           // Number of pointer indirections in a declared type.
	MetaTypeAnnotationState   = "type_annotation_state"   // Presence and parse state of a declared type annotation.
	MetaTypeEvidence          = "type_evidence"           // Canonical evidence level for a declared type.
	MetaTypeEvidenceSource    = "type_evidence_source"    // Concrete evidence producer, such as ast_annotation or dataflow.
	MetaTypeDecisionReason    = "type_decision_reason"    // Reason a declared type remains unresolved or emits no edge.
	MetaTypeCandidateRole     = "type_candidate_role"     // Candidate slot role: value, return, receiver, or parameter.
	MetaTypeSlots             = "type_slots"              // Target-free declared type slots preserved as []TypeSlotFact.
	MetaTypeCandidateCapacity = "type_candidate_capacity" // Provider-local type candidate admission summaries.
	MetaReturnType            = "return_type"             // Return type string declared by a method or function.
	MetaParams                = "params"                  // List of method or function parameter names.
	MetaParamTypes            = "param_types"             // Best-effort declaration parameter type hints.
	MetaSignature             = "signature"               // Function or method signature description.
	MetaKind                  = "kind"                    // Node subtype such as struct, enum, class, trait, or object.
	MetaTypeAlias             = "type_alias"              // Whether a type declaration is an alias.
	MetaScopeParent           = "scope_parent"            // Direct parent type ID of the symbol, used to trace struct or class ownership.
	MetaScopePkg              = "scope_pkg"               // Package name of the scope.
	MetaReceiver              = "receiver"                // Receiver type name for a method, field, or property; in Go this is the class-like type name.
	MetaRecvName              = "recv_name"               // Method receiver variable name rather than type; example: s.
	MetaRecvIsPtr             = "recv_is_ptr"             // Whether a Go receiver is a pointer.
	MetaImplTrait             = "impl_trait"              // Rust trait path in `impl Trait for Type`.
	MetaImplFQCN              = "impl_fqcn"               // Fully qualified name of the implementation class.
	MetaInterfaceFQCN         = "interface_fqcn"          // Fully qualified name of the interface.
	MetaTableName             = "table_name"              // ORM table name.
	MetaMemberCount           = "member_count"            // Member count.
	MetaCanonicalCallableID   = "canonical_callable_id"   // Canonical owner when a callable also has a closure node.

	// Boolean classification markers.
	MetaIsStatic           = "is_static"            // Whether the node is a static member.
	MetaIsExported         = "is_exported"          // Whether the declaration is explicitly exported by its source language.
	MetaIsClosure          = "is_closure"           // Marks a closure or anonymous function node.
	MetaIsConstructor      = "is_constructor"       // Marks a constructor.
	MetaIsReexport         = "is_reexport"          // Marks a re-export such as a barrel-file export.
	MetaIsEvent            = "is_event"             // Marks an event such as a C# event or delegate.
	MetaIsIndexer          = "is_indexer"           // Marks an indexer such as a C# indexer.
	MetaIsOperator         = "is_operator"          // Marks operator overloading such as C++ operator methods.
	MetaIsInterface        = "is_interface"         // Marks an interface member property.
	MetaIsIndexSig         = "is_index_sig"         // Marks a TypeScript index signature such as [key: string]: any.
	MetaIsConstructorParam = "is_constructor_param" // Marks a TypeScript constructor parameter property.
	MetaAnonymous          = "anonymous"            // Marks an anonymous type or function.
	MetaThrowsError        = "throws_error"         // Marks that a function may return or throw an error.
	MetaEventKind          = "event_kind"           // Event kind, for example C# event.

	// Parser-owned file facts. These are syntax facts, not entrypoint conclusions.
	MetaScriptEntrypoint   = "script_entrypoint"    // File contains an explicit script launcher guard.
	MetaTopLevelStatements = "top_level_statements" // File contains executable top-level statements.

	// Framework-specific node properties.
	MetaFabricProps  = "fabric_props"  // Fabric property mapping.
	MetaFabricEvents = "fabric_events" // Fabric event list.
)

// C# declaration facts used by cross-file callable matching.
const (
	MetaCSharpExtensionReceiver = "csharp_extension_receiver" // Declared this-parameter type of a static extension method.
	MetaCSharpPartialType       = "csharp_partial_type"       // Nongeneric top-level partial declaration marker.
)
