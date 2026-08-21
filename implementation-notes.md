## 2026-08-21 standard-library symbol metadata

- Standard-library package classification remains in `langmeta/stdlib.IsStdLib`.
- Exact standard-library functions, factory return types, and receiver methods are queried through `langmeta/stdlib.LookupFunction`, `LookupFactoryReturn`, and `LookupReceiverMethod`.

PHP typed receiver calls now also use class types declared on function
parameters. Their `EdgeTypedAs` targets use `KindType`, and the resulting call
edges remain unresolved until codeindex confirms the cross-file class method.
- Generic SQL-driver method names remain parser semantic rules and are not treated as standard-library API identity.
- Go selector call edges now preserve a simple local receiver name in `MetaReceiver`; imported package qualifiers continue to use import metadata only. This lets resolver factory binding distinguish `db.QueryContext` from another return value on the same line.
- Go import aliases are pre-collected before query-match emission, so package-qualified calls do not depend on traversal order and cannot intermittently degrade into method targets.
