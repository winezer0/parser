package basetypes

type EdgeKind string

const (
	// EdgeImports marks a normal import dependency edge corresponding to an import statement in code.
	// It covers direct module import forms such as default imports, named imports, and namespace imports:
	// import x from "mod" / import { x } from "mod" / import * as ns from "mod"
	// Dependency direction: file -> unresolved_import::<module path>[::<original import name>]
	// It is distinct from EdgeReExports:
	// this edge means the current file actually references and consumes content from the target module,
	// rather than only forwarding an export.
	// The alias used during import is stored in the Edge.Alias field.
	EdgeImports EdgeKind = "imports"

	// EdgeReExports marks that the current file forwards exported variables or types from another module.
	// It matches common frontend barrel-file patterns such as:
	// `export { x } from "module path"`,
	// `export * from "module path"`, and `export * as namespace from "module path"`.
	// Dependency edge direction:
	// current file -> unresolved_import::<module path>[::<original export name>]
	// This differs from EdgeImports so dependency traversal can distinguish:
	// 1) the current file only re-exposes the target module export surface as a forwarding node;
	// 2) the current file truly consumes and uses content from the target module.
	// The renamed export is stored in the Edge.Alias field.
	EdgeReExports EdgeKind = "re_exports"

	// EdgeContains associates a file node with non-code child nodes contained beneath it.
	// It is currently used mainly for import nodes, and may later carry comments, test data, and similar file-owned objects.
	// These objects are not **defined** by the file; they are only contained by it, so EdgeDefines is not used.
	// After separating these two edge kinds, queries for pure code definitions can use EdgeDefines,
	// while queries for all file-associated objects can merge both edge sets.
	// Disk file subgraph queries rely on this merged view to retrieve all associated file nodes at once.
	EdgeContains EdgeKind = "contains"

	// EdgeDefines is the symbol definition relation: carrier node defines code symbol.
	// Direction: defining carrier -> defined symbol
	// Example: file, struct, or class defines functions, variables, constants, interfaces, or enums.
	EdgeDefines EdgeKind = "defines"

	// EdgeCalls is the function call relation: caller calls target function or method.
	// Direction: caller -> callee
	// Used to build call chains, call trees, and code dependency paths.
	EdgeCalls EdgeKind = "calls"

	// EdgeInstantiates is the type instantiation relation: code location instantiates a class or struct.
	// Direction: instantiating code -> target type
	// Example: object creation with new, struct initialization, or entity instantiation.
	EdgeInstantiates EdgeKind = "instantiates"

	// EdgeImplements is the interface implementation relation: implementation type implements interface or abstract type.
	// Direction: implementer -> interface or abstract type
	// It captures object-oriented mappings between interfaces and concrete implementations.
	EdgeImplements EdgeKind = "implements"

	// EdgeExtends is the type inheritance or extension relation: subclass extends parent or base class.
	// Direction: subclass or derived type -> parent or base class
	// Used to analyze inheritance trees and type extension relationships.
	EdgeExtends EdgeKind = "extends"

	// EdgeReferences is the generic symbol reference relation: code location references identifier, variable, or type.
	// Direction: referencing node -> referenced symbol
	// It covers broad code references such as variables, constants, and custom types.
	EdgeReferences EdgeKind = "references"

	// EdgeMemberOf is the membership relation: member belongs to host node.
	// Direction: member node -> owning host
	// Example: a method, property, or field belongs to a class, struct, or interface.
	EdgeMemberOf EdgeKind = "member_of"

	// EdgeProvides is the resource or service provider relation: provider exposes a service, config, route, or capability.
	// Direction: provider -> resource or service node
	// It is a generic supply semantic for routes, config, services, and exposed data capabilities.
	EdgeProvides EdgeKind = "provides"

	// EdgeConsumes is the resource or service consumer relation: consumer uses or subscribes to an external resource or service.
	// Direction: consumer -> resource or service node
	// It is a generic consumption semantic for subscribing to messages, reading config, calling external services, or using routes.
	EdgeConsumes EdgeKind = "consumes"

	// EdgeMatches links a consumer contract node with a matched provider contract node.
	// It supports cross-repository matching, for example when both sides use the same `http:GET:/v1/tucks` endpoint.
	// Cross-service path traversal:
	// consumer <- (EdgeConsumesTopic) <- consumer contract -> (EdgeMatches) -> provider contract -> (EdgeProducesTopic) -> service handler.
	EdgeMatches EdgeKind = "matches"

	// EdgeBridges links a contract bridge node (KindContractBridge) to each contract node (KindContract) in its group.
	// Direction: contract bridge node -> contract node.
	// Metadata side can be provider, consumer, or both.
	// When the same ID maps to both provider and consumer and is merged into a single contract node, the value is both.
	// This edge is created together with EdgeMatches during contract bridge generation.
	// Each contract sync clears old bridge data before regenerating it so relations stay consistent with contract data.
	EdgeBridges EdgeKind = "bridges"

	// EdgeAnnotated links a code symbol to an annotation or decorator node.
	// It applies to language annotations, tags, and decorators such as @Component, @Test, and #[derive(Debug)].
	// Annotation node IDs use the format: annotation::<language>::<annotation name>.
	// If an annotation carries parameters, the edge metadata stores the truncated raw parameter string.
	// Framework routes and middleware-style behavior remain handled by EdgeProvides and EdgeConsumes.
	// EdgeAnnotated is an independent query dimension for retrieving code annotations without re-parsing contract logic.
	EdgeAnnotated EdgeKind = "annotated"

	// EdgeTests links a test function to the code symbol under test.
	// It is generated in a post-index phase.
	// When the caller is a test function and the target is normal business code, this edge is added on top of EdgeCalls.
	// It supports quick queries such as "which test cases cover this code" and filtering public symbols without any test coverage.
	// Test detection uses file naming rules and function naming rules.
	// Special projects can customize rules through `test_patterns` in `.gortex.yaml`.
	// This is heuristic recognition, so small false positives are accepted in exchange for lightweight parsing without external components.
	EdgeTests EdgeKind = "tests"

	// EdgeFrameworkEntry marks code entry points triggered by framework runtime behavior.
	// Direction: synthetic runtime node -> file, function, method, or type node invoked by the framework.
	// It is used for code audit and reachability analysis so framework-driven entry points are not mistaken for dead code.
	EdgeFrameworkEntry EdgeKind = "framework_entry"

	// EdgeReads and EdgeWrites split variable and field access into read and write reference relations.
	// Left-hand-side operations such as assignment, increment, and compound assignment generate EdgeWrites.
	// Other identifier reads generate EdgeReads.
	// EdgeReferences is reserved for **type references** only.
	// These two edge families support precise queries such as "which functions modified this field".
	// Go, TypeScript, and Python are currently supported, with Rust and Java planned next.
	EdgeReads  EdgeKind = "reads"
	EdgeWrites EdgeKind = "writes"

	// EdgeThrows links a function or method to the errors or exception types it may throw.
	// Language-specific parsing rules:
	// Go: function returns an error type;
	// Python: parse raise statements;
	// Java: parse method throws declarations;
	// Swift: parse throws and rethrows keywords;
	// Rust: parse the error generic parameter inside Result return types.
	// It supports querying all exception types a code path may raise and summarizing exception contracts for public functions.
	EdgeThrows EdgeKind = "throws"
	// Coverage-related edges are generated only when `index.coverage.[category].enabled` is enabled.
	// Unknown categories are downgraded through confidence handling.

	// EdgeParamOf links a generic parameter node to its owning function or type.
	// It is distinct from EdgeMemberOf, which is used for enum members and ordinary fields.
	// This edge is generated from AST parsing.
	EdgeParamOf EdgeKind = "param_of"

	// EdgeReturns links a function or method to its return value type.
	// Go functions with multiple returns generate multiple edges.
	// If the type is explicitly declared in source, it is classified as ast_inferred.
	// After deeper semantic resolution, the confidence can be upgraded to ast_resolved or lsp_resolved.
	EdgeReturns EdgeKind = "returns"

	// EdgeTypedAs links a variable, parameter, struct field, or constant to its declared type.
	// It is used for queries such as "all objects using this type", with a narrower semantic scope than EdgeReferences.
	EdgeTypedAs EdgeKind = "typed_as"
)
