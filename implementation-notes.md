## 2027-01-01 Carry native endpoint facts through parser finalization

The emitter retains a compact virtual endpoint's prepared facts within its extraction result and attaches the source facts to dataflow edges that refer to it. The cache is file-local and absent from the parser transport. The edge carries its own structured source across serialization, and a detached dataflow fact retains it until a resolver supplies a materialized source. A collision between a virtual endpoint and a declaration fails extraction in either arrival order.

Final node canonicalization recomputes a prepared native ID in the same encoding and rewrites binding references. Exact native endpoints can be bound using node and edge facts. Coincident declarations without enough identity remain virtual. Capture, local binding and callable normalization, value reference binding and await/occurrence matching use these endpoint facts and discard stale placeholder facts when binding succeeds. The default Parser constructors still select the legacy encoding for a new node without a prepared identity.

Parser tests cover a native call-result binding round trip, identity recomputation, ambiguous declarations and capture/value/local paths. Scoped vet passed. Basetypes, emitter, Pipeline and endpoints passed with 82.1%, 85.3%, 83.3% and 86.9% coverage. Go, JavaScript, TypeScript and Python passed at 90.0%–90.3%. The references package measured 43.6% directly and 90.6% when instrumented across its six targeted suites.

## 2027-01-01 Structured endpoints in shared value-flow emission

Location values, conservative fallback edges and returned callable slots reuse the prepared node or the original edge target facts. Locally emitted native IDs remain intact, and opaque-call content propagation excludes callable inputs by their actual node kind. A missing opaque target records an explicit value-flow gap instead of emitting an anonymous endpoint.

The loop-budget regression previously supplied a synthetic read name without a node. It now creates the real read node before exhausting the same budget and keeps the original single-truncation assertion. The native regression checks the exact target and the separate missing-evidence diagnostic. The emitter and Pipeline passed with 85.2% and 83.2% coverage. Go, JavaScript, TypeScript and Python passed at 90.0%–90.3%.

## 2027-01-01 Native identity in local endpoint resolution

Local symbol, call and field resolvers inspect declared node and edge facts. A successful binding installs the exact node ID and clears the old target facts. Unknown dynamic field keys and incompatible packages or arities remain unresolved. The node index rejects a conflicting compact ID before another callable consumes that entry, while retaining matching non-local declarations for existing enrichment.

The shared endpoints, basetypes, pipeline and emitter passed with 86.0%, 82.5%, 83.2% and 85.3% coverage. JavaScript, TypeScript, Go, Python, Kotlin, Java and PHP passed at 90.0%–91.8%. Scoped vet passed. Production ID generation and remaining consumers that decode legacy source placeholders still require migration.

## 2027-01-01 Structured lookup for call occurrences and parameter ownership

Call occurrence selection and receiver refinement use the emitted node or the edge's unresolved facts to interpret a compact endpoint. JavaScript and TypeScript carry the selected target facts into later call materialization. Named literal parameter edges preserve the emitted owner ID and clear facts from the previous virtual endpoint when rebound. A missing opaque endpoint supplies no callable name and cannot match by name.

The regression cases cover resolved and unresolved native endpoints sharing a source position, ambiguous matching, a missing native endpoint, and native parameter ownership. Parser production still generates the legacy format. Scoped package tests and vet pass. Coverage is 82.5% for basetypes, 85.3% for tsemitter, 85.4% for endpoints, 90.1% for JavaScript and 90.0% for TypeScript.

## 2027-01-01 Recognizing an existing native node identity

The scope and publication boundaries can verify an incoming native node ID against its structured fields before stamping a new scope. The node codec still generates the legacy ID on the default Parser entry point.

## 2027-01-01 Materialized endpoint projection in extractors

Selected Go, TypeScript, JavaScript, Python, PHP, C#, Java and Kotlin relations project a materialized node directly into their target facts. This covers call and value-flow targets, captures, declarations and event boundaries. The emitter retains a verified native resolved ID when the target already has one.

Local endpoint rebinding clears the previous virtual target facts when selecting a concrete node. Parser production still emits the legacy ID format until the remaining identity consumers are migrated.

## 2027-01-01 Structured unresolved edge targets

Emitters retain the structured virtual target alongside the edge endpoint. Legacy canonical producers can still supply the facts through their existing IDs. Copy and normalization preserve the presence of explicit facts. Retargeting to a materialized node discards the virtual target facts. Scope changes rebuild the endpoint from the facts and preserve its encoding. Pending dataflow and detached edge copies keep their own target facts and arity bounds.

The differential normalization test retains the previous edge and provenance expectations. Native endpoint tests cover scope changes, retargeting, dataflow and mismatched facts.

## 2026-12-28 Java String access and slicing declarations

- Continued the Commons CLI inventory with exact java.lang.String.length(): int, charAt(int): char and substring(int[, int]): String declarations in the existing embedded catalog. The catalog's existing inclusive arity range represents both substring overloads without duplicate method identities. Catalog version 22 invalidates prior indexes. No content-flow model or SDK lookup was added.
- The new catalog test first failed for all three missing declarations. After adding them, standard-library package tests pass with 83.5% statement coverage. Tests assert return types, accepted and rejected arities, and package/receiver identity. CodeIndex integration separately checks actual external targets, substring-result chaining and conservative boundaries.
- Fresh native SQLite indexing of all 26 Commons CLI Java source files resolves 35 substring, 22 length and 7 charAt calls. Total unresolved calls decrease from 574 to 510. An additional fresh run with PATH limited to Windows System32 and JAVA_HOME/GOROOT pointing at missing directories reproduces those exact counts; SQLite quick_check passes. Public find_callees returns String.substring at Util.java:78/:81. Remaining calls of these names require lambda, chained-return or other receiver evidence and are not blindly promoted.

## 2026-12-28 Java String receiver preservation

- Follow-up acceptance added end-to-end receiver boundaries for a local String declaration, an imported vendor String, an unknown annotation and a parameter shadowing a field. The local homonym exposed a separate CodeIndex catalog precedence defect, fixed in that module. No SDK package, compiler dependency or new runtime catalog service was introduced.
- Resource comparison used parser HEAD d82428ee versus the current parser, with identical current CodeIndex code and stripped native probe build flags. Three alternating fresh indexes of all 26 Commons CLI Java source files produced identical executable sizes of 54,904,832 bytes. Median process-tree peak working sets were 137,986,048 and 138,416,128 bytes; median elapsed indexing times were 3.285 and 3.443 seconds. Sampling every 20 ms includes the index worker. This small sample measures the parser change only, not the independent resolver change or a stable performance regression. Temporary probes and indexes are outside the repository.

- `NormalizeTypeName` discarded `String` together with Java primitives. This erased the explicitly declared parameter receiver type and allowed `str.isEmpty()` to enter the callable-parameter path. Preserve `String` through the existing normalizer and add its zero-argument `isEmpty` method to the existing standard-library catalog. Catalog version 21 invalidates previous indexed results.
- Rebuilt an untouched copy of Apache Commons CLI's Java sources outside the repository. Querying the canonical overload ID for `Util.isEmpty(String)` now returns `java.lang.String.isEmpty` as an external standard-library declaration. The earlier catalog-only trial was insufficient because it left the type filtering unchanged.
- Added an indexer regression with a final String parameter and null check, semantic providers and generic standard-library callable fallback disabled. Java syntax, Java extraction, standard-library and call resolver package tests pass with 93.2%, 91.7%, 83.5% and 81.7% coverage. Public-query and language-alias regressions pass.

## 2026-12-28 Standard-library receiver declarations

- Real Java follow-up indexed Apache Commons CLI's `src/main/java` and queried the canonical overload ID for `Util.isEmpty(String)` at line 46. Its line-47 `str.isEmpty()` call remains unresolved. Temporarily adding `java.lang.String.isEmpty(): boolean` did not resolve it, so that catalog addition was withdrawn. The call has `callable_parameter_candidate` and `fn_value_name=str` without receiver type/import evidence. This exposes a receiver-binding issue requiring a separate full-chain resolver investigation. Do not repeat catalog-only additions for this failure.
- Follow-up native SQLite acceptance rebuilt the original multi-file Go status sample with Go analysis disabled. The public `find_callees` query returned `context.Context.Err` together with the existing local calls. A separate Java fixture returned `java.util.List.size` through the same project-index and read-only query entry points. Java acceptance used a focused fixture, as the checked existing Java examples did not provide the requested call. This is deterministic graph acceptance, without paid model requests.
- The Go and Java catalogs already identified `context.Context` and `java.util.List`. The `Err()` and `size()` method declarations were missing. Both calls produced unresolved boundaries in the baseline CodeIndex query with generic callable fallback disabled.
- Added the two zero-argument declarations and their return types to the existing embedded catalogs. Catalog version 20 updates the CodeIndex analysis identity and invalidates stale indexes. CodeIndex reuses its existing lookup and stores each matched target as a source-less external declaration.
- Catalog, analysis contract and call resolver package tests passed with 83.5%, 92.0% and 81.7% statement coverage. Targeted indexer tests and vet passed. The compiled indexer regression tests also passed with language executables absent from `PATH` and `GOROOT` and `JAVA_HOME` pointing to missing SDK directories. Calls missing a catalog declaration still retain their query boundary.

## 2026-12-23 Cross-language callable extent repairs

- PHP methods omitted EndCol. Python's shared closure walker and callable-body projection omitted EndCol for lambdas, generators and nested function representations. Copy the actual Tree-sitter exclusive end column in one-based UTF-8 byte units; retain existing canonical identities.
- C# skipped AST callables without a method owner, while Minimal API framework extraction invented a second, line-only closure. That could collapse same-line registrations and detach nested handler aliases from their actual bodies. Materialize real file-owned callables through the existing declaration pass, then make Minimal API registrations reuse their exact indexed AST owners. Remove the framework's synthetic closure emitter. Nested callable ownership and body-local calls remain intact.
- End columns do not participate in function-flow identity keys, but CodeIndex's exact owner containment requires them. The earlier assumption that missing ends do not affect reconciliation was incomplete: data-node and external-callsite ownership can fail before projection. Do not replace unknown coordinates with invented values or weaken containment.
- Regression tests pin exact spans and canonical IDs, including UTF-8 text, same-line sibling closures/methods, multi-line handlers, async lambdas, anonymous methods, generators and nested functions. Route tests check exact closure aliases and call ownership. On the separate, unmerged chain-dedup branch, CodeIndex also exercises real parser facts through owner lookup and function-flow projection and checks that zeroing EndCol invalidates containment. Those integration tests are not part of the callable-position merge.
- Targeted packages and vet pass. Python coverage is 90.2%, PHP 90.5%, and C# plus its framework package 90.1% (instrumented together through the C# package suite). Pipeline snapshot regressions also pass. No full workspace or race suite was run.

## 2026-12-23 Go callable source positions

Function and method emission previously replaced captured definition columns with zero. Emit actual one-based UTF-8 byte columns in node spans and canonical IDs; closures retain their existing coordinates and external declarations remain unknown. Added exact span/identity tests for same-line functions, methods, closures and Unicode. Migrated Go extraction snapshot digests for the intentional coordinate/identity change. Go extractor tests pass with 90.4% coverage.

## 2026-11-16 Base Go receiver identities

- Normal Go indexing now uses the existing nested-call result node and endpoint receiver refinement to retain actual receiver object identities. Named variables and chained calls stay separate across source columns and occurrences; return binding metadata also retains those identities.
- This does not enable full mutable-content extraction in base mode or claim that command arguments determine process output. Existing full-flow models and ValueProof remain authoritative. Go extractor revision 96 requires rebuilding earlier graphs.
- Go parser and shared endpoint package tests pass, including four distinct Cmd objects in base and full modes; vet passes. The real CodeIndex SQLite/HTTP regression verifies both DigHost Output receivers survive resolution.

## 2026-11-16 Exact call-result binding origins

- Go and Java reuse basetypes.ReturnBindingOrigin to grade fully located, owned return-slot assignments as ast_resolved. Unresolved endpoints, absent slots/ownership/location, conflicting targets, candidate proof and opaque assumptions retain their original inferred origin. This grades assignment evidence only; ValueProof remains responsible for propagation validity.
- No new production package or file is introduced. CodeIndex reuses the same classifier after resolving a return source. Go/Java extractor revisions and the resolver revision invalidate old indexed origins; rebuild affected indexes before comparing displayed weights.

## 2026-11-12 Unified catalog return signatures

- All languages in stdlib and externalapi now declare direct returns only through return_types. The scalar return_type field was removed from strict YAML specs and runtime catalog DTOs; existing unknown-return entries remain unknown. Entries with existing positional signatures retain those signatures, including generic type parameters. Converted Go factories retain qualified pointer identities and known error slots.
- The existing langmeta domain now owns shared return-slot lookup, receiver identity and evidenced result projection in returns.go. This adds one production file at the domain root, without a new dependency or a catalog import cycle. Parser and CodeIndex consume this domain API; YAML loading remains internal to langmeta.
- awaited_return_type remains an explicit, semantically distinct awaited-result contract. It requires exactly one nonempty direct return type. return_package describes the primary projected result and is not applied to other slots or to an unawaited carrier. Rust Result success projection still requires actual success evidence; unresolved generic parameters are not replaced with an invented concrete type.
- Standard-library catalog revision 18 and external API catalog revision 16 invalidate prior catalog snapshots. Targeted langmeta, Go and Rust package tests passed without short mode; the shared return interpreter has 100% statement coverage. No full workspace suite was run.

## 2026-11-10 Imported callable endpoint ownership

- Same-file callable endpoint reuse now respects the target package, including the callee import-path metadata when the edge target is that endpoint. A local same-name Reader method must not claim an imported archive reader call. Unconstrained targets retain existing behavior; unrelated source endpoints are not constrained by callee metadata.
- The tar.NewReader standard-library catalog supplies its qualified positional return type, preserving receiver package identity through factory aliases. The raw parser may leave imported endpoints unresolved for CodeIndex to resolve; tests verify the production parser and public CodeIndex path rather than requiring an invented parser resolution.
- Targeted Go, shared endpoint and standard-library tests pass: three packages, 1183 passing test events, no skips. No module-wide suite was run.

## 2026-11-07 Go constant ownership

- Go function and method emitters no longer place callable IDs in ConstValues when their bodies return a string literal. That side table belongs to constant/enum nodes; the storage ownership check remains strict. Function/method declarations and real constant declarations are covered together, including escaped, raw and empty return strings. This removes the invalid producer rather than filtering rejected rows during persistence. Go extractor revision 93 invalidates earlier persisted graphs.

## 2026-11-04 PHP opaque constructor configuration

- Full value flow retains constructor arguments and lexically declared captures of callable values inside configuration arrays as candidate dependencies of the constructed object, with a diagnostic at the constructor. Local closure aliases, literal arrays and later writes into known arrays are followed under the async binding limit; array writes retain a located candidate diagnostic. By-value captures use the closure-creation snapshot, while later same-owner writes to explicit reference captures remain candidates. Exhaustion reports a located binding-budget gap. The callable body is not evaluated at registration, unrelated captures are excluded, and the result does not claim that a callback runs. This covers unknown external constructors whose unresolved return facts cannot otherwise reach the persisted object. PHP extractor revision 64 invalidates earlier graphs.

## 2026-11-04 Native pointer offsets

- C and C++ share only the syntax selection of `+` and `-` operands through `languages/langutils/cnative`; each extractor checks its own lexical pointer or array binding before selecting storage. Opaque writes retain the original object and unknown extent, including `&*(pointer + offset)`, and remain candidates. Multiple dereferences retain a conservative root-object write and the located unresolved-target diagnostic; this does not establish the identity of the ultimate pointee. Arbitrary pointer arithmetic and indirect aliases are not claimed complete. C extractor revision 29 and C++ revision 52 invalidate previous graphs.

## 2026-11-03 Deferred callback capture (W21)

- TypeScript chained calls preserve the nested call result as the actual outer receiver, and select structural method identities by method name at the shared source position. Preserved unresolved identities permit the existing conservative invocation binder to associate a callback without equating distinct methods or scopes. The callback remains candidate with a located opaque diagnostic. Parser contract 114, TypeScript extractor 125 and resolver 107 invalidate older facts and cached graphs.

- JavaScript Full value flow seeds closure bindings only from actual capture edges. Local parameters retain precedence, including shadowing. Extractor revision 42 invalidates graphs produced before capture values were bound.
- An unknown nested receiver registration can preserve captured values as candidate inputs to later calls on the same recorded root, within the same callable and file. Complete call identities and source order are required; the diagnostic remains attached to the registration. This is a conservative callback effect, not a complete Axios interceptor model. Resolver revision 106 invalidates earlier graphs.

## 2026-11-03 Awaited result projection and object binding spans (W21)

- Rust mutable borrow arguments use the existing `LocationValues.OpaqueCallEffects` boundary, capturing actual receiver and argument inputs and bounded weak writes at the original call site. Borrowed fields and slices retain their actual root object conservatively. Later identifier reads include prior possible content while preserving the pre-call value; immutable borrows and unrelated objects do not acquire output writes. Base+Full and Full-only parser regressions, native ureq reader/chunk timing and fixed SDK execution pass. Output remains a partial candidate, not a complete whole-buffer overwrite.

- Result success evidence now survives the existing `DataflowFact` clone/materialization authority, preserving explicit true, false and absence. The shared finite projection predicate serves both factory receiver binding and external content guards. Rust observes only direct `?` projection through await/parenthesis wrappers; unrelated computations cannot inherit success. Simple identifier receivers now publish the common receiver identity and bound mode before type inference, while compound receivers require actual value-flow authority. Parser contract 113 and Rust extractor 68 cover these changes. Reqwest/ureq native Memory/SQLite/reopen now pass verified response content and URL isolation; pending/error and additional consumption variants remain under validation.

- Explicit generic method syntax now reuses the same unwrapped callable in receiver refinement, result materialization and argument handling. This preserves actual receiver values for `decode::<T>()` in Base and Full. Reqwest JSON method signatures are cataloged without a complete content effect: arbitrary `Deserialize` implementations may execute user code, so actual body-to-result reachability remains candidate. Fixed reqwest 0.12.9/ureq 2.12.1/serde_json 1.0.154 SDK fixtures compile and 14 local cases pass; dynamic field reads retain a located missing-definition diagnostic.

- Kotlin assignment facts now retain the actual AST source column and callable owner in both base and full materialization through one shared language entry. `AssignmentFact.SourceCol` uses the public 1-based contract; unknown remains zero. Parser contract 112 and Kotlin extractor 40 invalidate prior facts. The actual-position regression and whole Kotlin package pass; the shared result-field selector validator also passes. These checks do not establish native OkHttp consumer precision.

- Extension binding metadata now distinguishes a method's declaring package from its receiver's package via receiver_package, validated only for explicitly declared methods. Both standard and external method loaders preserve the shared field. The resolver extension-binding consumer and Ktor contracts are still being implemented; this metadata alone supplies no new model coverage.

- Kotlin stable named imports may carry a deferred lookup marker; construction identity uses their selected import declaration and exact catalog signature, not deferred runtime target execution. Dynamic or unstable bindings and source type/value occupancy cannot grant this evidence. Whole Kotlin package regression passes after updating the existing actual-call identity assertion for its now-explicit zero arity.

- Kotlin catalog construction uses actual constructor syntax, a selected stable import, exact declared type/constructor metadata and actual argument arity. Explicit nested constructors below imported types share the same source target in structural and value-flow stages. Source types and callable/value shadows retain source resolution. Kotlin call facts now retain actual arity rather than depending on available argument flows. Kotlin extractor revision is 39. External API catalog revision 10 adds Kotlin-specific OkHttp metadata, including a conditional partial body-property definition; consumer completeness and Ktor remain pending.

- External API catalog revision 9 adds conditional Java OkHttp response/body consumers and Apache default-client entity consumers. A metadata-only unconditional receiver-state preservation contract may declare no effects and no complete return slots; it cannot require a default receiver or conditional origins. Default return-state contracts reject conditional origins because the separate state authority does not prove those conditions. This avoids silently converting content conditions into unconditional state evidence. Ordinary return fallback remains active for state-only entries.

- Java constructor call arity now comes from actual argument syntax, including arguments without available flow sources. Fully qualified value declaration types gain package-qualified receiver evidence only when the exact type exists in the catalog and the qualifier root is lexically unoccupied; unknown types, arrays and source qualifier types retain fallback. This reuses the existing lexical and catalog authorities. Java extractor revision is 59. OkHttp Memory native checks pass; lifecycle and final gates remain pending.

- The shared content schema now supports bounded required actual-result origins. Each condition specifies an actual input port, exact package/receiver/arity and one exact name or an explicit finite name set, plus optional default receiver proof. Explicit any_of alternatives and recursive inputs share a six-level bound, needed for stream consumption after future consumption; mixed alternative/identity predicates are rejected. Conflicting/duplicate/empty names, fields, unknown arities and conditional fresh-state factories are rejected. Metadata-only fresh factories declare no complete content returns. Standard-library catalog revision is 14.
- Java JDK HTTP catalog entries retain the actual HttpClient/HttpRequest/HttpResponse, Builder, BodyHandler and CompletableFuture carriers. HttpResponse.body gains a conditional body model only for an actual send result, or actual sendAsync result consumed by an unchanged future's join, from a default newHttpClient and an actual no-argument ofString/ofByteArray/ofInputStream handler result. InputStream.readAllBytes requires that same proven response-body origin and transfers only the actual receiver content. Replacing/discarding, custom clients, unknown/reassigned handlers, arbitrary InputStream implementations, closed streams and canceled/manually completed futures remain conservative. No unconditional send/body or generic stream content model is attached.
- A Java nested type selector can gain explicit receiver evidence only below a selected imported type, with absent value occupancy and every nested component declared in the catalog. Source types, local values, wrong imports, computed receivers and unknown nested components retain fallback. This belongs to the Java call-syntax adapter and reuses the existing lexical/import/catalog authorities; it does not add a second resolver. Java extractor revision is 56.
- Native Memory/SQLite/reopen checks require newHttpClient, send, sendAsync, newBuilder/build and BodyHandlers ofString/ofByteArray/ofInputStream/replacing/discarding identities. Replacement/discarding, canceled or manually completed futures retain candidate paths; supported unchanged future consumption can discharge only its body operation. The JDK-only fixture compiles with javac 21.0.3; the SDK contract program passes 12 checks. Java parser package regression passes; final frozen-source coverage remains pending.

- The shared catalog schema now validates explicit public header bindings (path, package, namespace). externalapi exposes an exact header lookup and includes header bindings in its effective fingerprint; header paths are not derived from namespace spelling. CPR 1.11.1 contributes only cpr/cpr.h, cpr::Get with one argument, Response, and its text field. Quoted includes remain local; the known angle include is a dependency rather than a standard-library header. C++ extractor revision is 49 and external API catalog revision is 7.
- C# field receiver inference additionally accepts one actual prior local alias of a field read. Multiple assignments, call-result reassignments, same-line uncertainty and foreign sources retain fallback. Native alias consumption requires a model hit at its own result, not merely a hit elsewhere in the fixture.

- DataflowFact now preserves explicit true and false call_result_awaited evidence; absent or incorrectly typed evidence stays absent. The parser already emitted actual await evidence, but unresolved-endpoint projection discarded it before indexing. The shared fact projection is the single authority; no language-specific index repair is added.
- LocationValues allocation and reference nodes retain the actual expression end coordinates. Factory field inference can therefore associate a result inside an await expression with that exact object binding, rather than choosing a later assignment to the same local. Missing, multiline, ambiguous or foreign bindings retain conservative fallback.
- C# HttpContent string, byte-array and stream consumers have finite no-argument catalog contracts. Native Memory/SQLite tests now require actual consumer model hits in addition to candidate reachability. These checks do not establish default HttpClient state or complete unknown request overloads.
- Java direct nested-call arguments retain explicit inline_call_result syntax evidence through the shared DataflowFact projection. The guard checks the actual argument occurrence before accepting evaluation order independent of textual start order. Ordinary local arguments, unmarked or foreign occurrences cannot use this exception. Java extractor revision is 57 and parser contract revision is 111; resolver revision is 91. Full frozen-source acceptance is still pending.

## 2026-11-03 Literal argument evidence and fasthttp failure buffers (W21)

- SDK v1.58.0 confirms Get/GetTimeout/GetDeadline/Post can return the caller's existing buffer on failures before response reset. Body models now include argument 1 as a possible source of return slot 1 as well as external response content. Complete slots describe this union; status/error slots are unchanged. This is a value dependency, not a mutable-output extent, so the existing return-effect schema is reused without extending interval rules.
- Call metadata records only syntactically proven literal argument positions. Go nil first requires absent file-local lexical binding, then a separate authoritative package lookup in calltarget. Parser-local nil positions alone never admit a model; sibling-file shadows, incomplete package facts and missing resolver context clear prior proof. A shadowed or ambiguous nil cannot suppress fallback. The shared decoder accepts canonical positive positions across JSON persistence. This supplies actual absence-of-content evidence without manufacturing graph nodes for literals. Missing facts alone never prove a literal.
- Parser contract 109, Go extractor 92, resolver 88 and external catalog 6 invalidate earlier identities. Production metadata uses the shared basetypes key; the existing externalflow input gate remains the only model admission authority.

## 2026-11-03 HTTP precision expansion (W21, in progress)

- Factories and methods may declare an awaited result type and a distinct result package only with an explicit carrier/result type. JS, TS and C# record await from the actual grammar parent chain; wrapping expressions are transparent and nested argument calls do not inherit the outer await.
- RestSharp metadata lives in externalapi; thirdparty only classifies its namespace. Content field effects intentionally omit complete_returns so custom handlers, request configuration and interceptors retain conservative alternatives.
- Known string property keys reuse the same actual field-definition authority; dynamic keys retain missing-definition evidence. fasthttp Do uses partial extent after SDK tests showed failures before response reset can retain prior content.
- The existing content schema remains authoritative. `accepts_zero_receiver` is valid only with `requires_default_receiver` on a method; it permits model admission from an actual empty struct literal without treating arbitrary constructors or parameters as default state.
- Go emits `value_zero_initialized` for actual empty struct allocations, independently of library spelling. Existing alias, write and loop checks still invalidate default-state admission. Dynamic/custom clients keep conservative effects and diagnostics.
- fasthttp response Body uses receiver-content semantics; package Do declares independent external content on the actual response output argument. Client/HostClient effects require proven default state.
- This work excludes git commit/push under the user's latest scope correction. Historical W17–W20 evidence remains frozen.

## 2026-11-03 Resty lifecycle follow-up (W19, accepted)

- ContentModel owns generic default-receiver requirements, fresh/receiver return-state provenance and configuration-preserving receiver effects. Existing metaconfig validates these declarations; externalapi owns Resty signatures and state declarations. No library-specific AST branch or second catalog loader is added.
- Go preserves qualified catalog result types and reference identity per actual return slot. Pointer aliases share mutable content, including conditional writes and local function argument effects. Chain typing uses lexical root bindings rather than another callable's same-spelling local.
- Endpoint refinement distinguishes nested call names sharing a starting position; identical ambiguous occurrences remain unresolved. Canonical endpoint normalization preserves exact existing node identities, keeping nested result values with distinct qualified identities separate.
- FullValueFlow retains a candidate actual result obligation for unknown method sources that cannot be persisted, while retaining the original unresolved source endpoint. Base-mode call-source contracts remain unchanged.
- Parser 106, Go extractor 89, resolver 85 and externalapi 3 invalidate earlier indexes. Import semantics 11, thirdparty 2, stdlib 10 and query v30 remain unchanged. W19 passed all four module suites (actual engine effectiveness scans excluded), vet, relevant races and three frozen resource rounds. Complete-package merged Go coverage is 90.42%; all other scoped common packages exceed 80%. Unknown error slots remain candidates and are never labeled as verified body content. See TODO/full-value-flow-acceptance/20261103/W19-resty-lifecycle in the workspace root.

## 2026-11-02 FullValueFlow final acceptance

Parser contract 98 and C++/PHP/Rust revisions 47/59/66 passed complete parser tests/vet in workspace v91. Current source native coverage v99 passed all twelve language-related package thresholds of 90%; the minimum is TypeScript 90.05771249%. Source native v90 retained 1704 directional observations across eleven languages and both stores. Exact per-language mechanisms and candidate/incomplete boundaries are documented in vulndemo/others/full-value-flow/README.md. Earlier sections retain historical increments, not outstanding final acceptance tasks. W14 also passed current consumers, races and three independent resource/warm rounds; actual model/engine scan effectiveness remains excluded.

## 2026-11-02 Base callable identities and saved native tasks

C++ ADL evidence now separates a possible global ordinary target from an additional associated namespace. A known global class argument retains the ordinary declaration only as candidate proof; namespace ADL, explicit templates, function pointers and ambiguous inheritance remain unknown. Rust numeric index accesses explicitly retain unknown receiver evidence instead of binding their numeric field to a value node. Complete C++/lexical tests and the ADL contrast passed v70/v71; the eleven-language native matrix passed v75. Current parser contract is 98, with C++/PHP/Rust extractors 47/59/66.

Final construction-boundary regression rejected PHP's post-construction metadata mutation outside endpoint resolution. Source receiver selection now delegates to endpoints.RefineCallReceiverValues, which admits only a unique caller/line/column structural occurrence, clones identities, and rejects missing or ambiguous sites. PHP contains no constructed-edge metadata mutation. Public endpoint boundary tests, complete tsemitter and PHP packages passed v49. Parser contract 97 and PHP extractor 58 freeze this final boundary correction; the v45 workspace run failed and cannot be final acceptance.

PHP object creation participates in the existing argument/result occurrence syntax. Its direct arguments child has no Tree-sitter field, so PHP declares the existing unique-child ArgumentsPath and its dataflow walker selects that same direct child. Fiber constructor callbacks remain distinct from start suspension values and getReturn final values. Deferred callback metadata survives compact fact round trips and identity scoping. Parser contract 96, PHP extractor 57 and standard library catalog 7 invalidate stale facts. Complete PHP, basetypes, metadata and pipeline tests passed v43; actual Fiber positive, isolation, unstarted, start-result and replacement boundaries passed both stores and directions in v42.

PHP generator yields retain actual source values as async candidates under MaxAsyncBindings; truncation is explicit. Exact Generator.current consumption uses source-recorded receiver identities. Explicit single named function return annotations propagate through their unique lexical declaration, without graph/name heuristics. Sequential PHP writes use actual value tokens. Captured copies may change lexical scope ID while retaining the same declaration token; deferred write joins use that token plus actual graph ownership. PHP/lexical/pipeline, the eleven-language native/capture matrix and generator budget boundaries passed v26–v28. Exact callback scheduler metadata is shared and validated in catalog version 6; C++ and Rust call results now preserve actual receiver values too.

Java call-result facts now retain actual receiver value identities through compact DataflowFact conversion, cloning and repository scope rewriting. Exact CompletableFuture join/get contracts consume these values, rather than using receiver names. Sequential Java writes retain distinct actual identities. Java native positive, independent-task and replacement cases passed both stores and directions; basetypes, language metadata and the complete Java package passed (`full-value-flow-future-parser-v21.log`). Parser contract 94 and Java extractor 52 invalidate stale facts.

Exact catalog metadata now declares a 1-based async payload argument for Promise.resolve, Task.FromResult, asyncio.create_task and ensure_future. Shared validation rejects negative, unknown-signature and out-of-range positions. Effective metadata participates in both catalog fingerprints and catalog version 5. Sequential JavaScript and C# assignments now use actual write versions; conditional joins retain their conservative binding. Native task protocol fixtures and consumer acceptance are in progress, not yet accepted.

Returned executable identities now share the same grammar/lexical authority in BaseValueFlow and FullValueFlow. Base emission excludes scalar captured reads; deferred scalar definitions remain candidate and require exact lexical declaration plus actual outer ownership or recorded capture evidence. This lets bounded dependency discovery see returned function pointers before a selective full upgrade. Existing return edges are enriched rather than duplicated, including Java supplier returns.

Capture timing now has real fixtures for all eleven languages, respecting Java effectively-final captures, Rust move captures, C explicit environments and C++ reference lifetimes. The complete native language baseline, Go conditional references and capture timing passed both stores and directions (`full-value-flow-current-complete-matrix-v2.jsonl`, 52.483 seconds). All language packages, pipeline and lexical/reference packages passed before the subsequent Base identity increment (`full-value-flow-current-parser-v1.log`).

Saved Promise/coroutine/Task/Future instances have additional positive, independent-instance and replacement-before-await fixtures for JavaScript, TypeScript, Python, C# and Rust. They exposed Python's reuse of one scalar value node across sequential writes. Sequential assignments now retain their actual write tokens; uncertain control regions conservatively retain the existing shared binding. The Python native matrix, including mutable captures, passed 152 directional observations (`full-value-flow-pending-python-v3.jsonl`). Parser contract revision is 92. Broader library task protocols and final acceptance remain open.

## 2026-11-02 Mutable capture returns

The existing pipeline normalizes a returned local callable to its exact lexical initializer, replacing obsolete scalar return identity at the same occurrence. Capture endpoints are reconciled after FullValueFlow emits actual locals. Exact lexical lookup corrects repeated local names, including already resolved structural captures; Python nested named functions share their grammar-proven closure owner. Go records actual assignment targets separately from declaration identity in LexicalBindingEvent.WriteTarget, preserving named-return lookup. Lexical wire version is 10; zero write targets are omitted without changing historical snapshots. Parser contract revision is 91.

Go/JavaScript/Python mutation-after-creation, direct local invocation and capture isolation passed memory/SQLite, both directions (`full-value-flow-capture-timing-v8.jsonl`). Full pipeline/Go/JS/TS/Python/references/lexical regressions passed (`full-value-flow-capture-local-parser-v1.log`). Final coverage and broader remaining P4 mechanisms are still open.

## 2026-11-02 Returned callable identity

Creator invocation metadata is now owned by basetypes.CallableCreator; all four identity components are required. Capture endpoints are resolved through the existing references authority immediately after closure emission, before FullValueFlow consumes them. Deferred scalar returns require an actual recorded capture and are explicitly candidate/deferred_capture; ordinary scalar returns remain owned by reaching-definition analysis. Grammar descriptors now identify direct expression-bodied returns. Exact known declaration starts are accepted even when a producer omitted the end column, while explicit lexical-token metadata remains authoritative. The latest full parser regression passed for pipeline and nine modified language packages. Native captured return checks passed for JavaScript/Python/Kotlin/C++; mutable captured storage and final coverage remain open. Parser contract revision is 90.

The existing pipeline FullValueFlow stage reuses SourceBindingSyntax return slots and the source-operation callable boundaries. Literal values select exact source occurrences, including repeated emissions of the same canonical identity. Named function returns use the validated lexical snapshot. Go declarations without a start column require their exact lexical declaration token. The shared edge budget and owner admission apply to these facts. PHP, C# and Rust no longer enter returned callable bodies as scalar expression sources. Native fixtures for all eleven languages passed both Base+Full and Full-only extraction; factory returns contain only their actual executable identity. Parser contract revision is 89. Captured environments, mutable capture timing and final acceptance remain open.

Kotlin explicit and default prelude array factories have passed native source acceptance, including invocation isolation and source shadowing. Stdlib and builtin catalog versions are both 4; arrayOf belongs to the stdlib catalog. The five native conditional value-copy adapters (C, C++, Go, PHP and Rust) passed old/new branch and detached snapshot checks in memory and SQLite.

## 2026-11-02 Catalog-owned container factory contracts (in progress)

The existing metaconfig CallableSpec and stdlib Factory own ElementsFromArguments; strict validation permits it only on factories. No language spelling check grants this behavior. Kotlin prelude array factories are the first exact catalog entries. Catalog version 4 invalidates older symbol metadata. The existing CodeIndex dataflow package will interpret resolved factory calls and source-anchored location facts under caller-owned limits; it will not add a second query traversal or a new infrastructure layer. Native source acceptance and shadowing checks remain pending.

## 2026-11-02 Conditional value snapshots

The shared bounded state CopyObject snapshots every admitted source alternative without joining the copy to its sources. LocationValues.BindCopyObject preserves the prior target under conditional assignment and owns the copy/budget policy. PHP arrays, C++ value storage and Rust arrays use this authority. Shared state and emitter tests passed at 99.3% and 82.6% coverage; all three language packages passed. Native PHP old/new branch values and later-source-write isolation passed in memory and SQLite. Parser contract revision is 87. Equivalent native C/Go conditional value-copy coverage and final workspace acceptance remain open.

## 2026-11-02 Returned-call ownership and return slots

Go and Java direct returned calls use their owned call-result facts rather than bare return shortcuts, preserving invocation positions through nested helpers. The common CallFact ResultMetadata authority emits the return position for valid owned results. Native nested-reference fixtures now include positive forwarding and negative calls before rebinding for all eleven languages. Parser contract revision is 86; broad final regression and coverage remain pending.

## 2026-11-02 Conditional reference coverage across eleven native languages

- C/C++ address and dereference expressions now retain the actual lexical object's identity. Conditional pointer assignments use the shared bounded LocationValues join; C++ references retain their existing assignment-to-storage semantics. PHP object assignments and Rust borrows use the same join, while existing array value-copy branches keep independent snapshots.
- Rust memory reads preserve an occupied lexical declaration when the branch value is unknown. Such call arguments are explicitly candidate/may_alias, and BaseValueFlow does not mark their call complete. Both flow stages reuse materializeRsCallFact, retaining actual call coordinates and argument metadata.
- Go retains previous reference objects before assignment updates lexical bindings. Native reference bindings are persisted for Phase3 replay; multiple actual reference definitions after branch merging use the shared bounded alias state. Value copies remain snapshots. Joins report budget rejection through the existing completeness contract.
- Five actual positive/negative source cases per added language check the previous object, new object, a distinct field, a real callee and a call before rebinding. Targeted Memory/SQLite forward/reverse gates pass for Go, C, C++, Rust and PHP; the original Go 352-observation baseline also passes. Combined and consumer acceptance is running, not yet a final workspace pass.
- Parser contract 85; Go 77 / C 19 / C++ 40 / Rust 59 / PHP 50. Library container protocols, returned callback capture timing and broader async mechanisms remain open.

## 2026-11-02 Native awaited call results (in progress)

- JavaScript and TypeScript returned calls now use the same actual CallFact result binding as local assignments. Python and C# unwrap native await/parenthesized expressions at assignment, return and location-write consumers, suppressing generic callee-to-value shortcuts. Python/JavaScript/TypeScript Full-only emission reuses each language's existing fact materializer. Call coordinates anchor the actual call rather than the enclosing declaration or return.
- Native six-language fixtures cover awaited identity, nested return-await, discarded tainted results and a separate safe invocation. Production Memory/SQLite queries pass all 780 language/direction observations. A new parser gate compares actual result sites across Base+Full and Full-only. It exposed Rust's Base-only assignment guard; both modes now use recordRsCallResult. All seven targeted parser packages pass. The historical JS/TS chain assertion now requires the actual load invocation and call-site metadata; the obsolete JavaScript bare return materializer is removed.
- Multiline stored-await tests also exposed direct callee-to-property shortcuts in JS/TS assignments. LocationFlow.WriteExpression now shares initializer call-result emission, including exact call coordinates. Six native languages add stored-await and cross-invocation isolation cases. The merged production gate passes 1656 observations: Go 352, other languages 828, callable lifecycle/budget 476 (`full-value-flow-native-integration-v6.jsonl`). Separate full parser packages pass, including JS/Python multiline binding tests; JS/Python are each 90.0%, shared jsts 95.3%.
- Parser 81 / JavaScript 33 / TypeScript 117 / Python 64 / C# 55 / Rust 58 invalidate previous analysis. Native await does not establish arbitrary task scheduling, Future/Promise library contracts, thread communication or captured-mutation ordering. Those W12 boundaries remain open.

## 2026-11-02 Unconfirmed indexed storage protocols (in progress)

- Kotlin native indexing and assignment suffixes now emit actual read/write values and reference aliases using LocationValues. Stored invocation results share materializeKotlinCallFact with collected calls, including Full-only metadata. No arrayOf/collection name heuristic or unproved standard-library factory seeding is added.
- LocationAccess can carry an explicit container_protocol_unconfirmed assumption. Unknown Kotlin get/set and C#/C++ overloaded indexers use weak unknown-key locations: arbitrary operators may ignore the selector, so syntactically distinct indexes cannot prove separate storage. Native source-operation facts retain selectors independently. Actual native C#/C++ array allocations retain precise keys and strong updates.
- Tests include genuine indexers that ignore the index in Kotlin, C# and C++, plus Kotlin alias, unknown key, overwrite and stored-call cases. Kotlin's distinct-index and overwritten-array controls deliberately remain candidates until protocol resolution; this is accepted loss of precision, not verified flow or a negative-control success. Targeted production queries pass both stores/directions (236 observations). Full language tests pass at Kotlin 90.9%, C# 90.5%, C++ 90.3%. Parser 79 / Kotlin 31 / C# 54 / C++ 39 invalidate earlier evidence. Exact factory, get/set and library container contracts remain open.

## 2026-11-02 Go loop-carried operation closure (in progress)

- A real-source field read preceding its loop write reproduced a missing source-to-result path before the fix (`full-value-flow-loop-before-v2.jsonl`). The existing Go conditional walker now performs one additional source pass at each outermost loop, retaining weak updates and entry definitions. Nested loops share that replay, so AST work is at most doubled rather than exponential in loop depth. This is finite operation-graph closure, not runtime iteration unrolling or a new solver.
- Actual source tests cover fields, map keys, nested loops, multi-stage iteration chains, distinct fields and writes occurring only after the loop. Six added cases pass both directions on Memory/SQLite (176 full-mode observations across all 44 Go cases). Native parser tests check source-position back edges and candidate proof in Base+Full and Full-only configurations. Go 76 invalidates prior facts. Full scope, escape and async acceptance remain open.

## 2026-11-02 C/C++ native arrays and explicit reference storage (in progress)

- C/C++ adapters now use actual subscript grammar fields, lexical receiver declarations, positional initializer elements and call-result write values. C++ uses the grammar's `indices` / `subscript_argument_list`, without reusing C's `index` field. No new package or alternate update engine is introduced; LocationValues and State.CopyObject remain authoritative.
- Native pointers retain source object identity; C++ references retain their designated storage on assignment, while value assignments snapshot object fields. Unknown and designated initializer keys remain weak candidates. Overloaded C++ indexers without native array allocation proof remain may-alias candidates. This does not close pointer arithmetic, escapes, custom copy operators or all standard containers.
- Shared valueflow.IntegerIndex owns numeric normalization with an adapter-selected radix. C/C++ leading-zero octal cannot be interpreted as decimal: actual `010` and `8` access the same key, while `10` remains separate. Unsupported suffixes and overflow remain unknown; DecimalIndex retains decimal-only semantics for other adapters.
- C/C++ actual source gates pass both stores and directions: 13/17 additional cases, including pointer/reference aliases, value-copy isolation, reference assignment, radix identities and C designated initializer candidates. Full parser package tests pass at 91.0% / 90.3%; shared valueflow is 99.0%. C 18 / C++ 38 invalidate earlier facts. Final workspace acceptance remains open.

## 2026-11-02 Rust array borrow and value snapshots (in progress)

- Rust location extraction distinguishes explicit reference borrows, known array values and new/unknown bindings within the existing walker. Borrows share actual object identities; array value assignment snapshots through State.CopyObject, capturing the source object before rebinding. Fresh/unknown assignments do not keep stale object state. This does not claim all Rust ownership, Vec, move, dereference or lifetime semantics.
- Indexed reads/writes and explicit/repeated array initializers use LocationValues. Repeat values are written weakly at an unknown index, preserving possible element flow without unrolling counts or treating the length as an element. Stored invocations use real call-result bindings in Base+Full and Full-only modes, with one materializeRsCallFact authority.
- Thirteen actual array cases pass Memory/SQLite queries in both directions; full Rust tests pass at 90.5%. Parser 78 / Rust 57 invalidate earlier facts. Decimal index normalization is now owned by valueflow.DecimalIndex, shared by Java, C# and Rust; adapters retain token selection and language-specific digit separator ownership. Shared key tests cover canonical identity, overflow and invalid/foreign literal forms.

## 2026-11-02 Java/C# indexed location values (in progress)

- Existing language location adapters now pass actual array receivers, typed decimal indexes, explicit initializer elements and unknown indexes to LocationValues. No new package or second location update engine is added. Arrays reuse allocation/reference identity, so local aliases share writes while exact unrelated indexes remain separate. Parameter receivers retain may-alias uncertainty and unknown indexes use weak candidate updates. Unsupported index literal forms remain unknown rather than being interpreted under another language's numeric rules.
- C# marks syntax-proven array allocations separately from arbitrary overloaded indexers. Unknown indexer receivers retain candidate/may-alias evidence instead of a verified array interpretation; explicit arrays and their aliases retain exact strong-update behavior. C# extractor revision is 53.
- Member/element writes of direct invocations retain native return-to-write bindings; Java's existing call-result recorder also materializes through the same authority when BaseValueFlow is disabled. C# indexed expression regressions now verify input → actual read value → returned value, including receiver/index/source ownership, instead of requiring a scalar receiver shortcut.
- Ten array-related cases per language pass actual Memory/SQLite queries in both directions (java-csharp-array-v3, 3.262 seconds). Full Java/C# package tests pass at 91.0%/90.4%. Parser 77 / Java 45 / C# 52 invalidate earlier facts. This does not close multidimensional/nested containers, arbitrary collection APIs, pointer escape or all language copy semantics.

## 2026-11-02 Callback parameter source evidence (in progress)

- Frozen parser validation exposed the Go flow materializer mutating already constructed structural calls outside the endpoint boundary. Existing endpoints/call_endpoints.go now owns RefineCallableCall; the Go producer supplies its unique native call occurrence. Exact caller/line/column and closure target checks precede mutation, while structural arity and unrelated metadata are preserved. This adds one API to the existing eight-file endpoint package rather than a new package or mutation allowlist. Native occurrence tests and the unchanged construction-boundary gate pass. Python removes unreachable legacy return-call branches; actual C/Kotlin grammar tests verify explicit returns and reject assigned, discarded and throw contexts.
- Go lexical extraction records exact direct literal initializers and conservatively clears their proof after reassignment, address escape or captured mutation. C++ exposes template function declarations in their enclosing lexical scope while preserving dependent-name uncertainty; explicit parameter slots remain independently visible. Rust's dynamic-call name heuristic cannot override an already bound function, parameter or exact literal.
- Existing return-usage classification owns explicit return syntax, including Kotlin return jumps; adapters supply language AST facts. JS/PHP/C/C++/Kotlin calls retain explicit return usage. Python return calls use the same call-result fact path as assignments, and C++ closure parameter nodes carry public 1-based positions. No graph traversal or alternate binding engine is introduced in parser.
- The eleven-language callback-parameter source gate passes both stores and CF/TF directions, while retaining uncertainty at unconfirmed boundaries. Higher-order return/capture/async acceptance remains open. Parser 74 invalidates prior facts; changed extractor revisions are C 17, C++ 37, JS 31, Kotlin 30, PHP 49 and Python 63, with Go 75 and Rust 56 from the preceding lexical changes.

## 2026-11-02 Go callable fact coalescing (in progress)

- Go BaseValueFlow now indexes structural calls by actual caller and source position, refining one unresolved call with the flow walker's actual closure target. It no longer adds a contradictory unresolved/resolved pair for the same direct invocation. The existing materializer owns this operation and rebuilds ExtractionResult edge keys after endpoint refinement; no new package or lookup engine is introduced. Parser contract 72 / Go 74 invalidate old snapshots. Historical binding gates now assert the actual closure's canonical identity rather than the superseded unknown variable target.

## 2026-11-02 FullValueFlow location adapters (in progress)

- Lexical snapshot v9 adds exact callable declaration identity to write events. Current-source queries clear stale identities on subsequent writes and preserve deferred/dynamic uncertainty. Named JS/TS arrows bind their parameter ownership to the actual closure. PHP, Rust and C# expression-bodied closures retain return values; Kotlin registers explicit lambda parameters and tail returns in the existing callable body index. Route registration accepts an actual closure owner, preserving Ktor lexical containment.
- C function-pointer initializers/reassignments select prior source declarations through the shared lexical query; conditional writes remain unknown. Java literal identities are parser facts, while functional receiver invocation is an explicit method capability in the existing standard-library catalog. No general member-name heuristic is used. `CallFact.ResultMetadata` now marks invocation results consistently for pending-fact binding. These changes add no new package or graph traversal authority.
- The ten-language source matrix has 388 passing observations including one direct callback and one unused-closure isolation case per language (`full-value-flow-callback-v13.log`). This does not close higher-order, mutable capture, async, pointer escape or remaining container mechanisms. Parser/Resolver/catalog revisions are 71/59/3; language extractor revisions advance for the changed adapters.

- JS/TS literal object/array writes now share their lexical allocation with subsequent reads; holes preserve indexes, and spreads/computed keys remain candidate. Literal call results use the existing invocation return binding rather than callable shortcuts. Python now records dictionary/list/tuple element locations, exact empty string and typed integer keys, alias writes and strong overwrites. PHP adds actual array element operations, decimal string key coercion and snapshots for known local array value copies; references, nested copy-on-write and unknown array types remain open.
- The current non-Go production gate has 308 observations (ten languages, both stores/directions). This includes JS/TS/Python/PHP initialization and call isolation, Python typed keys and aliases, and PHP array copy isolation. It does not establish all callback/async/container semantics. New grammar adapters remain in existing language flow responsibilities; no generic parser or second location-state implementation is added.

- Local state limits are configurable through `ExtractOptions.ValueFlowLimits`, normalized and validated before parsing. One empty validated prototype supplies independent callable snapshots through the emitter; Go and the ten other language adapters share this factory. `MaxAsyncBindings` controls pending Go channel reads and nested spawned-closure expansion. Indexer option cloning preserves both fields.
- The existing file fact builder now refreshes after closure extraction, making late closure parameters visible before base/full flow stages. Go spawned local function values resolve their actual closure AST and bind scalar/channel arguments with candidate async evidence. Nested field paths and a keyed container below a field are supported; deeper alternating object/key alias semantics remain pending.

- Java and C# now use actual allocation/reference and read/write values. Seven non-Go languages pass cross-call positive, call-isolation and overwrite source gates. Invocation metadata projection is owned by `basetypes.CallFact` and consumed by Go, JS/TS, Python, PHP, Java, C#, Kotlin and Rust materializers. C# direct call assignments retain return edges instead of callable value-flow shortcuts.
- Combined field paths and typed keys remain distinct in the shared location state. Parser budget and unavailable reaching-definition diagnostics are persisted on graph nodes. Attribution currently conservatively covers the file, since an omitted path may have no callable endpoint; this may over-report incompleteness but cannot assert complete absence from that file. No synthetic vulnerability or declaration shortcut is introduced.

- `tsemitter.LocationValues` is the sole operation-node/value-edge emitter for the new location adapters. It owns source-anchored reference allocation identities; `modelutils/valueflow.State` remains the AST-independent bounded update authority. Language adapters supply lexical receivers, keys, operation nodes and control uncertainty. Dependencies remain language → tsemitter/valueflow → basetypes; no graph-store dependency is introduced.
- Go, Python, PHP, JavaScript/TypeScript, Kotlin, C, C++ and Rust now consume the shared emitter for actual field operations. JS/TS share one grammar adapter in the existing `langutils/jsts` responsibility; numeric properties normalize to string keys, while unhandled escapes/computed keys remain unknown. PHP reference binding currently covers object members, not array copy semantics. Rust and C/C++ direct fields do not establish complete pointer/move/alias support. C query traversal conservatively retains weak candidate writes until branch joins are available.
- Kotlin full flow no longer suppresses member reads under the incorrect assumption that BaseValueFlow emitted them. C++ declarations reuse the existing declarator-identifier parser, including pointer declarations. Tests formerly asserting declaration-to-value edges now assert actual access values; structural reads remain independent.
- Real source field-same/field-distinct cases for ten other languages are shared in vulndemo. All 80 combinations of language, Memory/SQLite and forward/reverse pass. This narrow gate does not establish complete language or mechanism coverage. No new general-purpose package or alternate AST traversal is added; the new files remain within each language's flow responsibility. Full workspace, coverage, race and mechanism matrices remain pending.

## 2026-11-01 Shared query evidence vocabulary

- basetypes owns QueryResolutionState and the access/value proof gap shared by parser consumers, CodeIndex policy and MGSAST graph contracts. Query states remain separate from persisted numeric ResolutionState. This removes the graphprov-to-CodeIndex dependency without copying validation rules or introducing a new package. Wire values and parser extraction semantics are unchanged, so the parser revision is unchanged. Both new public functions have 100% statement coverage. Isolated basetypes tests cover 70.1%; combined basetypes, language, emitter and pipeline tests cover 82.81% (2178/2630 statements), separately from the passing 11-language extraction coverage gate.

## 2026-11-01 Route participant reference and composition phase (completed)

- Extend the existing participant and RouterFact contracts with source registration provenance. Language parsers retain arguments only; cross-file binding remains CodeIndex-owned.
- Reuse existing language capability packages; no additional parser package or call edges. Go use/with/group middleware facts keep occurrence identity, including repeated registration.
- Shared JSTS extraction retains Express use and Fastify use/addHook arguments after existing receiver checks. Dynamic/spread expressions stay unknown. Go function declarations expose the exact lexical token identity; CodeIndex reuses lexical.ContainsDeclaration instead of owning a second matcher.
- Parser contract 66; Go 71, JavaScript 26, TypeScript 111. Non-short targeted packages passed: Go 90.1%, JavaScript routing 91.9%, TypeScript 90.1%, JSTS 95.6%, lexical 97.9%; new lexical identity and declaration matching APIs have 100% statement coverage. Full parser tests and vet passed after independently attributing the Go snapshot change to the declaration token. The full 11-language coverage gate passed at 90.1%-91.9%; unsupported dynamic composition remains outside the proven facts.

## 2026-11-01 Hono lexical binding and query closure

- Reused shared LexicalQuery, parser import facts and unique-import selection for Hono constructors, local instances and value aliases. Shadowing, TDZ, writes and deferred uncertainty cannot become proven Hono identity. Dynamic/property forms remain conservative.
- Shared hono-binding fixture and Memory/SQLite production route queries isolate independent same-path routers. JavaScript/routing ordinary and race: 256 checks passed; relevant vet passed. New binding file coverage 96.2%; JavaScript extractor revision is 24, parser contract remains 64.
- Baseline and scope: ../mgsast/docs/根目录TODO四阶段收尾验收-20261101.md. No claim of complete TypeScript/dynamic framework or middleware support.

## 2026-11-01 JavaScript route event occurrence identity

- Express, Hono and Fastify route targets now use ToNode with file, line, column and canonical contract identity; Fastify deduplication keeps independent registrations. This fixes events disappearing before contract synthesis.
- Reused the shared vulndemo/others/route-registration fixture through CodeIndex synthesis and both backend indexers. JavaScript routing, JavaScript and graphrelations tests and race each passed 298 checks. Complete Hono lexical receiver binding is outside this change.
- CodeIndex parser contract is 64 and JavaScript extractor revision is 23; old graph rejection is tested.

## 2026-10-29 AST 存储目标、引用模式与目标级缺口（待验证）

- SourceResultSyntaxFact 增加目标类别；SourceAccessSyntaxFact 增加递归稳定基对象事实；BindingGapFacts 将 Kotlin/C++ 解构缺口关联到具体目标。括号包装实参先向语言回调提供透明内层语法。
- C# `ref readonly` 识别为只读；C++ 使用既有 LexicalQuery 解析明确可见的指针/引用别名；C typedef 的现有词法事实不足以恢复声明器方向，因此有别名时保守标为 unknown。
- ParserContractRevision=63；C/C++/C#/Go/Java/JS/Kotlin/PHP/Python/Rust/TS extractor 各递增 1。`go build ./...` 通过；未运行测试，功能及缓存失效仍待回归确认。

## 2026-10-29 Java receiver-use Parser→CodeIndex 回归

- Reused `vulndemo/others/ast-binding/ReceiverJava.java`; the real indexer call edge selects `receiverTarget()` over the same-name one-argument overload. CodeIndex SourceOperations preserves the caller's `value` receiver and the selected callee's exact `this` syntax range, while the static caller has no `this` use.
- This joins source evidence through the indexed call target and callable range only; caller-to-callee receiver value binding and report persistence remain in the final mgsast phase. Java Parser/tsmgr and CodeIndex queryserv/indexer focused tests passed; mgsast tests were not run.

## 2026-10-29 JavaScript/TypeScript 实例 receiver 语法事实

- Shared JSTS source-binding syntax records `this` only for a non-static `method_definition` directly owned by a class body. It does not infer ownership for object-literal methods, top-level functions, nested functions, or arrow captures; those need distinct receiver semantics and remain unbound.
- The fact retains the original syntax range and does not create a synthetic formal parameter. JavaScript and TypeScript parser tests compare the complete receiver fact for the positive instance-method case and reject the listed dynamic/static cases.
- JavaScript and TypeScript extractor revisions advance from 21/108 to 22/109 so old indexes are rejected; the ParserContract and query DTO shape are unchanged.
- Parser package tests and the CodeIndex SourceOperations query regression passed. Caller-to-callee receiver-use binding and report persistence remain in the final mgsast cross-layer phase.

## 2026-10-29 实例接收者与引用方向

- SourceOperationFact 新增 ReceiverUses、BindingGaps，实参及声明参数提供 ReferenceMode。接收者必须来自真实语法节点及实例方法归属；不伪造 this 参数。Kotlin componentN、C++ 自定义分解缺少独立执行事实时明确保留缺口。
- Rust match 分支值支持尾返回及显式 return match；排除 guard、scrutinee、分号终止与后续语句。C++ void* 和函数指针参数不再被误当成空 void 参数列表。
- Parser 62；Java 39/C# 44/PHP 43/Kotlin 25/Rust 50/C 11/C++ 32。全量测试、相关 race 通过，七个修改语言包覆盖率均至少 90%。引用方向只描述权限，不构成效果或别名证明。

## 2026-10-29 固定值投影与存储出现位置

- 在既有 basetypes/pipeline/语言描述器内新增 ProjectedReturns、Results.ValuePath、Accesses。容器元素路径与 callable 返回槽位分别保存；不将 Python 元组或 JS 数组的元素伪装成多个返回值。
- Python（含无括号元组）、JS/TS、C#、PHP、Rust 支持完整固定序列及解构；嵌套路径有深度和数量预算。空洞、rest/default、动态展开、带键 PHP 数组、Rust 重复数组不产生部分投影。TS 仅解开 as/satisfies/类型断言/非空断言等擦除包装，组合运算仍保留整体。
- 11 语言保留成员、索引、解引用的真实表达式、基对象、选择器及赋值写入位置；完整解构的成员/索引叶子也标为写入，嵌套基对象不冒充写入。Java/C#/PHP/C++ 补齐显式调用 receiver 事实，不制造隐式 this 形参。
- 修复公共赋值字段读取把空字段名匹配为匿名子节点的问题，恢复 Kotlin 普通接收的唯一槽位。Go 回归补充多行、同一行不同出现位置及动态调用语法；动态目标解析仍须独立索引事实。
- Parser 61；Go/Python/JS/TS/Java/C#/PHP/Kotlin/Rust/C/C++ extractor 为 67/56/20/107/38/43/42/24/49/10/31。旧索引须重建。基础类型、管线、tsmgr race 通过；11 语言包覆盖率均达到 90%。mgsast 测试及跨层验收仍暂停。


## 2026-10-29 Go 多返回转发事实

- 复用 basetypes、公共 pipeline 及 Go 语言包，不新增业务包。SourceBindingSyntax.ReturnArity 由语言声明最近 callable 的结果数；仅单个直接调用（允许纯括号）且声明多结果时生成 ForwardedReturns。
- 新事实保存真实调用位置及外层声明结果数；不推断被调函数的返回数，不生成虚拟表达式或逐槽值传播。该调用不再进入标量 Returns/TransparentReturns，原文仍保留在操作及 Expressions 中，避免把整个多结果调用当成返回槽 0。
- 分组/匿名结果、方法、注释及嵌套函数边界均由 Go AST 确认；普通单结果、显式多表达式返回和裸返回保持原路径。跨调用转发的逐槽传播尚未接入 Rule，维持能力缺口，不视作整项功能完成。
- Parser/Go 契约为 60/66。本轮不运行 mgsast 测试；Parser basetypes/pipeline/golang/tsmgr 和 CodeIndex toolscontract/analysiscontract 的非 short 完整测试、race、vet 通过，Go 包语句覆盖率 90.1%，三仓 diff --check 通过。

## 2026-10-29 固定序列、引用类别与返回归属

- 统一语言覆盖率门禁曾因新增语法逻辑仅在外包跨层测试执行而失败。补充语言包内边界断言：Go 方法/闭包结果声明和遮蔽，Kotlin 最近可调用返回，Python 静态键与运行时解码拒绝，Rust 尾块/分支/条件/语句归属。四包完整及 race 通过，覆盖率分别为 90.1%/90.2%/90.3%/90.2%；不降低阈值，不修改生产语义或版本。
- 公共 SourceBindingSyntax 描述器补充序列分隔符、元素包装及返回归属回调，复用唯一 pipeline。JS/TS 固定数组与 PHP 无键数组展开保留真实元素范围；空洞、键值元素、嵌套未知展开及动态 iterable 整组保留 Expanded。
- PHP/C#/C++ 声明识别 by_reference 参数类别，复用原 metadata，不新增 DTO 或存储字段。函数指针的内部形参不污染外层形参类别及序号。
- Kotlin 返回归属检查最近可调用边界，lambda 非局部/标签返回不作为自身结果；Rust 仅沿无分号尾块和完整 if/else 分支确认尾值。复杂控制流、标签目标和宏未求解。
- Parser 59；JS/TS/PHP/C#/Kotlin/Rust/C++ extractor 为 19/106/41/42/23/48/30。旧索引必须重建。相关 2360 项 race 通过，新增生产函数语句覆盖率 80%–100%。

## 2026-10-29 Python 固定字典关键字展开

- 在既有 SourceBindingSyntax 增加 MappingExpansion 描述器，公共 pipeline 负责完整映射和字典内最后键覆盖；Python 注册语法提供静态字符串键解码，不新增解析入口或事实字段。实参 Name 取静态键，Position 保持 0，Expression 保留值的真实字节范围。
- 支持无前缀、无转义、无插值的单/双/三引号键及纯括号包装、空字典和固定序列混合展开。不同展开及显式关键字之间的重名保留为冲突；未知映射、动态键、推导式、嵌套未知展开或无法完整解码时整组保留 Expanded，不部分确认。
- 带前缀、转义、插值、拼接及空键仍为能力边界；没有以 Go 字符串解码器代替 Python 语义。复用现有 SourceArgumentSyntaxFact，因此无需增加 DTO、持久化字段或 Rule 分支。

## 2026-10-29 纯括号包装的显式返回值

- 复用 SourceBindingSyntax.TransparentValues 和唯一的 syntaxTransparentValue，在既有显式返回槽位提取处解开纯括号。不新增包或解析入口；source_binding_paths.go 负责语法路径投影，source_operation_bindings.go 保留编排职责。
- Returns 保留原始外层表达式，TransparentReturns 单独保存内部真实表达式及零基槽位，Expressions 保留两者。原有完整包装表达式和新增内部值都可精确选择；不修改源码，不通过文本去括号判断。直接替换 Returns 会使旧有合法选择失效，因此采用显式映射而非覆盖原事实。
- 返回槽位个数与顺序不变；元组、类型转换、二元组合仍是整体表达式，不能将其内部元素当成直接返回槽位。包装不能唯一解开时整组返回关系不确认，避免删掉一个槽位后发生错位。
- 已用 Python 注册语法复现旧行为，并覆盖 11 语言的直接、嵌套和组合值，以及 Python/Rust 单元素元组、Go 多返回及注释。

## 2026-10-29 Go 具名结果裸返回

- SourceOperationFact 增加 NamedReturns，保存真实结果声明及零基返回槽位，不把声明伪装成 return 行的表达式。共享 pipeline 仅调用可选语言 Provider，Go 实现在原 golang 包，复用既有词法绑定。
- 仅接纳最近函数的裸 return；覆盖分组声明、注释、空白结果槽位与嵌套函数。显式返回不重复生成具名事实；结果名被遮蔽时不确认绑定。
- 注册语法回归及深拷贝回归通过。Parser 契约为 56，Go extractor 为 64；旧索引要求重建。

## 2026-10-29 纯括号包装的返回接收

- 在既有 SourceBindingSyntax 增加 TransparentValues 描述器，只声明对应语法的纯括号节点；pipeline 沿唯一非注释子节点解开包装，保留真实内部调用的原文和字节范围。不修改 SourceOperationFact，不新增解析器、图模型或包。
- Go、Python、JavaScript、TypeScript、Java、C#、PHP、Kotlin、Rust、C、C++ 已接入。结果接收仍只接受直接调用，算术组合、转换及多子节点包装不能冒充内部调用的直接接收关系。
- 注册语法回归先复现缺陷，再覆盖直接调用、嵌套括号和组合表达式；Go 另覆盖括号内注释及类型转换。共享实现拒绝空包装、竞争子节点和 nil 输入。
- 本项只补直接结果接收，不宣称完成复杂解构、标签返回、引用参数或复杂尾返回。所有语言 extractor 修订递增，旧分析索引要求重建。

## 2026-10-29 逐语言调用槽位补齐（实施中）

- 沿已有语言 Handler → pipeline → SourceOperationFact → CodeIndex → Rule 链路扩展，不新增包、解析器或图遍历。语言语法声明仍只描述直接语法；调用约定由已有词法声明查询判定，不能用名字大小写猜类型。
- Go 补充独立 receiver 参数（类别 receiver、位置 0，不占普通形参序号），调用边保存 bound/explicit receiver 约定；Rule 根据调用点约定处理方法表达式的首个实际接收者，接收者本身也可绑定。未知约定仍拒绝确定绑定。
- Go `value...` 是传入可变参数切片的确定语法，与 Python 未知解包分开；只允许准确匹配 variadic 形参。声明赋值的 name/value 字段通过现有描述器覆盖，不增加语言特判。
- Python 补充实例、未绑定实例、类方法、静态方法及静态别名的接收者约定；自定义、叠加或遮蔽装饰器仍保留缺口。单次直接类声明沿既有词法 finish 规则标记为跨函数稳定绑定，多次或条件重绑定不能据此确认为类型。固定列表/元组解包由语言描述器声明后展开精确范围，未知、嵌套解包与推导式保持 Expanded；具名参数不消耗普通位置。
- JavaScript 接入直接实参、声明赋值和单返回接收关系。rest 参数的节点名与词法值流统一使用实际标识符，省略号单独由 Variadic/ParameterKind 表达。方法普通形参不占隐式 this 槽位；this 值传播、未知 spread 和解构投影仍不能当作确定绑定。
- TypeScript 复用 jsts 的直接槽位描述器；Java/C#/PHP/Kotlin/C/C++ 按各自真实语法声明字段和包装节点。声明式字段、唯一直系路径与显式参数包装由 pipeline 唯一实现；C/C++ 的字段数据分别归属各自语法，不复制提取算法。C# by-reference 参数和 PHP 未知解包保留不确定标记。
- PHP ParameterSourceName 保留 `$` 源码标识符，Name 仍用于规范化符号和具名绑定。Kotlin vararg modifier 的分类由签名 arity 和参数事实共用；vararg 后参数仅可具名绑定。
- Rust receiver 参数位置为 0，不占普通参数 arity；typed self 与 shorthand self 使用同一 AST token 判定。调用边保留 bound/explicit 约定，关联函数仍按普通参数处理。基础隐式返回只接纳可调用体末尾的声明式表达式种类，不将带分号语句、嵌套块或复杂控制流猜作返回。
- 正在补充真实跨层回归、持久化与契约修订，未将局部通过视为全语言完成。

## 2026-10-28 表达式出现位置与直接调用槽位

- 复用 `SourceOperationSpans`、注册语言 Handler 和原有 `parseSource`；`basetypes.SourceOperationFact` 保存原始字节、行列、最近函数边界及不同出现位置。评论不可选，字面量整体可选而内部文本不能冒充代码；重复文本保留不同范围。
- 槽位只描述显式语法关系，不建立另一套值流分析。首批 Go/Python 提取直接实参、具名参数、展开标记、直接赋值接收及 return 表达式；其他语法通过 `BindingsAvailable=false` 保留能力缺口。参数位置 1-based，返回槽位沿既有 0-based 契约。
- 注释不参与实参和返回编号；`CloneSourceOperationFact` 统一深拷贝，CodeIndex 和证据层复用。Go 形参节点补齐已有 `MetaVariadic` 标记，实际调用第三参数可关联第二个 variadic 形参；未知展开仍拒绝唯一绑定。跨层 fixture 位于 `vulndemo/others/ast-binding`；11 种真实语法已有操作回归，不能据此宣称各语言完整调用槽位支持。
- 定向回归及新增提取函数覆盖率检查通过；完整工作区门禁仍在执行，最终结果见根 TODO 实施记录。

## 2026-10-25 C++ nominal redeclaration signatures

The existing callable identity emitter now preserves simple pointer/reference returns and cv qualifiers, excluding override/final from identity. nominal_identity.go owns namespace class spellings and local declaration evidence. Aliases, using directives, conflicting nested/template/conditional names and unknown inherited scopes refuse equivalence. No production package or public API is added. Parser/C++/resolver revisions are 51/26/50. Final CountOne non-short workspace acceptance passes in 2122.69s: 425 packages, four-module vet/compile, frontend build, architecture/contracts and all coverage gates. C++ coverage is 1982/2186 (90.66788655%). See codeindex/TODO/[已实施]Cpp自定义类型声明定义关联实施方案.md.

## 2026-10-24 Anyhow generic call emission

Q2 fixes a source-call omission independently reproduced for turbofish method, associated-function and free-function syntax. Existing Rust query and handler files capture generic_function calls; rustCallFunction in call_bindings.go unwraps explicit type arguments before the existing classification, lexical selection, member receiver and dynamic checks. AST roots, source positions and argument arity remain authoritative. No production package or file is added, and no other language producer or resolver rule changes. Parser contract 47 and Rust extractor 44 require rebuilding old graphs; immediate-previous identities are rejected by dedicated tests. The frozen 34-site anyhow truth has 14 correct confirmations and 20 candidate sets containing the true target, with five extra candidates and no wrong or missing calls. This source-level, cfg-agnostic sample does not establish macro expansion, binary activity or dynamic trait semantics. Rust complete race passes in 4.218s. Final CountOne workspace acceptance exits zero with PASS in 1345.34s, including frontend build, four-module compile/test/vet, architecture/contracts and full language coverage. Passing test packages are 103/25/110/187 (425 total); Rust root coverage is 1857/2057 (90.27710258%). See codeindex/TODO/[已实施]Rust真实项目词法绑定评估记录.md.

## 2026-10-24 Dapper real-project evaluation

Dapper exposed three bounded C# defects. Interface inheritance now emits Extends to Interface without weakening the shared Implements contract. Constructors stamp the same exact declaration token used by method-body ownership, restoring previously omitted body calls, including same-line overloads and static constructors. C# argument counting is centralized in csharpArgumentArity: recovered argument subtrees with syntax errors cannot supply exact overload arity. All five call, return-type and dataflow counting consumers use this adapter; other languages are unchanged. Independent constant regressions cover these cases. Parser contract 46 and C# extractor 37 require rebuilding prior indexes; Java 34, resolver 47, lexical wire 8 and import semantics 9 remain unchanged.

The directed 35-site source-reviewed baseline has six correct confirmed targets, 26 candidate sets containing the true target, three unknowns and no wrong confirmed or missing calls. Two source files still report grammar diagnostics, so successful indexing is not full syntax completeness. C# complete race passes in 5.747s. Final CountOne workspace acceptance exits zero with PASS in 1435.38s, including frontend build, four-module compile/test/vet, architecture/contracts and full language coverage. Passing test packages are 103/25/110/187 (425 total); C# root coverage is 1721/1906 (90.29380902%). Evidence and remaining gaps are tracked in codeindex/TODO/[已实施]CSharp真实项目词法绑定评估记录.md.

## 2026-10-24 Real-project generic throws contract

The subsequent frozen workspace passes the complete CountOne gate in 1443.76s, exit zero, including all-module compile/test/vet and language coverage. Java and basetypes complete race pass in 4.457s and 1.844s. UTF-16 BOM-aware recount of both historical and current logs gives 103/25/110/187 passing test packages (425 total); the earlier 102/25/109/186 totals omitted three first lines, not failed packages.

Pinned Commons CLI 1.9.0 exposed a valid Converter<T, E extends Throwable> file rejected after its throws E endpoint selected the exact generic parameter. JLS 8.4.6 permits exception type variables. The shared throws contract now accepts GenericParam alongside Type and Interface, without allowing value endpoints. Independent interface and method generic tests verify complete declaration identity. Parser contract 45 and Java extractor 34 require old indexes to be rebuilt; resolver 47 and lexical wire 8 are unchanged. The earlier workspace acceptance below describes the previous frozen tree.

## 2026-10-24 Six-language workspace acceptance complete

The final go-test-workspace.ps1 -CountOne run exits zero with WORKSPACE_TEST_RESULT=PASS in 1401.50s. All four modules pass compilation, complete tests and vet; architecture, diagnostics, coverage contracts and the full language coverage gate pass. Parser has 102 passing test packages. Exact six-language root coverage is Java 1495/1641, C# 1715/1899, Rust 1850/2050, PHP 2144/2379, C 912/1008 and C++ 1755/1949, all above 90%. Related producer, adapter, race and dual-store lifecycle gates also pass. Parser contract 44 and lexical wire 8 are final; existing indexes require a rebuild. The completed six-language plan is renamed with the required implemented prefix and references are updated.

## 2026-10-24 Catalog receiver proof after full audit regression

Rust preserves the selected root token through nested call expressions. Result types come from exact source declarations or declared standard-library factory/method results after lexical selection, with explicit-argument arity checks. Command arg/args return metadata records their actual fluent result; unrelated packages, local shadows, missing arguments and undeclared method results remain unknown. The new expression adapter covers 17/18 statements (94.44%); complete Rust race passes at 90.2% root coverage, producer 95.2%, and vet passes. The cohesive root now has 28 production files.

C# namespace using remains an unknown ordinary receiver slot. Catalog attribution is a separate proof: a unique visible explicit namespace import and an exact catalog method, with local/generic/inherited/global-using and source homonym exclusions. The shared system.ResolveNamespaceReceiver owns this rule for both parser and resolver; no type declaration is invented. Index.BindingFacts exposes detached structural evidence while canonical lookup still owns visibility. Shared system and lexical race coverage are 90.3% and 97.9%; vet passes. Final identities advance to parser contract 44, resolver rule 47, C# extractor 36 and Rust extractor 43; lexical wire 8 and import semantics 9 are unchanged.

## 2026-10-24 Expanded workspace regression review

The expanded gate distinguishes PHP reserved constructs from ordinary function lookup. The shared system call classifier owns the bare, case-insensitive isset/empty rule; dynamic includes cannot shadow these constructs, while qualified, variable and receiver calls retain their existing uncertainty gates. Both resolver builtin passes reuse this rule and builtin target materialization preserves its canonical name. The PHP web fixture now proves nine builtin construct calls and thirteen unresolved include-dependent calls, rather than weakening its resolution budget. System package race coverage is 89.2%.

Java reflection requires proof that Class denotes the platform type: an inherited unknown value environment keeps Class.forName unresolved instead of inventing a type-lookup dynamic boundary. An isolated parser regression covers both plain and inherited cases. C++ unknown field targets preserve the lexical root separately from the unknown receiver type.

## 2026-10-23 Final emitter boundary review

C++ supplies native complete qualified names directly to NodeEmitter; the shared emitter preserves explicit C++ paths instead of reconstructing them with dot separators. C and PHP dynamic calls now provide metadata through EdgeSpec at construction, preserving the emitter's canonical defaults. PHP qualified-type endpoint projection belongs to symbol_endpoints.go; the binding fact adapter retains read-only type selection. This responsibility move raises the cohesive PHP root from 28 to 29 production files and does not introduce a numeric file cap or a second declaration selector.

## 2026-10-23 C++ lexical migration accepted

C++ owns an independent AST fact producer and ordinary-name hiding rules; C results are not reused. Type-only and elaborated-tag evidence remain explicit. Namespace aliases, scoped using, overload declaration sets and lambda captures feed shared immutable queries; dependent lookup without proof remains unknown. C++ extractor 22 and parser contract 43 invalidate pre-lexical C++ graphs; lexical wire 8 is unchanged. Exact token and structural call identities govern declarations, captures, arguments and results. Legacy type environments, nearest/name selectors and global using collections are removed.

Complete language tests pass in 7.630s with root coverage 90.046%, producer 90.494% and new adapters 92.607%; race and vet pass. Root 27 and producer five production files remain cohesive and below 400 lines each. Memory/SQLite full graph lifecycle, repeated resolution and reopen pass; expanded indexer passes in 347.144s. The final workspace gate remains pending.

## 2026-10-23 C lexical namespace migration accepted

C produces ordinary identifier, tag, label and member facts with precise declaration points and isolated prototype scopes. The lexical producer owns declaration selection; the language adapter retains type/declarator interpretation and indirect-call rules. Existing include evidence remains authoritative for header candidates. Unknown preprocessing cannot confirm source or builtin targets.

Lexical wire 8 adds independent tag, label and member categories; parser contract 42 and C extractor 5 invalidate previous C facts. Shared validation, codec and namespace isolation tests cover the new categories. No graph storage migration or legacy snapshot compatibility is introduced.

Complete race passed with root coverage 90.5%, producer 91.6% and migrated adapters 94.55%; vet and dependency/size checks passed. Exact name-token identities precede graph IDs and callable metadata; full syntax ranges retain ownership. Legacy nearest/name selectors and parameter fallbacks are removed. The root has 17 cohesive production files and the producer has three. See codeindex/TODO/[已实施]C词法绑定实施记录.md.

## 2026-10-23 PHP lexical namespace migration accepted

PHP adds independent function and constant namespaces. Wire 7 and parser contract 41 invalidate previous file facts; PHP extractor 36 and import semantics 9 cover namespace-aware declarations and categorized imports. Canonical PHP case handling remains in its language adapter. The producer and graph consumers use shared declaration selection instead of typeEnv and name-only flow/capture maps. Root coverage is 90.1%, producer coverage is 93.9%; complete race and vet passed. Exact callable IDs are canonicalized before graph metadata is emitted.

## 2026-10-23 Rust lexical namespace migration accepted

Rust introduces the explicit macro namespace alongside value and type lookups. Shared lexical wire 6 rejects wire 5; parser contract 40 invalidates graphs persisted under the previous shared format. Stable direct callable initializers carry a detached CallableDeclaration position, verified independently by consumers and resolver. Rust exact declaration/codec contracts justify its updated semantic snapshot; other language digests project only the wire version. Producer coverage is 95.2%, new consumers 91.05%, root 90.2%; complete tests, race and vet pass. The root keeps 27 cohesive graph projection files and lexical owns four producer files; no numeric package split is required.

## 2026-10-23 C# lexical consumers accepted

C# now projects declarations through the shared lexical query rather than typeEnv or duplicate local/parameter/alias selectors. The root expression adapter indexes syntax by exact token position; flow maps use declaration identities. Nested local functions and closures receive structural owners before call extraction and capture selected outer parameters. MemberOf and Captures accept named local functions, covered by parser contract revision 39.

The producer adds accessor environments, namespace-local type sharing without alias sharing, direct out declarations and simple successful declaration-pattern paths. Unsupported global/header/complex-pattern environments remain diagnostic unknown. Lambdas, anonymous methods and local functions are deferred environments. Exact same-line overload columns, return-call identities and ambiguous source containers have been repaired. Shared file-local callable promotion preserves unknown/uninitialized evidence. The eight-file lifecycle and separate global-using boundary fixture pass Memory/SQLite restoration and repeated-resolution checks. Final indexer package passes in 289.213s; focused race and vet pass. See codeindex/TODO/[已实施]CSharp词法绑定验收记录.md.

## 2026-10-23 C# lexical C2 foundation (historical stage)

The existing C# package structure is retained following the user's instruction to prioritize lexical work over file counts. The new languages/csharp/lexical package owns syntax-to-fact production only; the root calls Build and shared lexical.Prepare, and the existing pipeline persists the file snapshot. It depends on shared lexical validation/query/codec contracts and never imports the root. No second lookup or serializer is introduced.

Block-local occupancy starts at the declaration-space boundary, independently of initialization. Parameters are body-local, while method type parameters also occupy the signature environment. Out parameters remain uninitialized. Foreach evaluates the collection outside its target scope. Explicit aliases precede namespace-import uncertainty; file-scoped namespace aliases form an inner environment. Member overloads retain exact additional declaration identities. Inheritance and partial-member uncertainty sit behind own members. Local-function capture is deferred and conservative.

Direct assignments select their slots after declaration collection and initialize them only at assignment completion. Conditional, compound, predeclaration and cross-callable writes record unknown events; defining a closure never initializes its parent's local. Member writes do not initialize same-spelled locals.

This is an incomplete C2 implementation, not consumer migration or full C# acceptance. Unsupported pattern/deconstruction/switch/property/global-using and special header environments produce an incomplete snapshot with unknown queries. The old typeEnv and declaration scanners remain pending C3. C# extractor revision 35 invalidates files without facts; shared wire version 5 is unchanged. An independent test removes only the new file metadata and checks the original complete graph digest, so updating the full golden cannot hide unrelated graph changes.

## 2026-10-23 C# lexical C1 responsibility boundaries

C# lexical work starts with behavior-preserving package separation. ASP.NET, Minimal API, Azure HTTP triggers and EF Core now belong to languages/csharp/framework. The root supplies existing declaration-owner and container queries through callbacks; framework never imports the root. Visibility and closure emission belong to declarations, and the existing prunable AST walk belongs to syntax. The root production file count falls from 25 to 20. Existing extraction snapshot digests are unchanged. No lexical producer, resolver enablement or revision bump is included in this structural step. C1 remains in progress until semantic matrices, structural limits, per-package coverage and broader indexer checks are closed.

## 2026-10-23 Kotlin receiver-fixture grammar regression

The expanded indexer failures traced to MISSING _automatic_semicolon nodes at the end of compact class members. The existing lexical producer correctly rejects error-bearing trees and returns an incomplete snapshot; its conservative behavior is unchanged. The kotlin-member and receiver-flow Kotlin fixtures now terminate those members with a newline. A real-grammar regression reads the shared vulndemo fixtures and requires error-free syntax, a complete snapshot and nonempty bindings. Parser semantics and extractor revision remain unchanged. Resolver import-alias repairs and final verification are documented in codeindex/TODO/[已实施]Kotlin扩大回归修复验收记录.md.

## 2026-10-23 Kotlin lexical integration in progress

The producer and consumers are now connected, including aliases/generics, primary-constructor defaults and delegation lambdas, accessors, anonymous objects and separate property initialization boundaries. Receiver barriers retain unresolved inheritance/extensions/contextual receiver lambdas as unknown, including constructor/parameter defaults and nullable receiver function types. Contextual lambdas project visible outer locals ahead of that barrier using their real declaration identities; imports and package declarations cannot bypass an uncertain receiver. Lookup BoundaryKind reports which generic dynamic environment stopped lookup, allowing Kotlin package declarations to precede wildcard imports without bypassing receiver barriers. Mixed value/function occupancy remains unknown regardless of declaration order, and local classifiers retain their own name in the class environment. This remains syntax-based evidence, not overload applicability or a Kotlin compiler substitute.

Closure capture emission now consumes selected shared binding identities, including shadowed builtin names and explicit zero-parameter lambdas capturing an outer it. Removed parameter/local and builtin-name capture filters have no remaining production callers. The obsolete local-declaration receiver parser is also removed after verifying that all production callers use the selected binding's type and value evidence. File-level initializer calls are retained with a file owner; the existing graph contract allows calls from files but reserves instantiates for callable owners, so file constructor calls do not invent an instantiates edge. The current grammar emits some property accessors as siblings; extension receiver association follows that actual syntax with a dedicated regression.

Related complete race tests pass with Kotlin root 1880/2085, declarations 115/121, lexical adapter 294/312, syntax 36/36, shared query 297/304 and pipeline 356/442. Legacy four-language snapshot digests change only with lexical metadata; Kotlin's new callable/value-flow identities have independent semantic assertions before updating the golden digest. The first full-workspace run exposed stale digest expectations and is excluded from acceptance; the restarted run has passed parser tests/vet and is still running. Kotlin batch acceptance and the later language batches are not claimed complete.

Kotlin requires explicit declaration-order constraints even for delayed execution, multiple source identities for an overloaded name, and implicit names without invented source positions. Format 4 adds Ordered, AdditionalDeclarations and Implicit facts. A standalone failing capture test first demonstrated that delayed lookup selected a future ordered local instead of the visible outer declaration. The shared query remains language-independent. Additional identities are validated and detached at construction, lookup and file-binding boundaries; implicit declarations require an unknown source position and cannot carry source overload identities. Codec, mutation and malformed-fact tests accompany the contract. The parser contract revision becomes 36. These shared prerequisites do not yet enable Kotlin in the resolver.

The Kotlin package split gives syntax the grammar navigation and declaration-name authority (Child, ContainerName, ObjectName, IsCompanionObject and EnclosingType), declarations the existing annotation/property/relation/visibility graph emission, and lexical the name-environment snapshot adapter. Dependencies run from the root to both adapters, and from adapters to syntax; syntax depends only on tsitter and standard packages. Existing root entry points may delegate during migration, but cannot retain independent scope or grammar rules. This avoids copying navigation and companion identity logic into the new adapters while reducing the oversized root package.

The Kotlin root now has twenty production files after four declaration responsibilities move to declarations. A real syntax test exposed companion classification based on arbitrary object text; a string literal containing companion object incorrectly changed an ordinary object's owner. Classification now uses direct grammar tokens, with an independent graph-owner regression. Syntax unit coverage is 100%. Kotlin snapshots are prepared in ExtractNodes. Constructor structure/value-flow consumers use the same query, and bare structural calls now use the same function identity as value flow. Receiver and unqualified-field consumers are migrating to selected lexical declarations; value-flow assignments and branch joins remain separate evidence and compare query-selected declaration positions. Old control/local scope walkers and branch-wide shadow classification are removed.

Several old receiver fixtures used Kotlin syntax that this grammar recovers with a missing automatic semicolon. Explicit semicolons preserve source lines and the semantic oracle while enabling complete-fact assertions; recovered input must remain unknown rather than fall back to the removed AST scope rules. The old branch-shadow-after-write oracle was conservatively unknown: independent binding-position tests show that the preceding write selects the outer slot, and both reachable paths assign B. Its new B expectation is paired with shadow-before-write and both-branches-local-write counterexamples. This is a precision improvement from the shared binding authority, not a relaxed assertion.

## 2026-10-23 Lexical boundary acceptance

The boundary batch passes its final full workspace run in 1204.47 seconds: 411 tested packages, all module builds/tests/vet, frontend and architecture/diagnostic contracts, and twelve exact language coverage gates. Related lexical race packages exceed 90%; standalone calltarget race coverage is 3058/3822. The earlier interrupted run is not acceptance evidence. Kotlin starts as the next independently accepted batch; other languages remain pending.

## 2026-10-23 Lexical boundary strengthening

The user authorized sequential batches for all remaining languages: strengthen Go/Python/JS/TS and calltarget unit tests first, then Kotlin, Java, C#, Rust, PHP, C and C++, with independent acceptance. The first batch reproduces missed parenthesized/rest assignment targets and default-RHS false writes through all JS/TS grammar entries. patternTargets is the single target-shape authority shared by binding classification and global-member writes; erased TypeScript wrappers are verified against actual grammar nodes. Python keyword match labels also incorrectly occupied variable slots; patternNames now selects only the captured value, preserving qualified value patterns. Explicit declaration-position, delayed-state and diagnostics assertions exposed this issue beyond the previous completeness-only oracle. No root production file is added. Extractor revisions become Python 50, JavaScript 14 and TypeScript 101. Final batch acceptance is pending; existing acceptance records describe earlier revisions.

## 2026-10-23 Lexical review repairs

The review found ambient writes, computed method names, instance field timing, and Python directive name-role errors. Preserve all existing uncommitted changes. Extend basetypes with format-3 ambient write facts; the pure lexical query applies them only after source slot lookup is exhausted. JS/TS share name-write and class-element adapters in langutils/jsts; Python uses a narrow name-role adapter beside existing binding classification. No language root gains another production file. Existing consumers retain the single LexicalQuery API. Class cross-phase writes use conservative activation evidence rather than treating physical source order as execution order. Re-run the complete workspace only after all repairs are connected; no commit is implied.

Computed names are walked outside the narrowed parameter scope. CallableOwnsEvaluation also fixes graph ownership: computed method captures and parameter-default calls must survive extraction, and TypeScript top-level calls belong to the file. Class internal self bindings are immutable and become initialized for element initializers/methods; this intentionally changes the prior class-expression oracle from unknown to bound/type while preserving computed-name TDZ. Script globalThis writes share bindingWrite with var/function slots, whereas lexical and module slots remain independent. NameWrites carry ambient effects separately, including dynamic property wildcards. The later builtin catalog entry point respects non-absent lexical evidence so unknown ambient effects cannot be promoted back to intrinsic calls.

Python classification and directive validation share the existing-domain outerWalrus traversal in patterns.go. The callers apply different actions to the same assignment targets; nested-definition boundaries are maintained once. Final acceptance is rerun after this structure review.

Parser contract 35, lexical format 3, Go 58, Python 49, JavaScript 13 and TypeScript 100 invalidate affected caches; import semantics 8 reflect changed CommonJS require facts. Final related race tests pass with exact coverage: shared lexical 281/296, JSTS 472/493, Python lexical 396/420; all four language packages exceed 90%. Final workspace acceptance passes with exit code 0 in 1214.47 seconds: 411 tested packages, all four module compilation/tests/vet, frontend build, architecture and script contracts, and all 12 language coverage gates. See codeindex/TODO/[已实施]Python与JSTS词法缺陷修复验收记录.md for commands, failed-round diagnoses and exact metrics. Related plans are archived; no commit was made.

## 2026-10-23 Python and JS/TS lexical migration

The user requested Python and JS/TS as one implementation batch, followed by full workspace acceptance only after all three are connected. Existing uncommitted Go, Kotlin, and builtin fixes remain the baseline. No commit is implied.

Shared lexical facts gain explicit lookup parents, named redirects, evaluation regions, and binding state events. Syntax containment remains separate from name lookup, and delayed callable execution cannot infer outer initialization from source order. The pure query/codec stays in modelutils/lexical. Python syntax adapts in languages/python/lexical; JS and TS share the existing langutils/jsts capability package. Language roots only compose these capabilities. Import identities remain authoritative in ImportBindingFact; snapshots select declarations rather than replicate import paths. Conditional joins and dynamic execution retain unknown states instead of inventing runtime values. Tests are added during implementation; execution starts after all three adapters and resolver integration are complete.

Python now preclassifies whole code blocks, applies global/nonlocal redirects, skips class dictionaries for method/free-variable lookup, and records assignment/deletion/exception cleanup plus conservative branch joins. Comprehension first iterables use an explicit outer lookup parent; walrus targets belong to the enclosing code block and remain unknown after possibly empty iterations. Module/default-expression calls now have file ownership. Proven route decorator registration calls are removed by exact occurrence, preserving nested calls.

JS/TS share parameter/body environments, destructuring, lexical TDZ, var/function hoisting, strict/module/sloppy modes, erased TS declarations, and eval/with uncertainty. Captured writes persist DeferredWrite independently of initialization, preserving TDZ and avoiding invented closure execution order. Type consumers select the same declaration, then retain their existing mutation/alias analysis. CommonJS import classification uses existing parser import facts: JavaScript emits these facts, while TypeScript require expressions without import facts remain value bindings.

Lexical format is 2; parser contract 34, Go 57, Python 48, JavaScript 12 and TypeScript 99. Import semantics advance to 7: JavaScript now publishes CommonJS facts only after proving that require is unbound in the lexical environment. TypeScript retains type-import facts but excludes them from runtime import selection, including implicit runtime names. Related complete parser/race tests pass; final percentages and workspace evidence are recorded in codeindex/TODO/[已实施]Python与JSTS词法作用域实施验收记录.md.

Final workspace acceptance passes with exit code 0 in 1317.58 seconds: frontend build, all four module compilation/tests/vet, architecture checks, coverage/diagnostic contract tests, and all 12 language coverage gates. All 411 tested packages pass, including 90 parser packages. Final Python/JavaScript/TypeScript coverage is 90.04417261%/90.10445300%/90.07186585%; the final core short race run passes 284 tests/subtests with no skips. No commit was made.

## 2026-10-23 Lexical snapshot contract and Go scope binding

This batch introduces parser-owned lexical snapshots and a shared pure-fact query index in modelutils/lexical. A separate languages/golang/lexical adapter uses go/ast without importing or type-checking dependencies. It records parameters, named results, declarations, implicit control/clause scopes, closure parents, and declaration-end visibility. Explicit type text remains separate from binding selection. Parse errors publish an incomplete root snapshot rather than fabricated recovered ranges; existing complete declarations from Tree-sitter remain available.

ExtractionResult owns transient facts and a derived read-only index. The pipeline validates and encodes the facts into an immutable JSON string on the existing file node. This avoids sharing mutable typed objects through CloneMeta and reuses node persistence, graph cloning, projection, and incremental publication. Scope IDs inside the snapshot are file-local integers and do not alter analysis ScopeID or canonical node identity. Imports reuse the existing alias map; unknown/default-unclassified and dot imports conservatively prevent proof of absence.

Go builtin shadowing, import alias visibility, deferred receiver type selection, and argument declaration selection consume the shared lookup. The old declaration-order and import-shadow AST rules are removed. Type-specific syntax inference remains in the existing language implementation. ProcessClosures moves to the existing handler_stages.go so handler.go stays within the language file limit without adding a production file to the oversized language root package.

The Go deterministic extraction digest changes because file metadata now contains lexical facts. Parser contract advances to 33, resolver rules to 35, and Go extractor to 56. Python and JS/TS extraction is unchanged in this batch. New reusable fixtures live in vulndemo/others/builtin-binding/go-lexical and go-lexical-package. Parameter values become visible in the body rather than array expressions in the signature. Generic receiver type parameters occupy names in the method signature and body, including pointer and multiple-argument receivers.

Complete non-short parser tests pass. Related complete race tests pass with shared lexical queries at 98.1%, the Go lexical adapter at 95.5%, Go at 90.0%, and pipeline at 80.5% statement coverage. Related vet passes. The CodeIndex Go first-batch acceptance record contains persistence, edited-incremental, and short-mode race evidence; the final four-module workspace gate remains part of the later cross-language closure batch.

## 2026-10-23 Cross-language builtin binding regression

Go function and method arity now counts every name in grouped parameter declarations. Unnamed and variadic inputs remain supported; nested function signatures do not contribute their own parameters or variadic markers. The shared arity package owns this rule. Kotlin function and method deduplication includes declaration line and column so same-name overloads, including same-line declarations, retain distinct canonical identities.

Parser contract advances to 32, Go extractor to 55 and Kotlin extractor to 17 in CodeIndex. Reusable multi-file fixtures live only in vulndemo/others/builtin-binding; isolated signature tests use inline source. Targeted complete parser tests pass with Go 90.0%, Kotlin 90.2% and shared arity 88.8% statement coverage.

Final workspace acceptance passes all 408 test packages and vet on four modules. All 12 parser-package coverage gates reach 90%; the modified Go/Kotlin/arity packages also pass complete race tests. CodeIndex's cross-language builtin binding acceptance record contains the full/edited-incremental backend comparisons and final logs.

## 2026-10-22 Full acceptance snapshot correction

Full workspace acceptance found a stale Kotlin pipeline snapshot after the earlier actual-call-arity fix. The println(value) call now retains exact arity 1 in both the target ID and edge ArgCount. Removing only those two serialized fields reproduces the previous expected digest exactly; all other nodes and edge facts are unchanged. Updated the expected digest while retaining repeated extraction equality checks. No production behavior or analysis revision changed.

## 2026-10-22 Builtin shadowing follow-up

The shared builtin call decision now consumes the resolver-owned `builtin_shadowed` lexical fact as well as import shadowing and candidate evidence. The fact has one named basetypes key; the catalog layer still has no graph dependency. Go package declarations continue to hide predeclared functions when argument compatibility fails, and callable parameters prevent catalog fallback. Other languages retain their overload and receiver rules. The resolver contract advances to 33; parser contract remains 31 because parser extraction does not emit the new resolver fact.

Full related parser package tests and vet pass. The system package has 88.0% statement coverage, including a regression for the new fact. See CodeIndex's builtin follow-up acceptance record for end-to-end evidence and environment diagnostics.

## 2026-10-22 Kotlin builtin arity correction

Ordinary Kotlin call targets now retain actual argument counts from the call AST instead of reusing a declaration's parameter signature. Trailing lambdas count as arguments; spread arguments retain unknown arity. The builtin catalog reuses SymbolSpec.Arity, preserves it in its fingerprint and checks it through system.ResolveBuiltinCall. Catalog version advances to 3. Parser-owned builtin nodes use the catalog's declared range so same-file valid calls do not accidentally authorize an incompatible zero-argument call. The run function's one-block signature is catalog data, with no Kotlin/name-specific resolver branch.

Full related parser package tests pass (Kotlin coverage 90.2%); positive/negative call-shape and catalog immutability tests were added. CodeIndex integration tests verify private visibility, actual counts and complete scoped targets; the original candidate-gap baseline passes unchanged. Current parser contract revision is 31 and resolver revision is 32. Final supplementary validation is recorded in CodeIndex implementation notes.

## 2026-10-22 Producer classification boundary acceptance (historical stage)

All 224 language/shared/MyBatis ownership sites were audited by producer responsibility. Generic TypeScript WebSocket method calls and tRPC consumer hooks reference endpoints and no longer inherit caller ownership. tRPC consumer role is retained in the event so route projection does not invent provider edges. Explicit NestJS gateways, FastAPI WebSocket routes, Go server upgrades, tRPC provider procedures and task definitions retain ownership. Generic WebSocket provider-symbol inference is restricted in CodeIndex synthesis to avoid reintroducing local ownership after extraction.

Negative resource tests now exercise seven ModuleClass inputs for environment keys, all six messaging-topic producers, Go SQL tables/columns, Python WebSocket clients, TypeScript WebSocket references and tRPC client hooks. Positive tests retain provider/task classification. The existing registry-complete declaration matrix still covers all 12 registered extractors. Targeted parser, resolver and synthesis regressions, including race checks, pass. Current parser contract revision is 30; full workspace acceptance is recorded in CodeIndex implementation notes.

Final acceptance: full non-short parser tests and vet pass. All 12 language-package coverage gates exceed 90%; the minimum is Go at 90.0496%. All workspace modules pass vet; two pre-existing CodeIndex failures reproduce in untouched baseline worktrees and are recorded in CodeIndex implementation notes.

## 2026-10-22 WebSocket reference ownership follow-up (historical stage)

Generic Python WebSocket calls include client connection APIs and do not prove ownership of the endpoint. Their event nodes retain Unknown; FastAPI decorators and Django Channels route declarations keep producer-owned classification. Regression tests cover both client names and a FastAPI server definition under Unknown, local, and dependency contexts. Parser contract revision advances to 29.

## 2026-10-22 Explicit source production ownership

- Full producer adoption: all 12 registered extractors (C, C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, TypeScript and MyBatis) now state ownership at their node construction sites, including ordinary declarations, packages, parameters, locals, closures, flags, tasks, WebSocket definitions, tracing events and shared declaration/framework/React Native producers. Dependency injection events inherit ownership only for provider registrations, using existing contract-role constants.
- ApplyCurrentModuleOwnership is the single defaulting rule shared by NodeEmitter.Node and PrepareFileNode. MyBatis fragments, result maps and statements now use NodeEmitter.Node. Ownership is not inferred from DeclarationOrigin or node kinds. Explicit resource references are kept separate, including configuration reads, pubsub topics, database tables/columns and annotation references; catalog-backed external symbols retain their existing classifications.
- Phase 1's node-kind whitelist and ClassifySourceNodes fallback were removed. Unknown or absent module context stays unknown even for valid declarations. Tests run all 12 extractors directly under all seven module classes and check every produced source node plus the full sorted node identity set, so indexer defaulting cannot hide parser omissions. The test matrix is compared with Registry.SupportedLanguages to fail if a registered extractor is missing. A construction-boundary test requires explicit ownership at all 224 language/direct NodeSpec literals and rejects direct persisted Node construction.
- Final verification: all 87 parser test packages and 22 related CodeIndex test packages passed in non-short mode, with separate final registry/resource/identity tests, race checks, and parser/codeindex vet passing. ApplyCurrentModuleOwnership has 100% function coverage. Semantic and mgsast production packages compile. No production file or package was added in this completion; existing language-package file-count excesses are unchanged, and all modified parser files remain within 400 lines.

- ModuleContext.ModuleClass carries caller-proven source module ownership. NodeSpec.OwnedByCurrentModule explicitly identifies locally defined objects; the existing Node constructor applies ownership only for these objects. SourceNode was removed. Existing explicit classifications win, and missing context stays unknown. DeclarationOrigin is not reused: source location/provenance does not establish ownership of referenced resources.
- Route and router-composition producers in Go, C#, Java, Kotlin, PHP, Python, Rust, TypeScript and JavaScript use the same construction rule; Go log event producers also opt in. Referenced tables, environment variables and external endpoints do not inherit the caller's module. No event-subtype whitelist or framework/path inference is used.
- Verification: the complete parser suite passed all 87 test packages, followed by ownership/resource tests and real extraction tests for all 12 registered extractors. Configuration-read tests cover C#, Go, Java, Python, Rust and TypeScript; a pubsub resource test prevents treating a topic as a local definition. Ownership is construction input only, not a second persisted classification field. Cross-file binding remains in CodeIndex; Phase 1 no longer defaults parser declaration classes.
- Contract binding status values live together with their metadata keys in basetypes/const_meta_contract.go; route-resolution and contract-to-source binding remain separate domains.
- Node location normalization does not infer missing source paths from external module ownership. Source declarations can retain a real physical path with unknown line information; synthetic/external endpoints without source lines still clear borrowed locations.

## 2026-09-15 candidate evidence classification

- `basetypes.HasCandidateEvidence` centralizes persisted candidate detection from structured evidence or a positive candidate count.
- Candidate evidence remains orthogonal to endpoint resolution; callers must still classify resolved state from the canonical target ID.

## 2026-09-10 lightweight declared type contract

- Declaration type edges now reject function-kind targets at parser-owned materialization boundaries; JavaScript no longer emits declaration-level `Any` edges for missing annotations, while PHP and the C fallback use type endpoints.
- Added the language-neutral `DeclaredTypeRef` contract with outer shape, annotation state, existing `TypeEvidence`, resolution classification, modifiers, and a decision reason. The validator rejects composite/member collapse, inferred or fallback declaration edges, and inconsistent resolved targets.
- `languages/langutils.EmitDeclaredTypeEdge` is the single shared declaration-edge construction entry point. Language adapters remain responsible for AST shape and import/scope resolution; the shared layer only validates and emits canonical metadata.
- Single modifiers remain scalar metadata to preserve the existing lightweight graph shape; multiple modifiers use a deduplicated string slice.
- Go, Python, PHP, TypeScript, C/C++, Rust, Java, C#, and Kotlin signature paths now use the shared emitter. Anonymous containers/unions/function types are retained as raw declarations without misleading member-type edges, and every emitted return edge carries a slot position.
- Constructor-derived JavaScript and TypeScript local types use `type_candidate`, with inferred evidence, instead of declaration-level `typed_as`. Same-file method resolution now consumes the lexical constructor type directly so this separation does not reduce call/return resolution.
- Evidence level and concrete producer are persisted separately as `type_evidence` and `type_evidence_source`; this preserves AST-over-doc-over-inference-over-fallback ordering without upgrading unresolved targets.

## 2026-09-07 Go parameter type edges

- Go parameter `typed_as` edges target the underlying named type directly; pointer depth and the original declaration are retained as edge/node metadata.
- Imported types use their full import path (for example `net/http.Request`) so external nodes have stable package-qualified identities.
- Unnamed composite declarations such as slices and maps keep their raw declaration metadata but do not create pseudo `pointer`/`slice` type nodes or `composes` edges.
- `composes` remains reserved for semantic struct embedding and interface composition.

## Python receiver evidence capability (2026-09-07)

- Python declares receiver-evidence capability because its AST call extraction already emits typed receiver evidence; the declaration now matches the existing output contract.
- Shared candidate evidence constants distinguish method-name/arity matching from compatible argument-type evidence. The unused standard-library function name-only lookup was removed so catalog consumers require package identity for confirmation.
- Standard-library name lookup is split into exact confirmation and deterministic discovery APIs; discovery returns dedicated `FunctionCandidate` or `MethodCandidate` types that cannot be consumed as exact lookup results accidentally.
- Third-party receiver discovery follows the same dedicated `MethodCandidate` boundary; exact package/receiver lookup remains a separate API.

## 2026-09-01 unified topic contract facts

- Pub/sub event nodes now carry only shared topic identity; publish/subscribe roles and original methods live on `EdgeEmits`/`EdgeListensOn` facts so one topic can retain multiple producers and consumers without node metadata conflicts.
- Topic matching keys use normalized transport, optional namespace, and topic name. API method names, source locations, and provider/consumer roles no longer split one logical topic contract.
- Removed the unused `KindTopic`, `EdgeProducesTopic`, and `EdgeConsumesTopic` model. Contract synthesis uses `KindContract` with generic `EdgeProvides`/`EdgeConsumes` bindings.

## 2026-09-01 relation layer dimension

- Added query-only `RelationLayer` to distinguish fact edges from contract-binding edges without changing `EdgeKind` or `RelationFamily`.
- `EdgeProvides`/`EdgeConsumes`/`EdgeMatches` are contract-layer; `EdgeEmits`/`EdgeListensOn` and other atomic edges remain fact-layer.

## 2026-08-28 parser lifecycle and Registry contracts

- Registry registration is synchronized, rejects duplicate languages and mapping conflicts, and exposes `Replace` for explicit replacement. `Close` is idempotent and clears lookup state before releasing extractors.
- Tree-sitter parsers serialize native parser operations; ParseTree owns a copy of source bytes and exposes `WithTree` for bounded native-tree access.

## 2026-08-28 parser boundary review

- `pipeline` keeps the `graphrelations` calls because they only normalize parser-emitted metadata and derive same-file route `Provides` facts; they do not resolve cross-file or workspace targets.
- `basetypes` syntax facts intentionally expose Tree-sitter nodes to language handlers, so removing its `tsitter` dependency would require changing the shared handler API. This remains a tracked architectural refactor rather than an implicit compatibility shim.

## 2026-08-28 contract and coverage verification

- MyBatis is tested as a direct extractor capability because it does not implement the Tree-sitter pipeline stage interface.
- Coverage work prioritizes modified public lifecycle APIs and keeps full fixture tests as release gates; broad historical language branches remain separate from lifecycle correctness.

## 2026-08-28 compliance checks and boundary guard

- Added `check_spec.ps1` for repeatable checks of parser type literals, direct string edge targets, test-machine paths, the documented `basetypes -> tsitter` exception, and optional file/package size limits.
- Kept the `basetypes -> tsitter` dependency limited to syntax-fact construction and handler-context adapters; removing it still requires a shared syntax-node API redesign.
- Added one-contract tests for every Tree-sitter grammar wrapper so wrapper packages no longer have an untested public `GetLanguage` function.

## 2026-08-28 production file-size refactor

- Split the oversized production files in `basetypes`, `pipeline`, MyBatis, C, Go, SQL utilities, Kotlin, and Rust by responsibility; every non-test Go file is now at or below 400 lines.
- Package-level file-count limits remain a separate migration because `basetypes` and language packages share unexported same-package contracts. The migration must preserve those contracts through explicit subpackage APIs and is not hidden behind a generic helper package.

## 2026-08-27 candidate decision status

- Added the canonical `candidate_status` metadata key with `active`, `conflict`, `truncated`, and `unresolved` values. Candidate status participates in semantic metadata merging so parser and codeindex preserve the same call-target decision state.

## 2026-08-24 receiver type propagation

- Java receiver metadata already covered explicit locals and constructor inference. Kotlin call edges now additionally scan the enclosing function in source order for explicit local types, constructor initializers, and simple assignments. Unknown factory return types remain unresolved rather than being guessed.

## 2026-08-21 standard-library symbol metadata

- Standard-library package classification remains in `langmeta/stdlib.IsStdLib`.
- Exact standard-library functions, factory return types, and receiver methods are queried through `langmeta/stdlib.LookupFunction`, `LookupFactoryReturn`, and `LookupReceiverMethod`.

PHP typed receiver calls now also use class types declared on function
parameters. Their `EdgeTypedAs` targets use `KindType`, and the resulting call
edges remain unresolved until codeindex confirms the cross-file class method.
- Generic SQL-driver method names remain parser semantic rules and are not treated as standard-library API identity.
- Go selector call edges now preserve a simple local receiver name in `MetaReceiver`; imported package qualifiers continue to use import metadata only. This lets resolver factory binding distinguish `db.QueryContext` from another return value on the same line.
- Go import aliases are pre-collected before query-match emission, so package-qualified calls do not depend on traversal order and cannot intermittently degrade into method targets.

## 2026-08-23 independent external API catalog

- Third-party API metadata is kept in `langmeta/externalapi`, separate from `langmeta/stdlib` and `langmeta/thirdparty`.
- Entries use exact language, package path, symbol name, receiver type, and argument ranges; similar package paths never match.
- The catalog currently covers representative Go factories/receiver methods and Python/JavaScript/TypeScript package functions used for resolver enrichment.
- `CatalogFingerprint` hashes only the external catalog contents, and codeindex analysis contracts persist that fingerprint directly rather than deriving it from the standard-library fingerprint.
- An uncatalogued dependency remains a possible structured edge; catalog misses are not rejection evidence.

## 2026-08-26 Origin-only router and import evidence

- Replaced `RouterFact.Confidence` with `Origin`; parser route facts now emit AST-resolved, AST-inferred-fallback, or speculative origins and persist them through router metadata.
- Replaced structured import-binding `Confidence` and `binding_confidence` metadata with `Origin` and `binding_origin`. Exact parser bindings use `OriginASTResolved`; heuristic bindings use `OriginASTInferredFallback`.
- JavaScript/TypeScript dynamic calls on directly imported receivers now reuse the canonical `ImportBindingFact` to preserve `PkgName`, `ImportType`, and existing import edge metadata on the unresolved target. A shared unique-local-name lookup replaces language-local duplicate scans. `BindingOrdinal` was not added to dynamic metadata because it is only unique within one import position and is assigned after call processing; the existing file path plus dynamic receiver is the compact binding lookup key.
## 2026-08-27 structured resolution classification

- Added compact structured classifications for module ownership, target relation, resolution state and evidence, external call boundaries, and declaration origin. All producers and consumers now write these fields directly; the temporary legacy Source projection has been removed.

## 2026-08-27 PHP property receiver types

- PHP property receiver evidence is class-scoped and prioritized as native or promoted declarations, typed constructor assignments, then PHPDoc `@var` declarations. Nullable single types normalize to one class name; union, intersection, and conflicting same-priority types remain untyped.
- Property fields now carry the normalized `field_type` and `typed_as` facts, including constructor-promoted and typed-assignment properties. Explicit non-`$this` member receivers are preserved so downstream resolution cannot treat an unknown property call as an implicit current-class call.
- PHP interface methods are emitted as normal method nodes with `member_of` edges, allowing typed interface property calls to retain the interface declaration as their exact target.

## 2026-08-27：结构化解析分类完全迁移

- 删除 `Node.Source`、`Edge.Source`、旧 Source 常量与兼容辅助函数。
- Parser 统一产出 `ModuleClass`、`ResolutionState`、`DeclarationOrigin`、`TargetRelation`、`ResolutionEvidence` 和 `CallBoundaryKind`；导入语义直接写入 `ImportBindingFact`，不再经过 Import Node、导入边或临时 metadata。
- 11 种语言解析器及动态调用、数据流事实、快照基线已迁移；全量测试 2488 项通过，`go vet ./...` 通过。

## 2026-08-27：TypeScript 构造参数属性调用

- 构造参数属性的 `member_of` 边改为复用已发射的 canonical 类型节点，避免使用参数行号重建不存在的类型 ID。
- `this.field.method()` 通过调用者类型和字段 `field_type` 形成 typed receiver 证据；该规则适用于普通属性和构造参数属性，不依赖特定业务类名。

## 2026-08-27: Extraction quality and speculative-origin normalization

- Added stage and file quality summaries at the pipeline boundary and preserved them through crashpool results.
- Full value-flow budget exhaustion is reported as partial and truncated instead of being inferred from edge counts.
- Speculative edge state is represented only by `OriginSpeculative`; the removed `MetaSpeculative` compatibility marker is no longer accepted.
- Origin remains the single evidence-source field, while OriginScore is derived for display and ordering only.
- Fixed Kotlin interface methods so `member_of` targets the canonical interface node instead of a non-existent type node, with a focused regression assertion.

## 2026-08-27: 统一运行时日志

- `crashpool.Config.Logger` 已统一为标准库 `*slog.Logger`；parser 业务代码不依赖 `slogs` 或 zap 日志 API。

## 2026-08-27: Origin contract constants

- `KnownOrigins` and `IsKnownOrigin` expose the complete evidence-origin vocabulary from its authoritative parser definition.
- The returned list follows confidence order and is recreated per call so callers cannot mutate shared contract state.
- `IsKnownOrigin` uses a switch over the authoritative constants and performs no per-call slice allocation.

## 2026-08-30: Go unresolved callsite identity

- Unresolved non-import selector calls retain file, line, column, scope, and language on their endpoint node, so query-time virtual anchors remain tied to the originating callsite.

## 2026-09-01: references 渐进具体化

- Go 显式变量、常量和命名结构体字段发射 `typed_as`；纯类型使用和嵌入字段保留 `references`/`composes`，并补充类型上下文。
- 模板组件关系复用 `renders_child`，函数值关系保留 callback 引用上下文；MyBatis 映射关系继续通过 `Via` 区分。
- 删除无调用的模板组件扫描函数；保留被测试复用的组件名称规范化函数，JavaScript/TypeScript JSX 关系仍由各自语言处理器直接发射。

## 2026-09-01: 统一关系描述目录

- `EdgeKind` 是持久化关系的唯一原子键；`RelationDescriptor` 统一提供 family 与 layer，删除独立的 family/layer 映射源。
- `emits` 与 `listens_on` 归入 `event/fact`，`provides`、`consumes` 与 `matches` 归入 `contract/contract`；`tests` 与 `covered_by` 归入 `analysis/fact`。
- 本次为开发阶段 breaking change，不保留旧分类函数或双写字段。

## 2026-09-02: 解析状态展示名称

- 在 `basetypes` 集中定义解析状态的规范展示名称，并由 `ResolutionStateName` 统一转换，供 WebUI 统计等跨模块消费者复用。

## 2026-09-03: Parser-owned callable namespace classification

- `langmeta/builtin` owns language-provided symbols; platform and standard-library callables are owned by `langmeta/stdlib`.
- `langmeta/stdlib` now owns standard-library package/API metadata with real package paths and per-language Go data files.
- `langutils` only coordinates endpoint recognition and materialization. Its remaining unqualified standard-function list is intentionally limited to true global functions; receiver method names require receiver/package evidence.

## 2026-09-11: Built-in and standard-library authority cleanup

- Built-in identity uses one `(language, name, kind)` catalog. Multi-kind names such as Python `str` no longer require synthetic `_type` aliases or a parallel `type_names` list.
- Built-in catalog version and effective-content fingerprint participate in the code-index analysis contract.
- Go `net/url.Values.Get` and `time.UTC` parser-owned nodes are now sourced from `langmeta/stdlib`; local standard-library symbol descriptors were removed.
- `langmeta/stdlib` owns package, receiver, and global/prelude/runtime metadata. The parser-owned unqualified function table was removed.
- Standard-library globals now declare `global`, `prelude`, `imported`, `qualified`, or `runtime` visibility. Parser-owned resolution requires matching import/qualifier/runtime evidence and records a deterministic canonical catalog identity.
- Ambiguous built-in lookup and implicit-kind node factories were removed. Multi-kind names require `LookupKind`; context-free callers may use `LookupUnique` only when exactly one kind exists.
- Standard-library catalog identities now populate `ToNode.QualName` and persisted synthetic `Node.QualName`; `Name` remains the source-level short name and `PkgName` remains the owning package.
- Runtime globals require an explicit `ParserContext.Module.RuntimeEnvironment`. Browser and Node are distinct evidence values; the parser does not infer them from `package.json`.
- Unqualified receiver-like names such as `trim`, `map`, and `get` remain unresolved without receiver evidence; E2E tests preserve that handoff contract.
- Dynamic-language fallback types remain explicit catalog entries (`any` for Python/JavaScript/TypeScript); compiled languages do not receive an implicit `any` fallback.

## 2026-09-04: Entrypoint syntax facts

- Python records `script_entrypoint=true` on the file node only when the AST contains the explicit `__name__ == "__main__"` guard. A function merely named `main` is not a script-entry fact.
- C# records `top_level_statements=true` when the grammar contains `global_statement`. `Program.cs` is not treated as executable by filename alone.
- These are parser-owned syntax facts; entrypoint classification remains a downstream query concern and does not emit duplicate entry edges.
- The 11 local code extractors now share one end-to-end extraction matrix covering callable shape, arity, C#/Java static facts, and parser stability.

## 2026-09-04: NodeEmitter migration completion

- Parser language extractors and shared language helpers now emit graph nodes and edges through the existing `NodeEmitter`; legacy DI entrypoints that accepted a result and parser context were changed to require an emitter directly, with no compatibility wrapper retained.
- `semantic` and `codeindex` remain graph post-processing modules and intentionally do not depend on `NodeEmitter` or the tree-sitter-backed parser layer.
- `PrepareNode` and `PrepareEdge` were removed completely. `NodeEmitter.Node` and `NodeEmitter.Edge` now own construction-time defaults, parser context, canonical endpoint normalization, argument metadata normalization, and import classification cleanup.
- Known metadata, vias, source-file overrides, and import classifications are passed through `NodeSpec`/`EdgeSpec`; only dynamic inference enrichment mutates an already-created edge.

## 2026-09-03: Third-party catalog boundary and shared loader

- Restored `langmeta/externalapi` as an independent Go package and YAML data source; `langmeta/thirdparty` now only classifies common third-party packages.
- Added `thirdparty.PackageRulesFingerprint` and included it in the codeindex analysis contract, because package classification changes affect system-layer decisions independently from external API metadata.

## 2026-09-09: Parser package dependency boundary check

- Extended `check_spec.ps1` to reject imports from `basetypes` into
  `languages/langutils`.
- The allowed direction remains `languages/langutils/* -> basetypes`; this
  prevents future helper extraction from creating a package cycle or moving
  graph data-contract ownership into the language utility layer.
- Extracted callable YAML loading and data-file language validation into `langmeta/internal/catalog`; strict schema and duplicate-entry validation remain centralized in `metaconfig`.
- `stdlib` now uses one shared catalog pass to decode package rules and callable symbols together; `externalapi` reuses the same callable grouping path without sharing its data source or indexes.
- Omitted `normalization` now consistently means `identity`, so redundant identity entries were removed from standard-library YAML. Matcher tests cover exact, prefix, root, custom separators, normalization, and boundary cases.
- `thirdparty` now reuses `internal/catalog.LoadPackageRules`, and package-rule `match` values are trimmed before validation so stdlib and common-package sources share the same loading contract.
- 2026-09-03: Django REST Framework router registrations now emit standard ViewSet CRUD route facts. Explicit ViewSet methods are respected; ModelViewSet and ReadOnlyModelViewSet inheritance supplies their conventional action sets. Route paths use the shared canonical parameter form.
- 2026-09-03: FastAPI `@app.websocket` decorators now emit WebSocket route facts with framework, handler, router, and resolved metadata. The generic Python WebSocket scanner skips these decorator calls to avoid duplicate low-context events; ordinary WebSocket client/config calls retain the existing path-only behavior.
- 2026-09-03: Django Channels `websocket_urlpatterns` entries now emit resolved Django WebSocket facts, including `path`/`re_path`, handler candidates, and the `URLRouter` configuration proof.
- 2026-09-03: C# Azure Functions `HttpTrigger` attributes now emit ASP.NET-compatible HTTP route events. Explicit `Route` values are normalized, quoted HTTP methods are expanded, and the trigger proof is preserved in route metadata.
- 2026-09-03: NestJS `WebSocketGateway`/`SubscribeMessage` decorators now emit namespaced WebSocket events with handler metadata.

## 2026-09-05 ParserContext and unresolved-symbol contracts

- `NodeEmitterConfig` captures a deep-cloned parser context at construction; node identity is finalized after context and qualified-name application.
- Edge context no longer rewrites targets or argument metadata. `MetaArgIndex` is the sole argument-position key.
- Edge occurrences include `SourceCol`; unresolved symbol cache keys intentionally exclude source location.
- Import binding facts separate explicit imported symbols from declared package names, and ordinary call edges no longer carry `MetaImportedName`.
# Import binding and emitter convergence (2026-09-05)

- Import bindings now use explicit language-neutral kinds (`package`, `default`, `named`, `namespace`, `static_member`, `include`, and `wildcard`); the ambiguous `parser` and Go-only `go_default` kinds were removed.
- C/C++ includes remain structured dependency projections with the dedicated `include` kind because existing resolution consumes them. Side-effect imports and re-exports remain edge facts rather than local bindings.
- `NodeEmitter.ToNodeID` centralizes context-aware target identity. Narrow `ScopeID` and `ImportName` readers replace common full-context snapshot access while remaining callers are migrated.
- `ContextSnapshot` was removed after all language helpers moved to narrow emitter capabilities; a static AST check prevents direct Context application from returning.
- Call and import edges across every supported tree-sitter language now pass their source AST occurrence (or an explicit regex-derived column) through `EdgeSpec`. `NodeEmitter.Edge` no longer guesses a source column from the target definition.
- Static edge facts now place alias, origin, resolution state, target classification, vias, and known metadata in `EdgeSpec` before construction. `TargetClassification.ApplyToEdge` was removed; dynamic endpoint and call inference remain the only post-construction enrichment stages.
- `EdgeSpec.Classification` carries the complete parser/resolver target classification, and a static AST test rejects language-layer post-construction classification calls.
- Go Temporal, gRPC, argument, receiver, import, and return-usage enrichment now fills one `EdgeSpec` before `NodeEmitter.Edge`; Java, C#, PHP, and Python call/field metadata follows the same construction-time rule.
- The unused `StampReturnUsage` and gRPC edge mutators were removed. Static AST checks now reserve constructed-edge mutation and `*basetypes.Edge` parameters for the explicit `langutils` endpoint resolution/materialization boundary; dynamic call fact stamping remains the sole language-stage exception.

## Canonical local and parameter identity (2026-09-05)

- Local and parameter nodes use canonical `ToNode` IDs. Ownership is represented only by `EdgeMemberOf` and `EdgeParamOf`; legacy owner-encoded ID conventions are no longer documented or supported downstream.
- Every language dataflow extractor now includes the binding declaration column in local and parameter IDs whenever it materializes an ID. P0 function-shape and dataflow stages use the same AST parameter location, preserving distinct bindings on one source line without encoding ownership into the ID.
- Go no longer fabricates a parameter ID from an owner line when the canonical P0 parameter is unavailable; an absent canonical binding is omitted from the dataflow scope instead of creating a conflicting identity.
- PHP parameter declarations use one name-token parser for name, ordinal, and source range. Function-shape extraction exclusively creates parameter nodes; dataflow resolves them through the P0 `FileFactIndex` and reports `binding_lookup_failed` instead of guessing an ID.
- Parameter ownership consistently uses `EdgeParamOf`, while local-variable ownership uses `EdgeMemberOf`; production-path tests cover all eleven language extractors and assert exact source-ordered binding-to-owner mappings.
- PHP file-level, nested, and same-line closure declarations and their formal parameters are now P0 facts with exact line/column identity; the optional closure stage only emits capture semantics. Callable-owned closures use `EdgeMemberOf`, while file-level closures use `EdgeDefines`.
- PHP ordinary, by-reference, variadic, and promoted parameters share one canonical declaration parser across shape metadata, graph emission, type environments, and value flow. No later stage derives an alternate ordinal or parameter ID.
- Pipeline stages collect handler diagnostics through `HandlerCtx`; binding lookup failures make the owning value-flow stage partial instead of producing a successful stage beside a partial file result.
- Formal parameters are forbidden from `EdgeMemberOf`, and finalization requires every `KindParam` node to have exactly one distinct `EdgeParamOf` owner. Generic-parameter ownership remains a separate contract.
- Import facts now preserve raw and normalized paths, exported names, and language-neutral code-unit hints. Imports without local bindings are first-class facts; Go blank/dot imports, Python wildcard imports, JavaScript side-effect/dynamic/re-export imports, TypeScript side-effect imports, and PHP include/require are covered by the unified contract.
- Java keeps the normalized source target in `ImportPath` while placing the containing namespace in `UnitHint.LogicalPath`; this avoids conflating a class import with its package.
- Every language extractor now emits `RawImportPath` and a canonical `CodeUnitHint`; `NodeEmitter.ImportCodeUnitHint` enriches the shared rule only with explicitly configured dependency/workspace module identity.
- Java/Kotlin, JavaScript/TypeScript, and C/C++ share interoperability families. Python dotted/relative imports, Rust module paths, and C/C++ headers use language-specific logical paths.
- JavaScript and TypeScript emit binding facts for literal and expression-form dynamic `import()` calls; expression targets remain raw-only and unresolved.

## 2026-09-09 Access-boundary validation hardening

- `NormalizeAccessScopes` now validates roots before sorting, rejects absolute and parent-traversal paths, preserves Rust parser markers, and merges duplicate scope grants deterministically.
- Empty grant identities are rejected by the authoritative normalization/validation path. The legacy append helper remains allocation-only and does not claim to validate input; callers must normalize before persistence.
- Indexed incomplete state must carry at least one incomplete fact. This prevents an empty incomplete snapshot from being mistaken for a valid unresolved boundary set.

## 2026-09-10 Lightweight type candidates and composite references

- `basetypes.TypeCandidate` owns candidate validation, evidence priority, tied-best preservation, and return-slot grouping.
- Anonymous composite declarations do not emit `typed_as` or `returns`; language adapters may emit at most 16 direct named constituent `references` with `ref_context=type`.
- The common layer does not parse language syntax. Go, TypeScript, Python, PHP, C, C++, Rust, Java, C#, and Kotlin extract constituents in their language packages; JavaScript has no annotation AST.
- Target-free declaration states are persisted as `TypeSlotFact`; composite references are supplementary navigation facts rather than substitutes for declaration slots.

## 2026-09-07 Typed standard-library chain facts

- The shared callable catalog now accepts typed receiver fields and method return types. Go extraction uses these facts to propagate receiver types through local parameters, fields, factory calls, and chained method calls.
- `os/exec.Command` and `CommandContext` are catalogued as `Cmd` factories; `net/http.Request.URL`, `net/url.URL.Query`, and `net/url.Values.Get` provide the request-query chain facts.
- The chain resolver remains pure AST/catalog based: it does not execute code or infer a receiver from a name-only candidate.

## 2026-09-08 Callable declaration attributes

- `MetaVisibility`, `MetaIsStatic`, `MetaIsConstructor`, and `MetaIsExported` are canonical declaration facts consumed by call-target resolution.
- C#, Kotlin, PHP, and TypeScript callable extraction now records language defaults as well as explicit modifiers. Existing Go, Java, Python, and TypeScript member facts use the same metadata contract.
- Missing facts remain unknown; extractors must not synthesize a restrictive modifier that the source language cannot prove.
- JavaScript and TypeScript top-level functions record both exported and unexported states. Rust distinguishes public and crate-visible functions; restricted module visibility remains conservative when the exact module boundary is unavailable.
- Named ESM exports, exported TypeScript arrows, and common CommonJS function assignments update the declaration export fact after node extraction.
- C and C++ top-level static functions use file-private visibility. C++ class methods record access-section visibility, while C# preserves `protected internal` and `private protected` as distinct canonical values.
# 2026-09-07 Generic graph flow profile

- `FlowGraph` is the canonical visualization/search profile combining execution and data-flow edges. Unlike `FlowTaint`, it does not require a data-flow edge, so pure route-to-handler-to-call paths remain reportable.
- Structural ownership edges remain excluded; route and method-dispatch edges are query-time execution projections.

## 2026-09-07 Language-aware qualified identity

- `BuildCanonicalQualName` is the shared fallback for nodes assembled from package, owner type, and symbol fields. Explicit extractor-provided qualified names remain authoritative.
- Module identities use the complete native import path. Symbol components retain the graph-wide dot separator, so package spellings such as `std::process` and `net/http` remain intact.
- Existing extractor behavior is unchanged; resolver and semantic synthetic materializers use the shared external-target normalizer only when an extractor or catalog did not provide a qualified name.
## Callable export completion

- Shared metadata now distinguishes declaration visibility from container access scope, root, and identity; indexers may attach these facts without overloading `protected`.
- CommonJS exports are collected only from assignment-expression AST nodes, preventing comment and string-literal false positives.
- CommonJS callable extraction supports named assignments, direct value assignments, object shorthand, and object aliases.
- Access visibility facts are emitted into `Node.AccessScopes` as typed parser facts. `languages/langutils.MaterializeDeclarationScope` is the single visibility-to-scope mapping used by the parser pipeline; `basetypes` remains language-neutral. The parser sets `AccessScopeState=parsed`; indexer identity completion is intentionally outside parser ownership. Rust module markers are passed through `NodeSpec.AccessScopes`, not dynamic metadata.
- Rust marker materialization is intentionally implemented by `codeindex/indexer/language`; `basetypes` only defines marker values and generic validation.
- Access-boundary validation now exposes typed sentinel errors for malformed facts, invalid states, incomplete identities, and unmaterialized parser markers while preserving the existing human-readable error text.
- Assembly and compilation-module identities use dedicated metadata keys; namespace, package, and generic module names are not substitutes for build identities.
- Build identity quality diagnostics use stable generic codes for missing, invalid, and ambiguous identities; language- and manifest-specific interpretation remains in codeindex.

## 2026-09-10 Declared type slot lookup

- `ExtractionResult.NodeByID` exposes the existing lazy identity index for mutable extraction stages. The index now covers every node kind while `AddNode` retains its existing local/parameter-only deduplication behavior.
- Target-free declaration slot recording uses the identity index instead of scanning all extracted nodes for every suppressed type, avoiding quadratic behavior on files with many declarations.
- Missing return annotations are not generalized yet: languages with optional annotations, mandatory type syntax, and no annotation syntax require an explicit slot-capability contract before absent and unsupported states can be distinguished safely.

## 2026-09-10 Lightweight type relation completion

- Parser-owned annotation capabilities live in `langmeta/declare` and are queried at runtime; they are not copied into node metadata or SQLite.
- The first capability slice covers JavaScript, TypeScript, and Kotlin value slots. Unknown combinations remain conservative instead of receiving fallback by default.
- Go anonymous containers and other explicit non-nominal parameter/return syntax now persist `TypeSlotFact` before emitting bounded constituent references.
- `EdgeKey` now carries a compact structured relation identity for return positions and type-candidate roles. The hash includes argument count, alias, and relation identity so in-memory dedup matches the logical key.
- The cross-language contract test exercises named and composite declarations for Go, Python, PHP, JavaScript, TypeScript, C, C++, Rust, Java, C#, and Kotlin.
- Parser `MemoryStore` now uses the complete `EdgeKey` for upsert, reindex, and exact removal, preserving type-candidate roles and return positions consistently with CodeIndex memory and SQLite backends.
- Relation-wide `RemoveEdge` removes every occurrence matching `From + To + Kind`; callers that hold a concrete edge use `RemoveEdgesByKeyContext` so sibling source locations remain intact.

## 2026-09-10 Atomic edge mutation boundary

- `basetypes` contains only the mutation data contract; reusable copying and mutation preparation live under the single `modelutils` capability root in `graphcopy` and `edgemutation` subpackages.
- One-to-one rewrites use explicit `EdgeReplacement` values. Independent removals and upserts remain separate, so pointer preservation and result accounting never depend on slice positions.
- Mutation implementations validate every old identity before the first write and return committed logical removal, addition, and update counts. Unique upserts are classified as additions or updates against the pre-mutation snapshot; replacements always count as logical updates.
- Duplicate and converging writes remain legal. Replacements run first and independent upserts second; the final write owns mutable attributes while all `Vias` are merged deterministically. This preserves reindex coalescing and target swaps across memory and SQLite backends.
- Scoped memory and SQLite mutations keep endpoint validation inside the backend write boundary. In-memory mutations recheck cancellation after caller-owned values have been copied and again after acquiring mutation locks, before validation or the first write. Cancellation after writing starts does not interrupt the atomic mutation.

## 2026-09-10 Graph model utility boundary

- `ExtractionResult` remains a `basetypes` data contract. Its edge index and the minimal normalization, identity, and duplicate-merge primitives required by `AddEdge` remain in `basetypes` to prevent a reverse dependency on `modelutils`.
- Batch edge normalization, deduplication, and pending-dataflow detachment live in `modelutils/edgededup` and update results through `ReplaceEdges`, which invalidates the private derived index.
- Dynamic-call metadata operations and metrics live in `modelutils/dynamicdispatch`; semantic edge validation lives in `modelutils/edgevalidation`; import classification is carried directly by typed binding fields without a temporary metadata package.
- Dependencies remain one-way: callers depend on `modelutils`, and `modelutils` depends on `basetypes`.
## 2026-09-11：冻结 NodeID 协议并收敛身份职责

- 保留 `ToNode` 作为 resolved/unresolved 边端点的唯一 ID 编码模型，不引入携带 `contractRevision` 的第二套编码器。
- `Node.identityToNode()` 继续作为持久化节点的私有身份适配层；它只映射已确认字段，不执行 builtin、stdlib、runtime 或名称推断。
- `ParserContractRevision` 仅描述输出合同，不写入 NodeID；本轮系统符号重构必须保持现有 `NODE::`/`UNRS::` 格式稳定。
- 新增等价性与状态闭环测试，防止持久化节点映射遗漏字段，或 unresolved 目标被错误转换为 resolved。
## 2026-09-11：runtime 自动检测生产链路

- npm 模块 runtime 使用明确配置证据自动检测：`package.json.browser`、`package.json.engines.node`、TypeScript `DOM` lib 和 `node` types。
- 同时存在 browser 与 Node 证据时使用 `browser+node`，并通过 `basetypes.SupportsRuntime` 统一匹配 catalog 声明的单一运行环境。
- 检测结果由 `moduleindex.Module` 传递到 `parserctx.Build` 和 `ModuleContext`；单独存在 package.json、普通依赖或扩展名不会触发推断。
- 本轮不修改 NodeID；runtime 仅作为系统符号可见性证据。
- `IndexConfig.RuntimeEnvironment` 可显式覆盖自动检测结果，Indexer 在启动时拒绝非法值。

## 2026-09-11：系统符号可见性统一入口

- `langmeta/system.Resolve` 统一处理 builtin、stdlib global、import、qualifier、runtime 和多候选拒绝；receiver method 通过同包精确入口解析。
- parserowned 已移除直接 catalog 候选遍历和 import 路径匹配，并禁止直接调用 builtin/stdlib 身份查询 API。
- `MetaImportShadowed` 会阻止系统符号物化；文件内绑定仍由既有 endpoint 阶段优先解析。
- shadow 元数据描述调用目标的导入遮蔽，因此 parserowned 只在处理 `Edge.To` 时应用该证据；`Edge.From` 仍按自身身份独立物化。
- 统一解析门面返回 `resolved`、`not_found`、`shadowed`、`ambiguous` 和 `runtime_mismatch`，调用方不得再从布尔值反推失败原因。
- runtime 自动检测接受 JSONC 注释和尾随逗号；`package.json.browser` 只有非空字符串或非空对象才提供 browser 证据，`false`、`null` 和空值均保持 unknown。
- `langmeta/system.ValidateIdentity` owns exact validation of already attributed builtin and stdlib identities; package classification alone must not prove that a concrete symbol exists.
- Receiver methods now use `system.Resolve` with explicit package and receiver evidence; the separate `ResolveReceiverMethod` entry was removed.
- Parser-owned materialization no longer partially rewrites an unresolved endpoint. A uniquely resolved runtime global in call context is materialized as a resolved synthetic system node; otherwise the original unresolved ID is retained byte-for-byte.
- Standard-library package normalization is exposed by `stdlib.CanonicalPackagePath` and reused by exact identity validation, including JavaScript/TypeScript `node:` prefixes.
- Rust console macros now emit the complete canonical `std::<macro>` identity instead of a resolved stdlib node with an empty package.
## 2026-09-11：系统符号可见性统一入口

- `langmeta/system.Resolve` 统一处理 builtin 精确 kind、stdlib import、qualified、prelude/global 和 runtime 可见性证据，并且只返回唯一匹配。
- parserowned 不再遍历 stdlib 候选或实现 import 路径匹配；它仅将 `ImportBindingFact`、runtime 和目标字段传给统一入口。
- 当前迁移保持既有类型形状规范化逻辑和 NodeID 编码不变，降低跨语言快照风险。
## 2026-09-11 system symbol P1 convergence

- Visibility-sensitive stdlib globals now use the private `langmeta/internal/stdlibglobal` index; consumers resolve them only through `langmeta/system`.
- `system.CanonicalName` owns language-facing qualified-name formatting, so parserowned no longer imports stdlib.
- Parserowned now materializes a validated system target even when a language extractor supplied a resolved target ID without its synthetic node. This enforces the persisted-edge endpoint invariant without changing NodeID encoding.
- Static checks reject removed global lookup APIs, parserowned stdlib imports, and language extractors that directly mark system `ToNode` literals resolved.
- `ClassifyPackage` is package-only and cannot infer builtin or symbol identity; exact attribution remains in `Resolve` and `ValidateIdentity`.
- Resolution results expose a minimal builtin/import/prelude/global/qualified/runtime evidence source while file-local binding resolution remains ahead of system resolution.
- Parserowned retains syntax-shape normalization but validates attributed stdlib functions before materialization.
- Package-qualified function resolution now falls through from exact callable metadata to visibility-sensitive globals instead of returning `not_found` early.
- Runtime globals reject qualified access unless catalog metadata explicitly provides that access form; evidence records the actual resolution path, while identity validation reports `identity`.
- Receiver-method canonical names include package, receiver, and method without changing the NodeID encoder.
- System resolution evidence now distinguishes source qualification, imports, package inference, receiver type inference, runtime capability, and identity validation. Parser-owned materialization persists catalog and runtime/type/package facts in `Edge.ResolutionEvidence`.
- Qualified imported globals require the import binding's `LocalName` to match the source qualifier; unrelated imports can no longer prove a qualified call.
- Parser-owned endpoint materialization returns a structured result. Only successful `Edge.To` materialization updates relation evidence; materializing `Edge.From` never changes target-resolution facts.
- Resolved system targets are validated even when their synthetic node already exists. Node creation remains conditional, while every valid target edge receives catalog evidence.
- System resolution evidence distinguishes source qualification, imports, package inference, receiver type inference, runtime capability, and identity validation. Parser-owned materialization persists catalog and runtime/type/package facts in `Edge.ResolutionEvidence`.
- Qualified imported globals require the import binding local name to match the source qualifier; unrelated imports cannot prove a qualified call.

## 2026-09-12 Import binding site identity

- `ImportBindingFact.ImportSiteID` records the deterministic file-local identity shared by bindings emitted from one import statement.
- The canonical import-binding normalizer fills missing site identities from binding source, normalized file path, and statement line/column, preserving explicit parser identities.
- Site identity is separate from `BindingOrdinal`: the former groups one statement, while the latter identifies bindings within that statement.
- Python relative imports now emit package, named, aliased, and wildcard binding facts directly; the old import edge is no longer the only source for those dependencies.
- The cross-language special-import contract covers include, side-effect, wildcard, dynamic import, relative wildcard, and re-export forms.
- Go import extraction now recovers blank and dot aliases from the complete import spec when the query capture omits token-shaped aliases.
- Java import queries accept both scoped and single-identifier package paths, preserving wildcard bindings such as `import alpha.*`.
- Site identity generation now includes the binding source and normalized file path plus statement line/column; JavaScript, Python, and PHP named imports provide the missing statement column.
- Contract coverage verifies that multiple bindings from one TypeScript statement share a site identity while two statements on one line remain distinct.

## 2026-09-14 Cross-language return usage

- TypeScript, Rust, and C# ordinary AST call edges now classify return-value usage before edge construction and store it in `MetaReturnUsage`; dynamic and framework-synthesized calls remain outside this classification.
- Rust deferred ordinary calls retain their source AST node so metadata classification preserves the original call context.
- The unused conditional-directive preparse implementation was removed because no parser entry point consumed it.

## 2026-09-14 Unified callable complexity

- `languages/langutils/analysis` is the sole complexity implementation; the pipeline applies it once after ordinary callable extraction and before full-value-flow budget admission.
- Language-specific AST node sets remain declarative. C, C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, and TypeScript share one traversal for cyclomatic complexity, cognitive complexity, loop depth, and lines of code.
- Callable metadata uses only `complexity`, `cognitive`, `loop_depth`, and `lines_of_code`; the duplicate long-form complexity keys and Go-specific implementation were removed.
- Declaration matching is restricted by language-specific callable node types before source-range matching, preventing nested body-bearing statements from overwriting function metrics.

## 2026-09-14 Unified candidate evidence contract

- `basetypes.CandidateEvidence` now stores a canonical candidate ID and normalized semantic supports. Rank and flat match fields are not persisted.
- The shared codec validates support combinations, rejects `final_guard`, merges duplicate semantic supports by evidence bits, and preserves deterministic runtime candidate order.
- `DefaultPersistedCandidateLimit` is the low-dependency shared boundary used by resolver persistence and graph-query projection.
- Confirmed edges clear candidate collections and retain the winning support list under `resolution_supports`.
- `CandidateExclusion` and `EvidenceVerdict` provide the shared explicit-conflict contract; unknown receiver, package, arity, or type facts are distinct from mismatches.
- `param_types` is the shared best-effort declaration-side counterpart to call-edge `arg_types`, allowing resolvers to compare types without language-specific metadata strings.

## 2026-09-14 Call boundary and access scope naming

- `Node` and `Edge` now expose `CallBoundaryKind`; `Edge.Kind` remains the graph relation kind.
- Access facts now use `AccessScopeKind`, `AccessScopeOrigin`, `AccessScopeState`, and `AccessScopeFact` without compatibility aliases.
## 2026-09-15 可调用目标兜底来源契约

- 新增 `MetaCallableFallback`，作为包级 callable fallback 的显式、可持久化来源标记；指标与筛选不得通过 Origin 或 evidence 组合猜测该来源。
- 完整设计、安全边界和 A/B 基线见 `docs/标准库可调用目标兜底机制.md`。

## 2026-09-15 Dynamic type evidence contract

- Shared evidence-source constants, strict declared-type/candidate/slot validation, and `unbounded_generic`/`value_flow_limit` reasons define the cross-language contract.
- Missing annotations persist target-free slots with unavailable fallback evidence; parser output never materializes a declared `Any` edge.
- Python now records missing return slots and distinguishes unbounded generic parameters. PHP and all supported function-shape emitters use the shared evidence vocabulary.
- Type-candidate capacity is a dedicated provider/role/return-slot fact with an independent limit of eight.
- Query-only unknown fallback capability covers JavaScript, TypeScript, Python, PHP, and Ruby value slots; Kotlin parameters remain required while inferred Kotlin values may fall back.

## 2026-09-15 Go declaration and closure facts

- Go package-variable extraction captures `var_spec` directly so grouped declarations receive their real source positions. Function-local `var_spec` nodes remain locals and are not duplicated as package variables.
- Go closures materialize parameter and lexical local nodes, assign closure ownership to calls and value-access edges, and resolve closure-local reads without requiring full value flow.
- Candidate metadata clearing is exposed through `basetypes.ClearCandidateEvidence` so Resolver and semantic providers apply one normalization rule after authoritative confirmation.

## 2026-09-16 Go bounded positional type propagation

- Shared callable catalog entries may expose positional `return_types`; the existing `return_type` remains the primary-result representation consumed by factory and chain APIs.
- Go short declarations bind exact catalog results by assignment position. Unknown positions remain untyped, preventing a primary return type from leaking into secondary values.
- Go range bindings derive only the component justified by the container shape. This runs in the base parser path and does not require full value flow.
- Receiver metadata keeps the existing simple type name and stores package identity independently in `import_path`; nested qualified container parameters retain their exact imported type reference.
- Third-party catalogs now expose exact package globals. They remain metadata facts and require resolver-side explicit import evidence before materialization.
- Go receiver inference records short-variable type facts with their enclosing lexical block and snapshots the visible receiver type at each deferred call. This prevents cross-function name reuse and expired inner-block shadowing from contaminating call targets while retaining bounded range fallback.
- Standard-library catalogs expose exact package-qualified globals. Go signal constants, file-mode constants, and exported error variables retain their declared node kinds.

## 2026-09-16 Resolution-state query contract

- `EffectiveEdgeResolutionState` makes the persisted `ResolutionState` authoritative and uses endpoint shape only for producers that leave the state unspecified.
- Resolved/external states are concrete; unresolved, ambiguous, and missing states remain non-concrete even when an endpoint happens to use a `NODE` shape.
- Candidate evidence is classified by its existing match type. Pure dynamic-dispatch alternatives are audit candidates; other candidates can still participate in primary-target selection.

## 2026-09-16 Candidate evidence completeness guard

- Structured candidate evidence remains authoritative even when the enclosing edge carries dynamic-dispatch metadata. Mixed dynamic and static supports therefore remain eligible for primary-target diagnostics, preserving the historical support-level classification contract.
- Truncated, malformed, or absent candidate evidence is handled conservatively and is not classified as audit-only merely because the retained evidence is dynamic. This avoids hiding candidates omitted by the persistence limit.

## 2026-09-19 canonical invocation identity

- Parser-emitted `calls`, `arg_of`, and `returns_to` facts carry one language-neutral invocation identity when exact source occurrence evidence is available.
- The identity is based on workspace/repository/project/scope plus normalized file, AST call-expression line/column, and occurrence ordinal. It excludes the callee text because target resolution may rewrite that projection after parsing.
- Compact pending data-flow facts preserve the invocation and occurrence fields through resolver materialization.

## 2026-09-19 framework and HTTP source evidence

- `FrameworkBinding` is the language-neutral route/callback/message/RPC/CLI binding DTO. Only an authoritative binding with concrete source contract, runtime entry, and target callable is valid evidence.
- Duplicate-edge normalization preserves authoritative framework bindings instead of allowing a later weaker producer to erase them.
- Go, Java, JavaScript, and Python HTTP helper returns carry semantic source categories and `caller_callable`; these facts describe concrete returned carriers and do not turn arbitrary handler locals into HTTP sources.
- JavaScript request semantics reuse the existing data-flow implementation file so this change does not add another production file to an already oversized language package.

## 2026-09-19 local bindings shadow builtins in data-flow

- Identifier resolution checks the current lexical binding before the language builtin/keyword exclusion list. A local variable may legally shadow a builtin name (for example `complex` in Go), and calls using that binding must still emit `arg_of` facts.
- This is a parser fact-extraction rule, not a resolver or query fallback. The regression fixture asserts the concrete local-to-sink edge, so later FlowTaint stages cannot silently synthesize a missing argument fact.
## 2026-09-19 Language-neutral FlowTaint capability boundary

- Language handlers continue to expose optional semantics through `CapabilityProvider`; FlowTaint consumes edge facts and capability/gap declarations rather than language-specific branches.
- Go, Java, JavaScript/TypeScript, and Python retain independent parser fixtures for argument, return, local, and FullValueFlow behavior.

## 2026-09-19 WP12 flow capability matrix

- Added explicit language capability constants for base value flow, call-site identity, FullValueFlow, and memory binding.
- Added a table-driven capability matrix covering Go, Java, JavaScript, Python, TypeScript, Kotlin, Rust, C, C++, C#, and PHP. Unsupported mechanisms remain capability gaps instead of silently upgrading to verified propagation.
- No language-specific FlowTaint branch was added; the query layer consumes capability declarations and normalized gap codes.

## 2026-09-19 WP13 parser snapshot maintenance

- Kotlin and Rust extraction snapshot digests were updated after intentional call-site/data-flow metadata changes. The repeated-extraction test now passes with the new stable digests; this is not a query-layer fallback.

## 2026-09-19 dataflow overlay identity

- Added a language-neutral `DataflowEdgeIdentity` for query-time overlays. It includes call-site, occurrence, argument/return slot, semantic category, and memory/field/container bindings without changing the persisted structural edge key.

## 2026-09-20 1-based source positions and parameter indexes

- Public source line/column fields now use 1-based values with `0` reserved for unknown; Tree-sitter points remain 0-based at the adapter boundary.
- `MetaArgIndex`, `MetaPosition`, and `ToNode.PosIndex` now use 1-based values with `0` reserved for unknown. `MetaReturnPosition` remains unchanged.
- Parser language producers, call facts, parameter identities, import facts, and extraction snapshots were migrated together; generated indexes must be rebuilt.
- The prequery package keeps its local Tree-sitter column adapter to avoid a basetypes/prequery test import cycle; the adapter is named and isolated at the protocol boundary.

## 2026-09-23 C return type precision and extractor gap audit

- The C function query now accepts nested declarators instead of enumerating one pointer level. The function name is recovered from the captured declarator; a regression covers plain, pointer, double-pointer, and qualified-pointer returns.
- Pointer-return prototypes use the existing prototype emitter and require a nested parameter list. A function-pointer variable is explicitly excluded by the regression, so broadening the query does not classify it as a function declaration.
- C return facts retain pointer depth and leading type qualifiers in `MetaDeclaredType`; `EdgeReturns` still targets the base type through the existing declared-type contract. This fixes one demonstrated D20 case without claiming complete C declarator coverage.
- D19, D21, D22, and D24 were stale in the language-status document: existing dedup/function/value-flow tests and a new canonical `arg_of` identity regression contradict those claims. D23, D26, D27, and D28 remain scoped audits, not blanket missing-feature assertions.

## 2026-09-23 C declaration precision and FullValueFlow follow-up

- The prior return-type fix was too narrow: fields with pointer/array/function-pointer declarators were omitted, and pointer-parameter field reads resolved to an unknown receiver. The C type environment now seeds named parameter base types; field and local declarations retain each declarator's raw spelling independently.
- Local declarations, including uninitialized locals, now emit local nodes and explicit type evidence. Composite arrays/function pointers retain raw metadata without inventing a single named `typed_as` target; named `struct` targets omit the tag keyword while preserving it in raw metadata.
- Local and field type spelling is formed per declarator. Leading storage classes (for example `static` and `register`) are excluded from raw type text, while qualifiers such as `const` and `volatile` remain.
- Field `reads`/`writes` remain owned by StructuralFacts in both modes. The redundant assignment-side write path was removed so FullValueFlow cannot emit a competing target. The former read/write passes were merged into one field-access producer, reducing C's production file count from 16 to the 15-file package limit. Default/full regressions cover canonical field endpoints, complex expression flow, stage status, and edge-budget truncation.
- Unused duplicate C helpers were removed after confirming there were no callers. The C snapshot digest changed because its local gained declared type evidence; the deterministic snapshot expectation was updated.
- Full parser regression and C-package coverage are the validation gates. The 90% extractor coverage target remains open; additional semantic and negative-case tests are needed rather than marking D20 complete.

## 2026-09-23 C D20 lexical and declarator completion

- Function-local parameters and declarations now share an AST byte-range binding index. Resolution requires a visible declaration and chooses the nearest compound/for scope, so same-line shadows, later declarations, and expired blocks cannot hijack field or value-flow facts. Locals are materialized before query matches, avoiding query-order dependence; BaseValueFlow and FullValueFlow use the same bindings.
- Field accesses and deferred calls use AST function-body ownership instead of line-only lookup. This distinguishes multiple functions on one line and leaves global initializer expressions without fabricated callable owners. Field edges carry source columns for same-line occurrences.
- Parameter/local/field raw types remove only the declarator's own identifier by AST span. This preserves same-named nested callback parameters and array bounds. Return types retain qualifiers at each pointer level while `EdgeReturns` still targets the base type.
- The shared `langutils/references` and `langutils/endpoints` utilities were inspected; they use line-oriented or canonical endpoint binding and do not provide C AST lexical scope, so the C binding index remains local to this handler.
- Tests cover scope shadows, for initializers, source-order negatives, same-line function ownership, nested declarators, qualifier combinations, expression-stage separation, and syntax/lifecycle guards in both modes. C package statement coverage is 90.1%; the D20-specific coverage gate is met. The earlier open-gate note above records the state before this follow-up.

## 2026-09-23 JavaScript D27 property-access follow-up

- Property reads/writes now use AST occurrences and byte-range callable ownership instead of line-only deferred captures. A lexical binding index tracks parameters, destructuring, block/for shadows, declaration order, and reassignment to explicit constructors; unknown receiver evidence stays unresolved.
- Plain assignment emits a write; augmented assignment and update emit both read and write. Literal computed keys can target declared fields; dynamic keys retain unresolved targets with key evidence. Direct method call targets are excluded from property-read facts. Ordinary callable property facts have one structural producer; closure facts use the same emitter in the closure stage, independently of BaseValueFlow and FullValueFlow.
- The shared field-endpoint resolver no longer resolves an explicit but unmatched receiver to a unique same-name field. This prevents unknown JavaScript bindings from acquiring an unrelated class field. PHP's `$this` remains a special self-receiver with the prior unique-name fallback when no method type is encoded.
- The JavaScript package delegates Express, Fastify, Hono, and Next.js route extraction to `javascript/routing` through its sole public `EmitAll` API. Dependencies are one-way: `javascript` → `routing` → parser primitives. Closely related field/JSX, callable metadata, and base-flow materialization code was consolidated; the root package now has 15 handwritten production files, each under 400 lines.
- Default and FullValueFlow regressions cover same-line owners, nested and for-scoped shadows, destructuring, constructor evidence order, closure ownership, access direction, computed keys, dynamic keys, and duplicate suppression. A route-boundary test covers all four frameworks. The D27 scope is not marked complete: JavaScript root-package statement coverage is 71.0% and routing coverage is 65.6%, both below the 90% extractor target; remaining language read/write depth also needs dedicated tests.

## 2026-09-23 JavaScript D27 dynamic-key and closure-stage correction

- An unknown computed key is never a concrete field name. The shared field-endpoint resolver now leaves its unresolved target untouched and excludes it from parser-owned field materialization; declared literal keys still resolve normally. This is keyed by `MetaDynamicKeyKind=unknown`, rather than by bracket-shaped display names.
- Arrow-function property facts are emitted after creation of the closure node in `ProcessClosures`; the structural traversal skips arrow subtrees, and the value-flow walker no longer emits property facts. This gives one producer per occurrence and keeps reads/writes present when BaseValueFlow is disabled or FullValueFlow selects only other callables.
- Regression tests cover dynamic method keys beside literal keys, captured and anonymous arrows, lexical `this`, ownership, source columns, exact read/write counts, and all relevant value-flow configurations. Full parser tests pass without short-mode skips. The current JavaScript root-package statement coverage is 71.3% and routing coverage is 65.6%; D27 remains open pending the previously recorded scope and coverage gates.

## 2026-09-23 JavaScript catch bindings and function-expression ownership

- Catch parameters, including destructuring, now enter the lexical type index for the catch clause. Constructor reassignment within a catch updates the catch binding rather than the outer same-name variable; omitted catch parameters leave outer bindings visible.
- Function expressions already emitted as function nodes are matched to their syntax by the full source span (the object-pair capture spans the pair, not just its function value). Unmodeled function expressions receive closure nodes, including at file scope; their property facts do not fall back to enclosing callable ownership.
- Ordinary function expressions have dynamic `this`; their field targets retain an unresolved dynamic-this receiver rather than being resolved through an enclosing method. Nested arrows inherit that dynamic receiver, while ordinary arrows in methods retain lexical `this`.
- Property reads/writes remain structural or closure-stage facts in default and FullValueFlow modes. This change does not claim complete value-flow or call attribution within previously unmodeled function expressions. Full parser tests pass without short-mode skips; JavaScript package statement coverage is 73.7%, so D27 coverage and depth gates remain open.

## 2026-09-23 JavaScript callable ownership and flow follow-up

- JavaScript closure nodes and ownership edges are now created in `ExtractNodes`, before call processing and full-flow candidate selection. The closure stage retains captures and property facts; its disabled state does not remove callable identity needed by other stages.
- Calls use the AST callable-body index, not line-only range fallback. Emitted object function expressions retain their function node; other function expressions and nested arrows use closure owners. An exact AST-span match maps emitted arrow functions to their closure identity, preventing same-line outer functions from being overwritten.
- Base and full value flow walk function-expression closure bodies as independent owners. Full mode processes simple roots when base flow was disabled; when base ran, it keeps the existing no-duplicate split. Explicit and automatic full-flow selection include closure IDs, and a fully rejected selection cannot become an unbounded file-wide pass.
- Full-flow candidate and executed counts use canonical callable IDs, excluding alternate callable-identity lookup keys and duplicate function/closure nodes for one arrow body. A function-node ID still selects its canonical closure. File-level calls outside any callable remain a separate gap: the former same-line fallback produced a false edge from an inline arrow to its enclosing `map()` call, so that test now rejects the misattribution instead of asserting its existence.
- Full parser tests and focused `go vet` pass. JavaScript package statement coverage is 74.9%; D27 remains open against its 90% coverage target and the file-level call gap.

## 2026-09-24 D27 cross-language field access audit

- A shared 11-language contract now checks one named field read and write in both default and FullValueFlow modes, including callable owner and one-based source column. This is a common behavioral gate, not a claim that all language-specific access syntax is exhausted.
- JavaScript top-level arrows now acquire closure nodes at P0 and emit their property facts in the closure stage. Calls outside any callable body use the existing file node as caller; top-level `new` remains excluded because the edge semantic contract does not allow `instantiates` from a file. Framework route extraction removes only call edges at its exact AST line/column registration sites, leaving same-line business calls intact. No synthetic script function or second route classifier was introduced.
- C++ and C# structural/flow field edges now carry the same AST occurrence position so equivalent read/write facts deduplicate. Rust deferred field facts and its full-flow write carry source columns. Python, PHP, Kotlin, TypeScript, and Go field facts now preserve their source columns. Go's short-variable initializer selector is a read, and Java parameter receiver types are looked up by callable ownership before file-wide local type hints.
- Java field deduplication now keys each AST declaration and field name, rather than the file-wide name alone. A two-class regression checks that same-named fields remain distinct and parameter receiver types select the correct target.
- A stricter common contract also rejects opposite-direction and extra field edges at the two access sites. It exposed FullValueFlow-only duplicates in Kotlin and PHP. Kotlin now carries AST access nodes through deferred extraction to infer parameter receiver types by callable, and its full-flow fallback uses the same field/type endpoint as structural extraction. PHP skips a full-flow fallback field write when the structural stage already recorded that exact owner/line/column; otherwise the fallback keeps its source column.
- After the duplicate fix, focused coverage is Kotlin 76.4% and PHP 74.4%; both remain below 90%.
- The pre-change coverage baseline was C 90.1%, C++ 74.7%, C# 72.3%, Go 73.8%, Java 64.9%, JavaScript 74.9% (routing 65.6%), Kotlin 75.6%, PHP 74.4%, Python 71.5%, Rust 73.7%, and TypeScript 73.7%. Thus passing the shared access contract does not satisfy the per-extractor 90% test gate. D27 must remain open while language-specific negative/compound cases and coverage are completed.
- The post-change language-package coverage check passes but still reads C 90.1%, C++ 74.7%, C# 72.2%, Go 73.8%, Java 65.0%, JavaScript 75.5% (routing 65.6%), Kotlin 75.6%, PHP 74.4%, Python 71.5%, Rust 73.8%, and TypeScript 73.7%. These are statement percentages, not a substitute for semantic acceptance cases.

## 2026-09-24 D27 exact access and owner-scope follow-up

- The common 11-language field-access contract now checks exact 1-based columns, a real callable owner ID, field endpoint kind, identical read/write target IDs, and absence of extra or reversed field edges. It runs with BaseValueFlow disabled, default options, and FullValueFlow. TypeScript's structural-only subtest is explicitly skipped because its field facts currently depend on BaseValueFlow; this is an open D27 gap, not a passed contract.
- Kotlin's line/name call-target suppression dropped an independent same-line property read. Call-target exclusion now uses AST node identity. Its structural pass also emits both directions for augmented field assignment and postfix increment/decrement; query and walker facts deduplicate at the source site.
- Java's file-wide local type map could bind a field access in the first method to a same-named local in a later method. The field receiver lookup now prefers a declaration in the current callable before the access position, and refuses cross-method or later-declaration fallback. Augmented assignment and update emit both read and write field facts. Block-lifetime and same-line nested callable precision remain separate negative-case gates.
- PHP's FullValueFlow structural-write check now builds one owner/line/column index per extraction instead of scanning all edges for every assignment. Two same-line writes remain distinct. Augmented assignment and update are read-modify-write field facts in all three tested modes.

## 2026-09-24 D27 TypeScript structural field facts

- TypeScript now emits named-callable field reads/writes during the structural stage, before BaseValueFlow. Arrow-function field facts run after closure nodes are created so their owner is the closure when one exists. Both paths reuse the existing field resolver and edge emitter; the structural walk tracks receiver types but emits no value-flow facts or synthetic local/parameter nodes.
- Receiver-type inference for local declarations and identifier assignments is shared between structural and flow walks. Access identity and metadata match across structural, base, and full passes, allowing `ExtractionResult.AddEdge` to deduplicate them. The shared 11-language contract no longer skips TypeScript's structural mode; focused TypeScript tests cover same-line writes, compound assignment, updates, exact sites, and closure ownership with BaseValueFlow disabled.
- Full parser tests, language vet, and whitespace checks pass. TypeScript statement coverage is 74.3%; this closes the structural-mode sub-gap, not D27 as a whole. Complex scopes, other language-specific access shapes, and the per-extractor 90% coverage gate remain open.

## 2026-09-24 D27 Java lexical field receivers

- Java field access owners now come from the nearest AST method/constructor identity at an exact source site, not a line-only function range. Lambda field facts are deferred until the closure stage creates their owner node; captured method parameters and typed lambda parameters resolve without assigning the edge to the outer method.
- Local receiver declarations are indexed by their direct lexical AST scope. Reads use the nearest visible declaration before the access byte, including block and ordinary/enhanced `for` lifetimes; expired block/loop declarations no longer override class fields. Parameter and nearest-class field fallback are scoped to the actual callable/class. The file-wide type environment is no longer used as a receiver fallback, preventing cross-method and out-of-scope false resolved edges.
- The unused second Java field-read/write walker was removed; the deferred structural access stream is the sole field-fact producer. Structural-only, default, and FullValueFlow tests cover block exit, class-field shadowing, loop exit, same-line nested methods, lambda ownership, and exact targets/columns. Full parser tests, focused vet, and whitespace checks pass; Java statement coverage is 69.1%. This does not claim complete Java nested-value-flow or every lexical construct (for example catch/resource bindings); D27 coverage and depth gates remain open.

## 2026-09-24 Java nested callable value-flow ownership

- Method bodies and field receivers now share an exact AST declaration-site owner index. Nested local-class methods receive their own data-flow pass; parent walks stop at nested methods and lambdas instead of attributing their locals, arguments, and returns to the parent.
- The closure stage records lambda bodies and source-column-distinct closure identities. BaseValueFlow and FullValueFlow run each closure under that identity, with enclosing method parameters available as captures. Full-flow candidate IDs select only the named callable; its value-flow edge budget still applies at emission.
- Focused tests cover default/full ownership of `member_of`, `value_flow`, `arg_of`, and `returns_to`, same-line sibling lambdas, nested method-only selection, closure-only selection, and edge-budget truncation. FullValueFlow alone now retains simple assignments/returns when BaseValueFlow is disabled; when BaseValueFlow ran, direct call returns are not emitted twice. Java statement coverage is 69.0%. Lambda-local parameter materialization, captured outer locals, and expression-body lambda returns remain separate depth gaps; this does not close D27 or the 90% Java coverage gate.

## 2026-09-24 Java lambda completion and D27 compound-field follow-up

- Java creates lambda callable identities and parameter nodes in P0, before call processing and full-flow candidate admission. Closure stage now resolves only actually referenced lexical method/lambda parameters and locals, emits canonical `captures` edges, and materializes an outer local when a selected inner closure needs it while the outer full-flow pass is skipped. Block and expression-body lambdas share return handling; nested methods and lambdas retain distinct call, argument, and return owners.
- The Java local-capture resolver checks direct ancestor scopes and declaration order; it does not equate a same-name declaration in a sibling or later block. Its capture map seeds both BaseValueFlow and FullValueFlow. Closure-stage disablement leaves P0 callable identity intact but intentionally omits capture facts. Remaining cases include catch/resource bindings, mutation of captured variables, and broader grammar-specific negatives.
- Java Temporal tests exposed a `calls` target with ad-hoc node kind `workflow`, rejected by the edge semantic contract. The target now uses `KindFunction` with Temporal workflow identity metadata. Tests cover typed/inferred lambda parameters, nested captures, expression returns, calls, candidate-only full flow, Temporal exact/constant/configured/environment names, and signal metadata. Java statement coverage rose from 69.0% to 77.0%; the 90% gate remains open.
- C++ and C# now treat compound assignment and prefix/postfix update as both field read and write, while plain assignment stays write-only. Python augmented attribute assignment now emits the missing read beside its write. A cross-language contract checks exact owner, target, source site, direction, and dedup in structural, default, and FullValueFlow modes.
- `codeindex/analysiscontract` increments the C++, C#, Java, and Python extractor revisions because persisted edge/node output changed; a stale-revision test covers all four. This is an extractor-scoped invalidation, not a change to the shared parser graph schema. D27 remains open for the other language-specific cases and per-extractor coverage gates.

## 2026-09-24 Java lexical binding follow-up: package boundary design

- The Java root package currently has 33 handwritten production files, above the 15-file package limit. Before adding production files, the intended boundary is a light root extractor/handler composition layer depending one-way on `internal/lexical` (AST declaration visibility and source-order binding), `internal/valueflow` (callable-local propagation), and `internal/framework` (framework fact extraction). Lower-level packages must not import the root package; shared binding DTOs belong to the lexical capability, and graph node/edge materialization stays at the parser-owned integration boundary. A behavior-preserving migration and dependency audit are separate from the lexical correctness fix; this turn adds no Java production file and does not claim the existing file-count debt is closed.
- Java does not allow reassignment of a captured local or parameter inside a lambda. The valid mutation case is a write through a captured object reference (`box.x++`), which must retain both `captures` for the receiver and `reads`/`writes` for the field. Tests for catch/resource bindings and their visibility precede changes to the existing lexical resolver and flow walker.
- The red tests showed that catch parameters and try-with-resources declarations had no local binding. The shared Java lexical declaration index now recognizes both, with source-order checks and try-body-only resource visibility; field receiver resolution and lambda capture consume this one binding definition. The value-flow walker scopes declarations by lexical frame, restores shadowed names on exit, and preserves assignments to outer names. A resource is not visible in catch, finally, or following code.
- Regression tests cover grammar fields, catch/resource capture and field reads in structural/default/full modes, exact 1-based access sites, legal writes through a captured receiver, and closure-only FullValueFlow with BaseValueFlow disabled. Java package statement coverage is 77.4%; the 90% extractor gate and 15-file package limit remain open. The Java extractor revision is incremented because persisted facts change.

## 2026-09-24 D27 JavaScript/TypeScript dynamic field follow-up

- Existing JavaScript dynamic-key tests now also run with BaseValueFlow disabled and assert exact source columns; no JavaScript production behavior changed. TypeScript previously dropped `reads`/`writes` for a non-literal subscript because its field lookup required a concrete declared name. A failing three-mode contract reproduced missing direct, compound, update, and arrow-closure access facts.
- TypeScript now emits an unresolved `KindField` endpoint for a computed key, retaining the raw `MetaDynKey`, `DynamicKeyUnknown` classification, known receiver type, exact AST source site, and callable owner. The same endpoint-selection path retains existing resolved literal-key behavior, and `ExtractionResult` deduplicates structural/base/full emissions. Unknown keys cannot be materialized as named fields by endpoint resolution. FullValueFlow preserves the access fact but does not invent a resolved value-flow source for an unknown field.
- Focused JS/TS package tests and vet pass. Current statement coverage is JS 75.5% and TS 74.4%, both below the 90% extractor gate. TS has 34 handwritten production files; no new production file or split was added, honoring the decision to defer package splitting until after semantic and integration work. D27 remains open for other language-specific access shapes and coverage.

## 2026-09-24 D27 Go/Rust compound receiver follow-up

- A failing three-mode test showed that Go compound assignment and increment/decrement had field writes without matching reads, while Rust compound assignment had a read without a write. The Go AST operator field now distinguishes plain `=` from read-modify-write selectors; increments and decrements reuse the same deferred selector identity for both directions. Rust's existing deferred field writer now consumes the grammar's `compound_assignment_expr` match; its existing field-expression read is retained.
- Structural-only, default, and FullValueFlow contracts require exact callable owner, resolved same-file target, receiver type, 1-based source site, one read and one write for each read-modify-write operation, and write-only plain assignment. A second contract uses two same-named fields to prevent receiver cross-binding. No new value-flow propagation or production file was added; the existing Go and Rust packages remain above the 15-file limit, with behavior-preserving splitting deferred to the final stage. D27 and the 90% coverage gate remain open.
- Full parser tests, focused Go/Rust coverage tests, and analysis-contract tests pass. Go statement coverage is 73.8% and Rust 73.8%; neither meets the 90% extractor requirement.

## 2026-09-24 D27 C++/C#/Python receiver-scope follow-up

- Three-mode red tests found that C++ dropped unknown typed fields and used the last same-named local type across nested blocks; C# used a file-global local-type map across methods and dropped fields whose declared receiver type had no local field; Python applied the last file-global type to earlier and unknown locals. A later negative test showed C++ also dropped access through an undeclared receiver and C# mislabeled that receiver name as type evidence.
- C++ field access now resolves a receiver from declarations visible before the AST site and inside its lexical block; Base/FullValueFlow use the same site-specific type before emitting field facts. Unknown fields retain an unresolved `KindField` target, with `MetaReceiverType` only when a type is known. C# field access now uses site-visible local and parameter declarations and the same resolved/unresolved endpoint builder for reads and writes. Unknown variable names are not stamped as receiver types. Call qualifiers retain their prior unresolved static-call handling, as the `Process.Start` regression requires.
- Python field access now searches complete prior assignments and parameters through the current function, enclosing functions, and module, stopping at a local shadow and skipping nested callable bodies. Tests check same-name sibling functions, nested lexical blocks/functions, captured/module variables, typed parameters, unknown receivers, exact owners/targets/sites, and one read and write in structural/default/FullValueFlow modes. Other call-target type environments and broader control-flow dominance are outside this targeted field-access correction; D27 and the 90% coverage gate remain open. No production file or package split was added; the existing C++/C#/Python packages exceed the 15-file limit, with splitting deferred to the final stage.
- Focused language-package tests, vet, and analysis-contract tests pass. Current statement coverage is C++ 74.3%, C# 72.7%, and Python 71.4%; all remain below the 90% extractor gate.

## 2026-09-24 D27 Kotlin/PHP field receiver source-order follow-up

- Three-mode red tests showed Kotlin's file-wide type environment selecting a later or nested `p: B` for an earlier `p: A` field access. The structural receiver lookup now checks complete declarations and assignments before the exact AST byte site, rejects sibling lexical blocks and nested callables, and falls back to parameters and preceding top-level declarations. Unknown variable receivers remain unresolved without invented `receiver_type`; explicit type qualifiers remain eligible for static resolution. Base/FullValueFlow field facts use the same site-specific receiver and endpoint path, avoiding stale walker-scope type evidence and duplicate facts. The site-aware helper also replaces file-wide type hints for deferred calls; broader call-target and value-flow scope precision remains a separate audit.
- PHP's line-only scope lookup selected the wrong same-line function and used a later same-line assignment for an earlier field access. The field path now selects the narrowest AST byte scope, accepts only assignments completed before the access, clears stale type evidence on unknown reassignment, and identifies the exact enclosing named function or closure by AST location. Read/write endpoints share one receiver-evidence builder; FullValueFlow structural-write dedup remains intact. PHP member-call lookup still uses its older line-based fallback and requires its own focused audit.
- Tests assert same-name sibling functions, inner-block expiry, declaration order, same-line PHP scopes and assignments, scalar reassignment, exact owner/target/source site, one read and write, and unknown receiver preservation in structural-only, default, and FullValueFlow modes. No new production file or package split was added. Kotlin and PHP statement coverage is 77.3% and 75.2%, below the 90% gate; D27 remains open.
- Complete (non-short) `parser go test ./... -count=1`, focused language vet, `codeindex/analysiscontract` tests and vet, formatting, and scoped whitespace checks pass.

## 2026-09-24 D27 PHP same-line calls and Kotlin control-scope field receivers

- A three-mode PHP call regression exposed line-only owner selection across same-line sibling functions and line-only receiver lookup across same-line assignments. Member calls now use the same AST-site owner and byte-scoped type lookup as field access; constructor calls retain their source AST node for owner attribution. The old line-based local type lookup was removed, leaving one source-order authority. Unknown and scalar-reassigned receivers keep unresolved `Method` targets without a fabricated receiver type.
- Kotlin branch, `when`, loop, and `try` local shadows already stayed local in the three-mode counterexample. Missing evidence was confined to `catch` and lambda parameters; both now resolve from their actual lexical AST nodes before outer function parameters. Closure identities and `member_of` are emitted in P0 so structural field facts can name the closure owner; the ClosureProcessor adds captures later. Base/FullValueFlow field emitters use the same owner selection, avoiding a second outer-function field fact.
- Tests cover exact owner, target type, source column, read/write direction, deduplication, and post-scope restoration in structural-only, default, and FullValueFlow modes. The previous Kotlin bare-brace fixture is parsed as a lambda, so its expected field owner was corrected from the enclosing function to the closure. This slice does not claim full branch-sensitive value propagation or all call/value-flow facts inside Kotlin lambdas. Kotlin/PHP statement coverage is 77.8%/75.2%; D27 and the 90% gate remain open. No new production file or package split was added.
- Complete (non-short) `parser go test ./... -count=1`, focused Kotlin/PHP vet, `codeindex/analysiscontract` tests and vet, gofmt, and scoped whitespace checks pass.

## 2026-09-24 D27 Kotlin conservative branch receiver join

- Kotlin receiver lookup now evaluates completed `if` and `when` branches independently. It confirms a post-branch type only when every path reaching the site has the same type; missing `else` includes the incoming state, and a branch ending in `return` or `throw` does not reach the join. Nested branches use the same rule. A later direct assignment can establish a new type after an unknown join.
- Branch-local declarations are not exported as outer receiver evidence. A shadow-only branch preserves the incoming type; if it also assigns to that name, the outer type is conservatively unknown because the assignment may have preceded the shadow. The former file-wide type map was unused for site-aware field access and could incorrectly stamp a deferred call after a conflicting branch; it is removed, leaving AST-site receiver lookup as the single authority for call and field facts in structural, base, and FullValueFlow modes. This does not claim branch-sensitive value-flow propagation or complete Kotlin smart-cast semantics.
- Table-driven regressions cover equal/conflicting `if` and `when`, missing `else`, early return/throw, nested branches, later reassignment, unknown assignment, shadowing, and a loop that may skip its body in all three modes. Loop/try writes inside a branch are conservatively unknown rather than treated as unconditional. The Kotlin extractor revision advances to 7 because persisted receiver evidence and endpoints change. D27 coverage and the existing package-size debt remain open; no production file was added.
- Complete non-short parser tests, final focused Kotlin package tests, Kotlin vet, and analysis-contract tests/vet pass. Kotlin statement coverage is 78.9%, below the 90% extractor gate.

## 2026-09-24 D27 Kotlin full-flow and PHP capture follow-up

- Kotlin BaseValueFlow and FullValueFlow previously used sequential walker type state to choose a member-call `arg_of` target, which could resolve a conflicting branch to its last visited class while the structural call stayed unresolved. Direct identifier receivers now use the shared AST-site receiver lookup; a missing type retains a wildcard method target. FullValueFlow emits simple argument sources when BaseValueFlow is disabled and retains the prior no-duplicate split when BaseValueFlow collected facts.
- PHP anonymous closures now use their direct `anonymous_function_use_clause` as the sole explicit-capture source. The lexical type environment carries only by-value capture names to the closure, sampling the immediate parent at closure creation and respecting later local assignments. Nested closures require their own `use`; by-reference capture still emits `captures` but does not assert a fixed creation-time receiver type. Arrow-function implicit captures and broader PHP control-flow typing remain separate work.
- Isolated three-mode Kotlin and PHP tests cover owner, receiver, target, field writes, call/argument alignment, capture edges, nested closure visibility, and Base-disabled FullValueFlow. Reusable `vulndemo/others/receiver-flow` fixtures verify both languages after codeindex Phase 1–3 with FullValueFlow; the two integration tests were initially short-skipped, corrected in the next slice.
- Kotlin/PHP extractor revisions advance to 8/6 for changed persisted facts and cache invalidation. Current package statement coverage is 79.0%/75.7%, below the 90% extractor gate; D27 remains open. No production file or package split was added, preserving the decision to split last.

## 2026-09-24 D27 arrow and wrapped receiver follow-up

- PHP arrow functions now reuse one implicit capture-name authority for `captures` and lexical type evidence. Nested arrow references propagate capture requirements through the outer arrow; a parameter or local shadows the outer binding. Receiver types are sampled at arrow creation, so later outer reassignment does not rewrite by-value captures. This follows the PHP arrow-function manual's nested by-value capture semantics. Anonymous `use (&$p)` still contributes a capture edge but not fixed creation-time type evidence.
- Kotlin unwraps AST-verified parentheses around one receiver identifier for both deferred structural calls and value-flow `arg_of` targets. Arbitrary complex receivers remain unresolved without evidence. Top-level `for`, `while`, and `try` counterexamples retained the declared `Any` receiver rather than confirming a branch-local `B`, so no control-flow production change was needed.
- Three-mode parser tests and reusable `vulndemo/others/receiver-flow` Phase 1–3 fixtures cover the new shapes. Kotlin/PHP extractor revisions advance to 9/7 because persisted call/access facts change. Core integration tests now run under `-short`; package splitting remains the final behavior-preserving stage.

## 2026-09-24 PHP receiver control-flow join follow-up

- A three-mode red test showed that the previous linear PHP type environment leaked a then-branch `B` assignment into `else`, after an optional loop, and into `catch`/the following statement. Bindings now carry AST origins; lookup rejects sibling-branch evidence. At an `if` join, a type is confirmed only when all reaching arms agree, including the incoming type when `else` is absent. `while`/`for`/`foreach` include the zero-iteration path. `catch`/`finally` conservatively clear type evidence changed by an earlier exceptional arm; the post-`try` join stays unresolved on disagreement.
- Regression cases cover divergent/equal branches, branch-local calls, optional loops, and `try/catch` in structural, default, and FullValueFlow modes. A Phase 1–3 fixture checks persisted PHP calls and Memory/SQLite parity, including the unresolved post-branch call. This does not model all PHP `switch`/`match`, arbitrary expression types, or precise exception paths. This slice advanced the extractor revision to 8; the subsequent value-flow slice advances it again to 9.

## 2026-09-24 PHP FullValueFlow member-call alignment

- A red three-mode regression showed that `calls` used A/B/wildcard method targets but `arg_of` and `returns_to` used a generic same-name function. Base, Full, and Base-disabled FullValueFlow now construct call-result and argument endpoints from the same AST-site type environment as structural `calls`; dynamic member calls remain wildcard and cannot inherit a fixed receiver type. The type environment is cached per file extraction context.
- Base call facts now retain the 1-based call column; emitted `arg_of`/`returns_to` edges use the exact call site, including Full-only fallback `returns_to`. Parser and indexed Phase 1–3 regressions cover A/B parameter resolution, a speculative unresolved post-join argument, and a dynamic member call that stays wildcard. Persisted PHP facts change again, advancing its extractor revision to 9. PHP statement coverage is now 76.6%; the 90% coverage and package-count gates remain open.
- A further red control-flow case found that assignments in `while` conditions and `for` update expressions still leaked past a possibly skipped loop. Loop control children now participate in the conservative join (including `do`), so the incoming type is retained as a possible path. Three-mode regressions cover both header shapes. This additional persisted-fact change advances PHP's final revision to 10.

## 2026-09-24 PHP switch receiver branch isolation

- A three-mode red test showed that a `switch` case assignment was incorrectly used to resolve calls in sibling cases and after the switch. Each `case`/`default` now has separate receiver evidence; the post-switch type is confirmed only when every reachable arm agrees, including the incoming type when there is no `default`. A case without a direct terminal break/return conservatively clears carried evidence at the next case to avoid false certainty from fall-through.
- Regression cases cover conflicting cases, default and no-default joins, same-type arms, and fall-through in structural, default, and FullValueFlow modes. The reusable Phase 1–3 PHP fixture checks persisted `calls`/`arg_of` targets and Memory/SQLite parity. PHP package statement coverage is 76.8%; this does not claim complete PHP control-flow semantics or the 90% coverage gate. Persisted PHP facts change, so the extractor revision advances to 11.

## 2026-09-25 PHP match receiver isolation

- A red three-mode counterexample showed that an assignment in one `match` return arm falsely resolved a call in the default arm and after the expression. `match` arms now use the existing AST-origin visibility and same-type join. An unmatched expression without `default` throws rather than reaching the join; assignments in the subject remain visible to all arms.
- A second red case showed that condition expressions can mutate a receiver, and short-circuit evaluation makes that mutation uncertain in later arms and the current arm's return expression. Those condition-origin bindings are conservatively cleared at those boundaries; return-expression assignments remain arm-local. This favors unresolved targets over false confirmation and does not claim exhaustive PHP expression evaluation.
- Structural, default, FullValueFlow, and Base-disabled FullValueFlow tests cover differing/same-type arms, no default, subject assignments, condition side effects, field read/write owner and 1-based sites, and `calls`/`arg_of`/`returns_to` endpoints. Nested, default-first, and conditional-exit `switch` counterexamples passed without a further production change. PHP package statement coverage is 77.0%, below the 90% gate. Persisted PHP call/access facts change, so the extractor revision advances to 12.

## 2026-09-25 PHP fallback-order and switch-label effects

- A default arm written before later `match` conditions could falsely confirm a call against the pre-match receiver. All condition writes now conservatively clear receiver certainty at the fallback expression after the full match block has been scanned; branch-local return writes still remain local.
- `switch` case-label expressions may write a receiver before a later case or the default body is entered. Earlier labels and the current label now clear certainty at those sites; a default written before case labels is processed after the full switch block. The shared type environment remains the only authority for structural calls and value-flow call endpoints.
- Four-mode parser regressions and a reusable Phase 1–3 fixture cover these boundaries. A no-default `match` inside `try` also keeps catch/post-try calls unresolved; that negative test does not claim a precise exceptional-path type. The analysis revision advances from PHP 12 to 13 because persisted call and argument targets change. Precise PHP exception/early-exit path modeling and the 90% extractor gate remain open. No production file or package split was added.

## 2026-09-25 Cross-language coverage follow-up

- A non-short package-by-package statement-coverage pass measured all 11 extractors. C remains above 90%; the other ten remain below the 90% parser gate. The new C++ FullValueFlow member-update regression checks one read and one write per prefix/postfix update, raising C++ coverage from 74.3% to 74.9%.
- Nine previously uncovered public `Capabilities` methods now have exact declaration-contract tests. A Python Base-disabled FullValueFlow counterexample showed a missing simple `arg_of`; `flowSources` now skips simple roots only when BaseValueFlow actually collected facts. Python coverage moves from 71.4% to 71.9%, and its persisted facts require extractor revision 8. Broader language-specific uncovered branches remain open; no package splitting is part of this round.
## 2026-10-08 Parser overall plan baseline refresh

- Stage A of `docs/解析器整体完善实施计划.md` was executed with `GOCACHE=C:\ISEC\Deving\mgcodesec\gobuild`, `GOMODCACHE=C:\ISEC\Deving\mgcodesec\gomod`, CGO enabled, and the MinGW toolchain. All 11 language packages passed `go test -coverprofile ... -count=1`.
- Current statement coverage: C 90.1%, C++ 74.9%, C# 72.7%, Go 73.8%, Java 77.5%, JavaScript 75.6%, Kotlin 79.2%, PHP 77.5%, Python 71.9%, Rust 73.8%, and TypeScript 74.4%. The measurements match the previous recorded baseline; they are now confirmed with the fixed cache configuration.
- No parser implementation was changed in this baseline stage. D27 semantic status, per-language 90% coverage status, P0/P1 capability status, integration status, and package structure status remain independent gates.
- The next closed loop is PHP: first select one uncovered, behavior-bearing control-flow or exception branch from the coverage report, then run semantic, capability, coverage, and integration checks before moving to Kotlin.

## 2026-10-08 PHP switch return-arm coverage follow-up

- Added a three-mode regression for a `switch` case ending in `return`. The test verifies that the returning arm's `B` assignment does not leak into later reachable cases or the post-switch call; all three calls remain resolved to `A` with one-based sites and no duplicates.
- A precise post-switch assertion exposed a real join defect: the returning arm's `B` assignment made the reachable `A` call unresolved. The switch join now excludes arms ending in a direct `return`; `break` arms still participate. Persisted PHP call targets change, requiring extractor revision 14. The 90% gate and complex exception/control-flow paths remain open.

## 2026-10-08 PHP switch throw-arm coverage follow-up

- A three-mode red test showed that a `throw` expression wrapped in an `expression_statement` was not treated as a terminal switch arm. Terminal detection now unwraps that AST wrapper and treats `throw_expression` as both non-fall-through and unreachable at the post-switch join. PHP coverage and the 90% gate remain open.

## 2026-10-08 PHP conditional exit and indexed fixture follow-up

- A `switch` arm with a conditional `return` followed by a `B` assignment and fall-through keeps the next case and post-switch receiver unresolved; the independent default case retains its `A` type. Structural, default, FullValueFlow, and Base-disabled FullValueFlow tests pass without a production change.
- The shared receiver-flow PHP fixture now includes direct `return` and `throw` switch exits. Phase 1–3 tests verify the resulting `A.sink` calls and parameter targets; Memory/SQLite parity passes. PHP statement coverage remains 77.6%. Extractor revision stays at 15.

## 2026-10-08 PHP finally and attribute evidence follow-up

- A four-mode `try/catch/finally` regression confirms that mixed exceptional receiver paths stay unresolved in the try body, catch, finally, and following statement. The existing conservative type environment passed without a production change.
- A three-mode `AsEventListener(event: ...::class)` regression confirms one attribute edge and one event-consumption edge. Initial coverage showed the grammar's attribute arguments use the `parameters` field, so the structured argument path required a production fix rather than a fallback-only claim.
- PHP package tests and vet pass; statement coverage moves from 77.6% to 79.6%. Extractor revision advances to 16; the 90% and P0/P1 audit gates remain open.

## 2026-10-08 PHP attribute parameter field fix

- Red tests showed that the PHP grammar exposes attribute arguments through the `parameters` field. Reading that field fixes named `AsEventListener` event classes and Symfony `Route(path: ...)` values; the existing `arguments` lookup remains as a compatibility fallback. PHP extractor revision advances to 16 because persisted attribute facts change.

## 2026-10-08 PHP Symfony route method arrays

- Symfony `Route(methods: ['GET', 'POST'])` previously persisted the array source as one HTTP method and contract ID. Attribute parsing now retains the value AST; Symfony emits one route per literal method with method-specific node identity. Dynamic constants and interpolated methods do not create a false confirmed route. Default and FullValueFlow parser tests cover single, multiple, and unknown methods. The PHP 90% and P0/P1 gates remain open.

## 2026-10-08 PHP Symfony route path audit

- Confirmed that the existing AST path gate rejects class constants, concatenation, and interpolation while accepting a complete string literal. Added default and FullValueFlow regression coverage. No production fact changed, so extractor revision remains 17. Import alias consumption remains the next PHP P1 audit item.

## 2026-10-08 PHP Symfony Route import alias

- Route extraction now consumes existing PHP import binding facts for Symfony Route aliases. An unrelated import named `Route` or `WebRoute` does not create a Symfony route. This changes persisted route facts; PHP extractor revision advances to 18. The PHP coverage and broader P0/P1 gates remain open.

## 2026-10-08 PHP framework attribute aliases

- Symfony event and message attributes and Doctrine entity attributes now consume existing PHP import binding facts. Unrelated imports with matching short names do not create framework facts. Route recognition uses the same resolver. PHP extractor revision advances to 19 because persisted facts change. The PHP 90% coverage gate remains open.

## 2026-10-08 PHP framework target aliases

- Event, message, and observer class targets expressed as `Alias::class` now consume PHP import bindings; string arguments remain literal. Doctrine `Table` import aliases retain their explicit table name. Parser and Phase 1–3 indexer tests verify all four facts. PHP extractor revision advances to 20; the 90% coverage gate remains open.

## 2026-10-08 PHP Laravel route aliases and array handlers

- Laravel route recognition now consumes PHP import bindings for the facade. An unrelated imported `Route` no longer emits a Laravel route or suppresses its scoped call. The `[Controller::class, 'action']` handler form extracts the action from the second array element; dynamic actions stay unconfirmed. These persisted route facts advance the PHP extractor revision to 21. PHP coverage is 79.9%, below the 90% gate.

## 2026-10-08 PHP property reassignment and Laravel controller identity

- Constructor assignments with unknown right-hand types now remain in property evidence, preventing an earlier `new A()` assignment from confirming later `$this->property` calls. Laravel route handler metadata now keeps the imported controller's short type with its action (`UserController.index`); resource routes use the same qualification. This prevents a different same-file controller's `index` method from acquiring a false `provides` edge. Parser tests cover structural, base, full, and full-only flow; cross-file indexer and contracts resolver fixtures cover persisted facts. PHP extractor revision advances to 22; PHP package coverage is 80.2%. Full namespace collisions remain a separate resolver audit item.

## 2026-10-08 PHP route controller namespace identity

- Laravel route handlers now preserve the import-resolved controller namespace (for example, `App\Http\Controllers\UserController.index`). This removes the short-name collision across PHP namespaces. The cross-file fixture contains both intended and unrelated `UserController.index` methods; only the intended method provides the route after contract resolution. PHP extractor revision advances to 23 because persisted route facts change.

## 2026-10-08 PHP constructor receiver audit

- Added regression coverage for anonymous classes extending a named class, two namespaced classes sharing the same short name, and a constructor-assigned property holding a fully qualified class. Anonymous-class calls keep unknown receiver evidence; qualified and property calls resolve to the correct namespace. No production behavior changed. PHP package coverage is 80.4%; the 90% gate remains open.

## 2026-10-08 PHP single-language closure

- Audited PHP receiver identity, constructor property evidence, relative scoped calls, import aliases, Laravel/Symfony/ThinkPHP routes, framework attributes, and Base/Full-only value flow. Each confirmed defect has a focused regression and relevant Phase 1–3 fixture. Dynamic or conflicting evidence remains unresolved.
- ThinkPHP `Route::rule` now accepts only literal, valid HTTP method names; dynamic/invalid methods cannot create confirmed contracts. The parser and indexer assert independent GET/POST facts. PHP extractor revision advances to 31. PHP package coverage is 2276/2528 (90.032%).
- PHP remains at 25 hand-written production Go files. Per user scope, this package structure debt is retained; no split was performed. Cross-language D27 and other language coverage gates remain open.
- Final verification: parser and semantic complete non-short tests passed; codeindex's default 10-minute package timeout expired during its full indexer suite under concurrent load, and the complete indexer package passed on rerun with `-timeout=30m` (482 seconds). All other codeindex packages passed. Parser/codeindex `go vet`, formatting, and diff checks passed.
- Downstream mgsast complete test run passed all reported packages except `skills`: Windows refused to launch its generated test executable with `Access is denied`. A standalone `go test ./skills` reproduced the launch error; this is an environment execution failure, not a test assertion. The PHP closure relies on parser, codeindex, and semantic validation above.

## 2026-10-08 Kotlin single-language closure, first batch

- The refreshed Kotlin package baseline was 79.2%. Generic class and function parameters now emit bound metadata and separate `typed_as` facts, including `where` constraints. Signature metadata reads parameter names and return types from the AST, preserving generic commas and function-type parentheses; `vararg` arity is unbounded. Full and Full-only `when` expression provenance is covered.
- Spring mapping paths and entity table names now require static AST string literals. Dynamic expressions no longer become confirmed routes or table names; an explicit single `RequestMapping(method = RequestMethod.POST)` preserves POST while dynamic methods remain unconfirmed. Ktor interpolated paths no longer become partial confirmed routes. Field injection emits `consumes` from the owning type to the declared dependency type.
- Parser and Phase 1–3 indexer fixtures check persisted generic, signature, Spring/Ktor route, entity and injection facts. Kotlin extractor revision advances to 10. Follow-up tests now cover class and singleton `this` writes, unqualified field writes, local shadows, block expiry and multi-method `RequestMapping` contracts, including persisted GET/POST identities. Incomplete syntax does not invent Spring routes. Kotlin package coverage is 1911/2254 (84.8%), below the 90% gate by 118 covered statements; remaining P0/P1/D27 audits stay open. The package has not been split.
- Complete non-short parser, codeindex and semantic tests passed with the fixed Go caches before the final singleton `this` receiver refinement. Final-code Kotlin package and `kotlin-contracts` Phase 1–3 tests, focused parser/codeindex `go vet`, formatting and diff checks passed. Existing Kotlin receiver-flow backend parity remains covered by codeindex's full indexer suite.

## 2026-10-08 Kotlin single-language closure, final batch

- Bare class-field reads in local initializers, call arguments, assignment right-hand sides and returns now emit structural `reads` only when the lexical field remains visible. Class and singleton member assignments connect parameters to declared fields; fields connect to later locals in Base, Full and Full-only flow. Block-local shadows do not leak after scope exit.
- Named and unnamed companion objects now have distinct type nodes and `contains` edges from their owning classes. Partial AST, route method, reflection key, constant, inheritance and expression-source contracts have focused regressions. Removed the duplicate initializer scan and two unreachable textual/grammar fallbacks.
- Kotlin package coverage is 2034/2259 (90.0398%) using the fixed CGO/cache configuration. The `kotlin-contracts` fixture verifies field and companion facts through Phase 1–3, semantic execution and Memory/SQLite parity. Kotlin extractor revision advances to 11. The package remains at 24 production Go files under the user's no-splitting scope; no production Go file exceeds 400 lines.
- The final Kotlin graph query finds the persisted parameter→field→local value-flow path on both Memory and SQLite. Full non-short parser, codeindex, semantic, slogs and xcanvas tests, parser/codeindex `go vet`, and diff/format checks passed. The downstream mgsast suite found a PHP `shell_exec` audit expectation failure and a Windows `Access is denied` error launching `skills.test.exe`; the Kotlin audit case passed. These downstream issues remain open separately.

## 2026-10-09 Java single-language closure, in progress

- Java Spring route extraction now uses annotation AST and import identity, emits separate GET/POST route nodes, and rejects dynamic path or method expressions. Endpoint canonicalization preserves the qualified identity of distinct route events; the shared parser contract revision advances to 17. Java extractor revision advances to 8.
- Java callable receiver lookup now uses lexical declarations and class fields before flat type evidence. Full-only expression flow handles parenthesized, cast and ternary sources. Pub/sub facts are emitted from AST calls with per-call transport and method ownership, avoiding text matches in comments and same-line owner confusion.
- Focused parser tests cover signatures, generic interfaces, HTTP calls, routes, ORM, Temporal, field scope, calls and full flow. A same-line Kafka/Redis topic regression now uses source columns to keep distinct event identities. Phase 1–3 fixtures verify Spring route, scoped receiver and topic facts; Spring GET/POST providers match on Memory and SQLite with semantic phase enabled. Java extractor revision advances to 9. Java package coverage is 85.9%, below the 90% gate; P0/P1 and D27 remain open. The existing 33 production files were not split under the user's scope.
- Final-code non-short parser and codeindex `go test ./... -count=1`, relevant `go vet`, formatting and diff checks pass. The downstream mgsast SQLite audit regression passes; the Windows `skills.test.exe` launch remains blocked before test execution.

## 2026-10-09 Java method identity and HTTP response classification

- Methods and constructors now deduplicate by AST declaration position. Previously a file-wide name key omitted `Beta.ping`, overloaded methods and secondary constructors; the Phase 1–3 scoped receiver fixture now resolves both Alpha and Beta targets. This avoids changing the common emitter's identity contract.
- Java HTTP response classification now requires an explicit Spring import or fully qualified `ResponseEntity` receiver chain for `ok`, `status` and `body`; ordinary same-name calls and a local class named `ResponseEntity` no longer gain `response_encode`. Parser and indexer fixtures verify both positive and negative facts. Java extractor revision advances to 12 for changed persisted nodes and edge metadata.
- Java package coverage is 85.8% after these changes. The 90% gate and remaining P0/P1/D27 audit stay open; no package splitting was performed.
- Final-code parser and codeindex non-short `go test ./... -count=1` pass. Java and related indexer `go vet`, formatting, and diff checks pass. Next Java batch should test field index ownership, parameter shape, and imported type shadowing before changing more production logic.

## 2026-10-09 Java shadowing, nested fields, and parameter dimensions

- An imported Spring `ResponseEntity` no longer overrides a same-named parameter, local, or field when classifying response calls. The Base, Full, and Full-only paths share the lexical flow scope; Phase 1–3 retains the positive Spring category and rejects a shadowed argument.
- Same-name nested classes retain separate type nodes. Field receiver types and direct `this` fields use the enclosing AST class; member edges use the real class column instead of zero. Parser and Phase 1–3 regressions check both nested owners. Java trailing parameter dimensions such as `String names[]` are preserved in declared type metadata and shared flow type extraction.
- Java extractor revision advances to 14 for changed persisted type and edge facts. Package coverage remains 85.8%, below the 90% gate. Existing 33 production files remain unsplit under the agreed scope.
- Final-code parser and codeindex complete non-short `go test ./... -count=1`, related `go vet`, formatting, and diff checks pass. The next batch will audit reflection calls, interface inheritance names, and object-creation bindings using failing semantic examples before implementation.

## 2026-10-09 Java reflection receiver and qualified interfaces

- File-level `var` inference now reads only each declarator's direct constructor initializer. It no longer borrows a nested `new Worker()` from a factory argument; parser and type-environment regressions cover direct and nested forms.
- Reflection `type_lookup` now requires `Class.forName` or `java.lang.Class.forName` with no conflicting lexical value, import, or same-file type binding; ordinary receivers and shadowing `Class` symbols remain regular calls. Qualified `implements` and `extends` targets retain full package identity, including generic interfaces, instead of collapsing distinct simple names.
- Java extractor revision advances to 15 because persisted call and inheritance facts change. The Phase 1–3 fixture checks the ordinary call and qualified inheritance targets; unresolved reflection evidence is checked at parser level. Java package coverage is 86.4%, below the 90% gate. Package splitting remains outside the agreed scope.

## 2026-10-09 Java constructed field receiver

- A direct `new Box().x` field read previously had no structural `reads` edge. The structural resolver and FullValueFlow now share the constructor AST type evidence; tests verify owner, exact field identity, Full-only `arg_of`, and no same-name `Other.x` confusion.
- Phase 1–3 fixture confirms the persisted `reads` edge. Java extractor revision advances to 16. Java package coverage remains 86.4%, below the 90% gate; D27 and the Java language closure remain open. Package splitting remains outside scope.

## 2026-10-09 Java enhanced-for value binding

- Full-only value flow omitted the enhanced `for` element binding. The walker now visits the collection expression before declaring the element, then removes that binding after the body. A shadowing regression checks `Box.x` inside the loop and restored `Other.x` afterward.
- Parser Full-only emits the two expected `arg_of` sources. The indexer test helper initially registered default parser options, so its reported absence of persisted `arg_of` was a test setup error. With options propagated, Phase 1–3 preserves both `reads` and `arg_of` in in-process and crash-isolated runs. Java extractor revision advances to 17 because loop-local nodes and flow facts change. Coverage is 86.5%, below 90%; D27 remains open.

## 2026-10-09 Java same-line value-flow calls

- Base and Full previously matched completed calls by caller, callee and line only. A complete `sink(x)` suppressed the separate `sink(x + 1)` on the same line. The shared fact builder now offers exact-column completion lookup, used by Java call and direct call-result handling; the existing line-only API remains available to other languages.
- Parser Full and Full-only tests require one `x` and one literal `1` source at the second callsite. A Phase 1–3 fixture verifies the parameter flow at columns 21 and 30. Java extractor revision advances to 18 because persisted `arg_of` facts change. Java coverage remains 86.5%, below the 90% gate; D27 remains open.

## 2026-10-09 Java trailing return dimensions

- Java permits array dimensions after method parameters, such as `String names()[]`. Return extraction previously read only the leading type field. Method and interface declarations now append the AST `dimensions` field to return metadata and type slots.
- Parser tests cover one and two trailing dimensions; a Phase 1–3 fixture verifies stored method return types. Java extractor revision advances to 19 because persisted method facts change. The 90% coverage gate and D27 remain open; no package split is included.

## 2026-10-09 Java inherited field access

- Direct `this.x` access in a subclass previously looked up only the subclass field index, omitting a field declared by a same-file superclass. The structural and FullValueFlow paths now share an AST lookup for one unambiguous top-level parent class. A field declared by the subclass keeps precedence; external or ambiguous parent evidence stays unresolved.
- Parser regressions cover nested same-name classes, inherited reads/writes, Full-only `arg_of`, and subclass field shadowing. A Phase 1–3 fixture checks persisted `Base.x` and its argument source. Java extractor revision advances to 20 because field and flow facts change. D27 and the Java 90% gate remain open; no package split is included.

## 2026-10-09 Java cross-file inherited field access

- For an unresolved `this.x` under an explicit direct `extends`, the extractor now preserves read/write facts with the superclass syntax. It does not guess a field target from a matching name. Both same-file lookup and cross-file graph resolution reject private superclass fields. The resolver binds only when a same-package parent type and its non-private `member_of` field are unique; qualified external parents remain unresolved. The cross-file fixture includes an unrelated `Other.x` and a private superclass field to guard against unsafe resolution.
- Java extractor revision advances to 21 and resolver rule revision to 15 because persisted field facts and target decisions change. Java coverage remains 86.5%; D27 and the 90% gate remain open. No package split is included.

## 2026-10-09 Java HTTP call evidence

- HTTP semantic categories now require a lexical receiver type and an exact servlet or client import, or an exact fully qualified type. Similar variable names and unqualified `setStatus` no longer create HTTP facts. ResponseEntity retains its separate import and shadow checks.
- Full-only `arg_of` now carries the same semantic category as the Base call fact. Parser tests cover positive and negative calls in default, Full, and Full-only modes; the Phase 1-3 fixture confirms persisted categories. Java extractor revision advances to 23. Coverage is 86.6%; the 90% gate and D27 remain open. No package split is included.

## 2026-10-09 Java multilevel inherited field flow

- Same-file AST lookup and cross-file graph resolution now follow a bounded, cycle-checked superclass chain and select the nearest declaration. A private intermediate declaration blocks confirmation; unrelated same-name fields cannot substitute for a missing ancestor. Qualified/imported external parents remain unresolved.
- Full-only field arguments with cross-file ancestors carry an unresolved field source whose type evidence names the direct parent. Pending dataflow resolution reuses the exact inheritance lookup before any name fallback. Parser and Phase 1–3 tests cover grandparent, middle-class shadowing, and private intermediate fields. Java extractor revision advances to 22 and resolver rule revision to 16. Coverage is 86.4%; D27 and the 90% gate remain open.
- Final parser and codeindex non-short `go test ./... -count=1`, related `go vet`, formatting, and diff checks passed. The cross-file index regressions each run in under one second and remain ordinary correctness tests.

## 2026-10-09 Java chained field receivers

- `h.box.x` and `h.box.send()` now follow the declared type of each field hop from the lexical `Holder h` parameter. Structural `reads`, Full/Full-only `arg_of`, and call receiver metadata share this type chain; an unknown hop is not borrowed from an unrelated `Box` declaration.
- Parser and Phase 1–3 index tests cover the exact `Box.x` field and `Box` call receiver, including `this.holder.box`, `new Holder().box`, and an unknown field type. Java extractor revision advances to 24. Java package coverage is 86.5%; the independent 90% gate and D27 remain open. No package split.

## 2026-10-09 Java method-return receiver chains

- A call result such as `makeHolder().box.x` now uses the unique same-class method declaration with matching arity to establish `Holder`, then follows declared field types. A typed cross-class receiver such as `supplier.makeHolder()` selects the unique local declaration of `Supplier`; it cannot borrow an unrelated same-name method. The same evidence feeds structural `reads`, Full-only `arg_of`, and the `send()` call receiver. Different-arity overloads select distinct results; a parameter named like a class field keeps its own type.
- `Runtime.getRuntime().exec()` retains the existing static-chain fallback after a full Java package regression exposed its loss. Phase 1–3 indexing confirms the new field, argument, and call facts. Java extractor revision advances to 25; coverage remains 86.5%, below the independent 90% gate. D27 remains open, and no package split is included.

## 2026-10-09 Java same-arity method return evidence

- When several methods share a name and argument count, a return type is selected only if every argument has an exact AST-backed type and exactly one overload matches. String, integer/long, boolean, direct constructor, typed identifier, and parenthesized identifier cases have precise field-read tests. Unknown or nonexact argument types do not confirm a return type.
- Phase 1–3 verifies separate same-arity overload fields. A two-file fixture confirms that `supplier.makeHolder()` resolves to the external declaration without borrowing a same-name local method. Its subsequent `.box.x` read, argument source, and `.send()` receiver remain absent or unresolved: preserving and resolving that cross-file chain is a separate open gap. Java extractor revision advances to 26; coverage is 86.6%, still below 90%. D27 remains open; no package split.

## 2026-10-09 Java cross-file return chain closure

- The parser now preserves an exact call site and intervening field path on unresolved method-return receiver facts. The resolver follows a uniquely resolved method, its declared return type, and declared field members in the same graph scope; missing or ambiguous declarations stay unresolved. Structural reads/writes, calls, and Base/Full/Full-only `arg_of` share this evidence. Same-line calls retain distinct source columns. The Phase 1–3 `java-chain` fixture checks positive and negative cases, source positions, and Memory/SQLite parity; private cross-file methods stay unresolved.
- Java extractor revision 27 and resolver rule revision 18 invalidate old graphs after the persisted fact and resolution changes. FullValueFlow's Base-complete call-result lookup now includes argument count, matching the ID emitted by BaseValueFlow; extractor revision 28 covers this final correction. `@Bean` provider direction, marker Spring routes, Javadoc attachment, generic `var` receivers, overload evidence, and Temporal names have exact tests. Java package coverage is 2580/2866 (90.02%). The Java semantic, coverage, and Phase 1–3 gates are satisfied; D27 across all languages and the preexisting package file-count exception remain open. No package split was performed.

## 2026-10-09 Python destructuring field writes

- A Python attribute on the left of a tuple/list assignment or a `for` target was incorrectly emitted as `reads`, because the structural access classifier inspected only its immediate parent. It now follows only destructuring wrappers to the assignment or loop target; an inner attribute used as a receiver remains a read.
- Parser regressions cover tuple and list targets, nested receiver reads, source columns, and structural/default/FullValueFlow/Full-only configurations. A Phase 1–3 fixture confirms persisted writes for the tuple target. Python extractor revision advances from 8 to 9 because persisted edge directions change.
- A second red test showed that the outer function's flow walker descended into a nested function and emitted a duplicate `arg_of` with the outer owner. The walker now stops at nested functions, classes, and lambdas; the nested function is handled by its own indexed body. Default, FullValueFlow, Full-only, and Phase 1–3 tests verify one inner-owned argument. The same extractor revision 9 covers both persisted fact corrections.
- Python package coverage is 72.6%, below the independent 90% gate. Lambda flow ownership, broader FullValueFlow branches, and P0/P1 evidence remain for the next Python batch; this change does not close cross-language D27. Existing package structure remains unsplit.
## 2026-10-09 Python lambda field identity and conditional flow

- Two lambda expressions on one source line previously shared one closure ID because the node identity omitted its source column. Their attribute reads were attributed to the enclosing method. Closure nodes now retain distinct 1-based columns; structural field traversal skips lambda bodies, and the closure stage emits each lambda's own field reads. A lambda parameter named `self` or `cls` prevents inheritance of the enclosing method receiver type. Lambda default arguments execute in the defining callable: tests distinguish method defaults from nested lambda defaults and assign their field reads to that enclosing owner. Parser and Phase 1–3 tests assert owners, targets, and source positions.
- Tree-sitter Python 0.25 exposes `conditional_expression` as three named children without `consequence` or `alternative` fields. FullValueFlow previously dropped all argument sources for `(x + 1) if flag else 2`. It now reads the result arms at child positions 0 and 2, excluding the condition; Full-only parser and Phase 1–3 tests confirm `x`, `1`, and `2` as independent `arg_of` sources.
- Python extractor revision advances from 9 to 10 because persisted closure identities, access owners, and full-flow facts change. Package coverage is 74.8%, still below 90%. Lambda-contained calls and value flow, other callable ownership boundaries, and P0/P1 evidence remain open. The package is not split.

## 2026-10-09 Python lambda call and flow ownership

- Calls inside same-line lambdas previously belonged to the enclosing function while their argument flow was absent. Closure identities and parameter nodes are now emitted during node extraction, before the calls stage. The closures stage still emits captures and body field reads. Parameter nodes are necessary for canonical persisted `arg_of` sources; Phase 1–3 initially rejected the file until they were added.
- Base, FullValueFlow, and Full-only now walk lambda bodies as independent callable scopes. FullValueFlow candidate selection treats each closure separately from its enclosing function. Lambda default expressions run in the defining callable and keep its call and argument ownership. Tests assert exact columns, owners, slots, counts, and a Phase 1–3 persisted call/argument path.
- Python extractor revision advances from 10 to 11. Package coverage is 75.3%; the 90% gate, other callable boundaries, P0/P1 audit, and cross-language D27 remain open. No package split was performed.

## 2026-10-09 Python lambda returns and comprehension scope

- Expression-bodied lambdas previously emitted no return flow. They now use the same return-fact path as explicit returns: Base covers direct parameter values, while FullValueFlow covers complex expressions and Full-only remains independent. A nested lambda expression returns the inner closure node rather than leaking the inner body's parameter as an outer return source.
- Comprehension value flow previously scanned all children, treating iterable and filter calls as result values and borrowing an outer same-name parameter for a locally bound iteration variable. It now takes the grammar's `body` field and temporarily shadows bound names while resolving that body. Unknown element flow stays unresolved rather than borrowing the outer binding. Phase 1–3 verifies a lambda return and a comprehension argument.
- Python extractor revision advances from 11 to 12. Package coverage is 75.8%, below 90%. Generator execution timing, broader nested scope cases, P0/P1 evidence, and cross-language D27 remain open; no package split.

## 2026-10-09 Python generator execution ownership

- A generator expression previously had no callable identity, so calls in its deferred body belonged to the enclosing function. Generator expressions now have source-positioned closure nodes during node extraction. The first `for` iterable executes in the defining callable; the value body and later clauses belong to the generator. A generator expression itself is a closure-valued flow source, while a locally bound iteration variable cannot borrow an outer same-name parameter.
- Structural field reads follow the same execution boundary, including generators inside lambda bodies. The lambda emits the eager first-iterable read, and the generator emits its deferred value read exactly once. Parser tests cover default, FullValueFlow, Full-only, and nested closure ownership; Phase 1–3 confirms persisted call owners and no borrowed argument source.
- Python extractor revision advances from 12 to 13. Package coverage is 76.4%; the 90% target, deeper generator scope and capture evidence, P0/P1 audit, and cross-language D27 remain open. Later `for`/`if` clause calls have a separate deferred-owner regression. No package split.

## 2026-10-09 Python generator captures and parameter flow

- Generator captures now come from the deferred value body and later clauses. Iteration targets are excluded; the first iterable executes in the defining callable and is not captured by the generator. An enclosing lambda traverses only that eager iterable when collecting its own captures. Exact tests distinguish `factor`/`others` from `item`/`items` and nested lambda capture ownership.
- Full-only generator value flow may use a canonical enclosing parameter when its declaration is visible and no generator iteration target shadows it. Other unproven bindings remain unresolved. Phase 1–3 confirms `factor` and literal `1` as separate argument sources for a generator-owned call.
- Python extractor revision advances from 13 to 14; package coverage is 76.9%. Local assignment capture, deeper nested generator bindings, P0/P1 audit, 90% coverage, and cross-language D27 remain open. No package split.

## 2026-10-09 Python generator direct local flow

- Full-only generator flow can reuse one direct enclosing assignment before generator creation. The source uses the canonical local node. Conditional, repeated, and later assignments are not promoted to a definite source; their names also block fallback to an outer parameter. Iteration targets remain isolated.
- Parser and Phase 1–3 tests cover the definite and ambiguous paths. Python extractor revision advances from 14 to 15; package coverage is 77.1%. Deeper nested bindings, P0/P1, the 90% target, and cross-language D27 remain open. No package split.

## 2026-10-09 Python language closure

- Python call, type, and framework facts now keep conservative identities: dynamic calls retain normalized key evidence; FastAPI `Depends` requires import identity and accepts the explicit `dependency` keyword; PEP 695 bounds, optional/union type references, qualified exceptions, and Windows relative imports have focused contracts. Awaiting an existing task no longer creates a spawn edge.
- PubSub and environment key extraction use executable AST nodes. Unknown, interpolated, or compound topics and config keys do not become confirmed events; repeated call sites retain their owner and location. Module-aliased `os` reads work unless the alias is locally shadowed; string and comment text does not create config facts. Dynamic ORM table declarations do not fall back to convention names.
- Default, FullValueFlow, and Full-only tests cover ownership and source propagation. The Python package reaches 90.1% statement coverage with fixed CGO and Go caches. The `receiver-flow/python` Phase 1–3 fixture checks persisted async, generic, config, PubSub, and dynamic call facts. Python extractor revision 18 invalidates earlier graph facts. Cross-language D27 and the pre-existing 27-file Python package structure remain separate open items; this batch does not split packages.

## 2026-10-09 JavaScript dynamic call key evidence

- A computed call with a variable key, such as `obj[key]()`, no longer labels that key as a constant. Only string literal keys receive literal evidence; unresolved expressions retain unknown key evidence. This prevents the downstream speculative resolver from treating an unrelated same-named constant as proof of the runtime key.
- Base and FullValueFlow parser tests and the `receiver-flow/javascript` Phase 1–3 fixture verify key kind, call position, and unresolved target. JavaScript extractor revision 7 invalidates earlier dynamic-call facts. Package coverage is 76.0%; the broader JavaScript semantic and 90% coverage gates remain open. No package split.

## 2026-10-10 JavaScript language closure

- Callable identity, lexical receiver evidence, imports, framework routes and value flow now have exact owner, endpoint, position and unresolved-target contracts. Single-parameter arrows retain signature and argument flow; nested conditional assignments invalidate outer receiver certainty; `new Box` has zero arity; quoted import names use the AST `name` and `alias` fields. Full mode no longer duplicates a Base return fact. Unsupported dynamic keys and route templates remain unconfirmed.
- The JavaScript root package reaches 1595/1772 statements (90.0113%); `routing` reaches 90.1%. Focused tests cover Default, FullValueFlow and Full-only modes. The `receiver-flow/javascript` Phase 1–3 fixture checks persisted arrow arguments and constructor arity, including Memory/SQLite parity. JavaScript extractor revision 9 and import semantics revision 3 invalidate older facts. The root package remains at 15 production files; no package split was performed. Cross-language D27 remains open.
- Full non-short `parser go test ./... -count=1`, `codeindex go test ./analysiscontract ./indexer -count=1`, and targeted `go vet` pass with the fixed CGO and Go caches. JavaScript single-language semantic, coverage and integration gates are complete; package structure and other-language D27 work remain separate.
## 2026-10-10 TypeScript TypeORM entity evidence

- The TypeORM model detector was not called by the extraction pipeline. Class processing now emits a table node and `models_table` only when the decorator local name binds to `Entity` from `typeorm`. Static string and object names, import aliases, and no-argument naming have parser regressions; unrelated imports and dynamic names do not create a confirmed table. No-argument names follow TypeORM's default snake_case strategy instead of the dormant GORM-style pluralizer.
- A Phase 1–3 indexer regression checks the persisted table edge and excludes a same-name local decorator. A separate red/green regression found that qualified `ext.Base` heritage borrowed a same-file `Base`; the unresolved edge now retains the qualifier. TypeScript extractor revision advances from 7 to 9 for these persisted fact changes. Package coverage is 76.6%, below the independent 90% gate. TypeScript P0/P1, D27, and full single-language integration remain open; no package split was performed.
## 2026-10-10 TypeScript JSX ownership and Full-only flow

- FullValueFlow previously skipped direct identifier, member and parenthesized roots even when BaseValueFlow was disabled. It now skips Base-owned simple roots only after Base fact collection actually ran. A Full-only argument regression checks the canonical `input -> sink` source.
- The dormant TSX JSX emitter now runs during the framework stage. It stops at nested callable boundaries, so `Page` renders `Header` while its nested `Inner` renders `Badge`. Parser and Phase 1–3 fixture tests check ownership, intrinsic tag filtering, source lines, and persisted Full-only arguments.
- A realistic multiline `@Model` plus `export class` fixture exposed decorators stored under `export_statement`; class decorator lookup now reads that AST parent. TypeORM and TSX indexer tests use shared `vulndemo/others` fixtures. TypeScript extractor revision advances to 10 because persisted model, render and dataflow facts change. Package coverage is 77.8%, below 90%; P0/P1 and D27 remain open. No package split was performed.
- Final non-short `parser go test ./... -count=1`, `codeindex go test ./analysiscontract ./indexer -count=1 -timeout=30m`, targeted `go vet`, formatting and diff checks pass with fixed CGO and Go caches.

## 2026-10-10 TypeScript same-line call identity

- Two calls to the same callee on one line previously merged their BaseValueFlow call facts and collapsed identical `arg_of` endpoints into one edge with unknown source column. The Base and Full passes now use the AST call column for exact call-site identity and preserve it on argument edges. A parser regression checks both columns; a `vulndemo/others/typescript-render-flow` Phase 1–3 regression checks persistence.
- TypeScript extractor revision advances to 11 for changed persisted argument facts. Package coverage remains 77.8%, below 90%; closure calls, member reads/writes, import consumption, P0/P1 and cross-language D27 remain open. No package split was performed.
- Full non-short `parser go test ./... -count=1`, `codeindex go test ./analysiscontract ./indexer -count=1 -timeout=30m`, targeted `go vet`, formatting and diff checks pass with the fixed CGO and Go caches.

## 2026-10-10 TypeScript captured fields and import shadowing

- Same-line closure and outer function field reads/writes and field-to-argument facts now use the AST callable owner; visible outer parameter types seed closure field resolution. Parser default/full/full-only and Phase 1–3 regressions cover distinct owners and call sites.
- Direct, constructor, and namespace member calls consume import bindings only when the import remains lexically visible. A parser regression checks shadowed and unshadowed calls; the index fixture checks persisted direct and member calls.
- TypeScript extractor revision advances to 13. Package coverage is 78.6%; the 90% goal and remaining P0/P1/D27 audit are open. No package split was performed.

## 2026-10-10 TypeScript callable, framework, and event facts

- Same-line field facts and `arg_of` now retain the nearest callable owner. Captured outer parameter and local types seed arrow field resolution, while shadowed and future declarations stay unresolved. Direct, member and constructor calls respect visible import bindings; the resolver accepts only same-file or exact imported constructor candidates. Wrapped calls, object arrow parameters, NestJS routes/providers, JSX, TypeORM, WebSocket/config call locations and multi-target heritage have parser or Phase 1–3 regressions.
- Fastify unnamed default and CommonJS function exports now produce plugin facts. Pub/Sub facts are derived from AST calls, with exact callable owner, static topic and receiver transport; Kafka and Redis sharing a topic retain distinct event identities. The shared semantic contract permits closures to emit or subscribe, as required for callable-owned event facts. Destructured parameters and locals, and nested local function names, no longer appear as false arrow captures.
- TypeScript extractor revision 14, parser contract revision 18 and resolver rule revision 19 invalidate changed persisted facts. Existing TypeScript package structure is retained; coverage and the remaining P0/P1/D27 audit are independent open gates.

## 2026-10-10 TypeScript closure call ownership

- Call edges inside named arrow functions previously used the emitted function ID while field and flow facts used the canonical closure ID. Closure identities now exist before the call stage; ownership and captures remain in the closure stage. Calls resolve their nearest callable AST ancestor, preventing same-line calls in the enclosing function from borrowing the arrow owner.
- Parser regressions cover default/full modes, multiline and same-line calls, including a preceding function. The `typescript-render-flow` Phase 1–3 fixture checks persisted owners. TypeScript extractor revision advances to 12 for changed call facts. Coverage is 77.9%; member reads/writes, import consumption, P0/P1, 90% and cross-language D27 remain open. No package split was performed.
- Full non-short `parser go test ./... -count=1`, `codeindex go test ./analysiscontract ./indexer -count=1 -timeout=30m`, targeted `go vet`, formatting and diff checks pass with the fixed CGO and Go caches.

## 2026-10-10 TypeScript object route evidence

- Fastify and Hapi object routes previously matched `url`, `path`, and `method` text inside comments or dynamic expressions, and could borrow an object from a second call argument. Both now read exact AST fields from the first argument and accept only complete static strings, interpolation-free templates or static arrays of methods. Hapi additionally requires a server variable created by an imported Hapi factory, so an unrelated object's `route` method cannot generate Hapi facts. Dead regex route-handler parsing was removed.
- Parser regressions cover comment and dynamic-value false positives, multi-method routes, and unrelated receivers. `typescript-render-flow` fixtures check Phase 1–3 persisted facts. TypeScript extractor revision advances to 15. Package coverage is 85.1%, below the 90% gate; remaining P0/P1/D27 checks and the existing package structure exception stay open.

## 2026-10-10 TypeScript index signature endpoint

- Index signatures and interface properties previously emitted `member_of` targets synthesized from the member line rather than the enclosing type node. Constructor parameter properties, ordinary fields and methods could also borrow an earlier same-name class; duplicate-name methods could be dropped by coarse deduplication. All now use exact emitted AST container IDs, and methods deduplicate by declaration position. Parser and Phase 1–3 regressions cover same-line classes, interfaces and scoped duplicate names. TypeScript extractor revision advances to 16; the 90% coverage and remaining semantic gates stay open.

## 2026-10-10 TypeScript closure catch scope and Fastify prefix

- A catch parameter inside an arrow function previously generated a false capture of an outer same-name parameter. Capture analysis now checks the enclosing catch binding only for identifiers inside that clause; a use after catch still captures the outer value.
- Fastify `register(plugin, {prefix})` was incorrectly applied to subsequent parent-instance routes. The route extractor now leaves parent paths unchanged and retains the plugin mount fact for cross-file prefix propagation, consistent with Fastify's plugin scope. Parser and Phase 1–3 fixtures cover the parent route. TypeScript extractor revision advances to 17. Coverage and the remaining semantic gates stay open.

## 2026-10-10 TypeScript Fastify factory and plugin evidence

- Commented imports, factory assignments, plugin exports and direct `get/post` calls previously created false Fastify routes or router facts. Receiver, export, mount and direct-call detection now use AST evidence; mounts require a static prefix. Unnamed ESM arrow plugins using a parameter other than `fastify` now emit their route and export facts. Parser and Phase 1–3 regressions cover positive and negative forms. TypeScript extractor revision advances to 18; 90% coverage and remaining P0/P1/D27 checks stay open.

## 2026-10-10 TypeScript Fastify factory forms

- Fastify's documented named import, namespace import and CommonJS `require` factory forms now establish route receiver evidence. Parser and Phase 1–3 fixtures cover all three; unrelated imports do not establish a receiver. TypeScript extractor revision advances to 19. The 90% coverage and remaining semantic gates stay open.

## 2026-10-10 TypeScript scoped calls and executable routes

- Fastify CommonJS alias shadowing no longer creates a false route. Typed calls use the visible binding and enclosing class field; same-name locals in different functions remain distinct. Anonymous function expressions own their calls, captures and basic/full value-flow facts.
- Express routes and mounts require a real AST call, a static path and an unshadowed factory receiver. Parser and Phase 1–3 fixtures cover the changes. Extractor revision is 28. Latest TypeScript package coverage is 86.5%; 90% and the remaining P0/P1/D27 audit stay open. No package split was made.

## 2026-10-10 TypeScript conditional receiver evidence

- A declared receiver may change before a call. Calls after a possible assignment now retain explicit varying-receiver evidence instead of a single type. This prevents Phase 1–3 constructor inference from resolving a conditional `Alpha`/`Beta` receiver to one class. Parser and indexer regressions cover the branch; TypeScript extractor revision advances to 29. Coverage is 86.7%, so the 90% and remaining semantic gates remain open.
- The same conditional reassignment also affected structural `reads`: `item.value` after the branch previously resolved to the declared `Alpha.value`. Field access now withholds a definite target after a prior write while preserving the proven access before it. Default, FullValueFlow and Phase 1–3 regressions cover the boundary. Extractor revision advances to 30.
- A nested arrow previously borrowed the captured variable's original type after a possible write in its enclosing function. Receiver invalidation now follows callable ancestors until the captured binding and keeps a shadowing arrow parameter independent. `CapturedReceiver.ts` verifies unresolved indexed calls/reads and a resolved shadowed field. Extractor revision advances to 31.
- `this.service` could likewise be overwritten conditionally while a later method call retained the declared property type. Receiver invalidation now recognizes exact member assignments; the call before a write retains its type, and the later call stays unresolved. `ReassignedClassField.ts` covers Phase 1–3. Extractor revision advances to 32.
- A nested `let` reassignment no longer invalidates an outer binding with the same name; a nested `var` write still invalidates its function-scoped binding. Parser default/full and indexed `ScopedCalls.ts` regressions cover the distinction. Extractor revision advances to 33. TypeScript coverage remains 86.8%; semantic and 90% gates remain open.
- A completed immediately invoked arrow/function expression can write a captured receiver before the next call. That write now invalidates the old receiver type; an uncalled closure leaves it intact. Parser and indexed `ScopedCalls.ts` regressions cover this boundary. Extractor revision advances to 34.
- A local `const` arrow/function invoked by a direct statement before the next receiver call now carries its captured write into receiver evidence. Uncalled local closures still leave the declared type intact. Extractor revision advances to 35; indirect or conditional invocation remains for later audit.
- A direct local `const` closure call inside a conditional branch now also invalidates the single receiver type, while a same-name closure in a nested lexical block does not. Default, FullValueFlow, Full-only and indexed `ScopedCalls.ts` regressions cover the boundary. Extractor revision advances to 36; indirect invocation remains open.
- Immutable same-block aliases of a local closure now carry its captured write when invoked before the receiver call. Alias chains and conditional invocation retain the may-vary boundary; uncalled and lexically shadowed aliases leave the outer type intact. Default/FullValueFlow and indexed regressions cover this bounded alias case. Extractor revision advances to 37. Complete parser tests, targeted codeindex tests and TypeScript vet pass; package coverage remains 86.8%. Mutable aliases, cross-scope propagation and the 90% gate remain open.
- Named `Inject` and `UseGuards` imports aliased from `@nestjs/common` now emit NestJS consumer and dispatch facts; identically named aliases from other modules do not. Parser and Phase 1–3 regressions cover both. Extractor revision advances to 38. TypeScript package coverage remains below 90%; remaining P0/P1 audit stays open.
- A same-block `let` alias of a closure now carries its captured receiver write when directly called before a receiver access. A reassignment before that call prevents attribution to the original closure. Parser and indexed `MutableAlias.ts` regressions cover the distinction. Extractor revision advances to 39; cross-scope aliases and the 90% gate remain open.
- A closure alias declared in a nested lexical block now carries a captured write when directly invoked there; a changed nested alias does not. Parser and indexed `NestedAlias.ts` regressions cover the bounded cross-block case. Extractor revision advances to 40; deeper alias chains and the 90% gate remain open.
- NestJS WebSocket gateway namespaces and subscribed message names now require complete static literals before a route event is emitted. Dynamic shorthand/quoted namespaces and identifier message names no longer persist invented paths; quoted static namespace keys remain supported. Parser and indexed `WebSocketDynamic.ts` regressions cover the boundary. Extractor revision advances to 41; TypeScript package coverage is 87.0%, and the 90% and remaining P0/P1 gates stay open.
- Nested TypeScript lexical blocks now resolve directly invoked closure alias chains at each declaration site. A catch parameter, loop binding, or reassigned alias with the same name does not trigger the outer closure's captured write. Default, FullValueFlow, Full-only, and indexed `DeepAlias.ts` regressions cover these boundaries. Extractor revision advances to 42; package coverage is 86.9%, and the 90% and remaining P0/P1 gates stay open.
- TypeScript calls through `this.field` inside an ordinary nested function no longer borrow the enclosing class field type; arrows retain lexical `this`. Parser default, FullValueFlow, Full-only and indexed `DynamicThis.ts` regressions cover both. Extractor revision advances to 43; package coverage remains 86.9%, and the 90% and remaining P0/P1 gates stay open.
- TypeScript static methods now use only static class fields for `this.field` call types, while instance methods use instance fields. Cross-side accesses remain unresolved rather than borrowing the other field type. Parser and indexed `StaticThis.ts` regressions cover the four cases; extractor revision advances to 44. Complete parser tests, targeted codeindex tests and related vet pass. Coverage is 87.0%; the 90% and remaining P0/P1 gates stay open.
- Fastify CommonJS plugin mounts now require an unshadowed `require` binding. A parameter or local binding named `require` no longer creates a false router mount. Parser and indexed `FastifyRequireShadow.ts` regressions cover the boundary; extractor revision advances to 45.
- NestJS decorator dispatch and dynamic module provider facts now belong to the nearest enclosing class, including classes nested inside methods. Parser and indexed `NestedNestClass.ts` regressions cover both. Extractor revision advances to 46.
- NestJS dynamic module providers now recognize exact quoted static object keys such as `'providers'`, `'provide'`, and `'useClass'`. The same nested-class fixture verifies persistence. Extractor revision advances to 47; TypeScript coverage is 87.1%, so the 90% and remaining P0/P1 gates stay open.
- Express CommonJS factory detection now requires an unshadowed `require` binding. A local loader parameter no longer generates a false route; parser and indexed `ExpressRequireShadow.ts` regressions cover both the shadowed and global calls. Extractor revision advances to 48; package coverage is 87.2%.
- A bare arrow parameter (`item => ...`) is now represented in callable arity, signature metadata, `Param`/`param_of`, and argument value flow. The AST uses the singular `parameter` field for this syntax. Named arrows and closure flow reuse an existing parameter at the same source position so a rest parameter has one owner even when destructuring changes the flow slot count. Default, FullValueFlow, Full-only, existing destructuring, and indexed `BareArrow.ts` regressions verify the boundary. Extractor revision advances to 49; package coverage is 87.3%.
- Expression-body arrows now emit an implicit return value-flow fact through the same return-expression path as explicit `return`. This covers Base, FullValueFlow, and Full-only without adding structural flow edges. `BareArrow.ts` verifies the persisted parameter-to-function edge. Extractor revision advances to 50; TypeScript coverage remains 87.3%, with the 90% and P0/P1 gates open.
- Nested callback and object-property expression-body arrows now have exact regression assertions for parameter and call returns, including one edge per source, closure ownership, and Full-only candidate filtering. Current production behavior passes these checks without a further change; coverage remains 87.3%. The largest remaining uncovered TypeScript statement groups are NestJS helpers, dataflow utilities, closure capture, and import visibility.
- Named function expressions now bind their own name within their body when checking whether an imported call receiver is visible. An inner `function api()` call no longer borrows the file import `api`, while the outer call retains it. Parser and indexed `NamedFunctionShadow.ts` tests cover both sites. Extractor revision advances to 51; the 90% and remaining P0/P1 gates stay open.
- Type inference from a class field `inject(Service)` now requires a visible `inject` import from `@angular/core`. A local helper or shadowing parameter no longer lends its argument type to `this.service` calls. The existing Angular import behavior and indexed `InjectInitializerShadow.ts` contrast are covered; a union-typed NestJS constructor property remains conservatively unresolved. Extractor revision advances to 52; the 90% and remaining P0/P1 gates stay open.
- Named class expressions now bind their own class name within methods, and block-scoped class declarations shadow a same-name import inside that block. Outside the class/block, the import remains visible. Parser and indexed `NamedClassShadow.ts` regressions cover all four call sites. Extractor revision advances to 53; the 90% and remaining P0/P1 gates stay open.
- NestJS `@Inject` consumer facts now require a visible `Inject` binding imported from `@nestjs/common`, including aliases. Local same-name decorators and shadowing parameters no longer create false DI consumers. Parameter binding checks now inspect only the binding pattern, so a decorator identifier is not mistaken for a parameter that shadows its own import. Parser and indexed `NestDecoratorShadow.ts` regressions cover the boundary; extractor revision advances to 54, with the 90% and P0/P1 gates open.
- NestJS dispatch decorators (`UseGuards`, `UseInterceptors`, `UseFilters`, `UsePipes`) now require a visible binding from `@nestjs/common`. Local same-name and block-shadowed decorators no longer create synthetic dispatch calls. Parser and indexed `NestDispatchShadow.ts` regressions cover the boundary; extractor revision advances to 55. Coverage is 87.2%; the 90% and remaining P0/P1 gates stay open.
- Closure capture collection now distinguishes function-scoped `var` and parameters from lexical declarations visible only in their own block or loop. A nested `const input` no longer hides a separate outer `input` use. Parser and indexed `CaptureBlockScope.ts` tests cover the boundary; extractor revision advances to 56.
- TypeORM `@Entity` must still refer to the visible `typeorm` import at the decorator site. A block-local same-name decorator cannot emit `models_table`; the `typescript-orm` fixture verifies this after indexing. Extractor revision advances to 57.
- tRPC provider procedure keys must be static identifiers or string literals. A computed `[key]` no longer becomes a confirmed route, while a quoted static key remains supported. Parser and indexed `TrpcRoutes.ts` regressions cover this; extractor revision advances to 58. TypeScript coverage is 87.5%; the 90% and remaining P0/P1 gates stay open.
- TypeORM quoted `name` keys, object spread/write order, computed keys, and escaped table strings now require actual static table evidence. Fastify and Hapi object routes reuse one ordered field lookup, so a later spread cannot leave an earlier path/method falsely confirmed. Static route strings containing escapes remain unconfirmed until decoded. Parser and indexed `Model.ts`/`FastifyOverrides.ts` regressions cover these changes; TypeScript extractor revision advances through 59–62 and 64.
- Standalone TypeScript FullValueFlow now emits call-result `returns_to` for direct variables and nested destructuring. BaseValueFlow keeps its fact materializer as the sole source for direct call-result edges, eliminating duplicate returns. Parser default/full/Full-only and indexed `ResultFlow.ts` tests verify one edge per target; extractor revision 63. Package coverage is 87.7%, so 90% and remaining P0/P1 gates stay open.
- NestJS dynamic-module provider objects now share ordered field resolution with route and ORM objects. A later spread can invalidate a previously explicit token or providers list; an explicit token after the spread remains confirmed. Parser and indexed `NestProviderOverrides.ts` tests cover this at revision 65.
- Closure parameter binding collection now descends only into binding positions. An outer variable referenced by a destructuring default is captured instead of being mistaken for the parameter's local binding. Parser and indexed `CaptureDestructuredDefault.ts` tests cover revision 66. TypeScript coverage is 87.8%; the 90% and remaining P0/P1 gates stay open.
- Class field arrow initializers now receive stable closure identities before call extraction. Their calls, lexical `this` receiver types, captures, and JSX render facts belong to the closure; instance and static fields remain distinct. The graph contract now permits `renders_child` from a closure. Parser and indexed `ClassFieldArrow.ts`/`ClassFieldRender.tsx` tests cover default, FullValueFlow, and Full-only call extraction. TypeScript extractor revision is 67 and parser contract revision is 19. Coverage is 87.9% (3335/3792 statements), leaving 78 covered statements to reach 90%; P0/P1 and the coverage gate remain open.
- Nested anonymous JSX closures inside class field function expressions now retain their own render facts. Named nested arrows continue to emit only one render fact from their function node. Parser and indexed `NestedClassFieldRender.tsx` regressions cover this at TypeScript revision 68. Class field arrows also preserve `arg_of` and implicit `returns_to` in default, FullValueFlow, and Full-only modes. Coverage is 88.0% (3338/3795), still 78 covered statements short of 90%.
- NestJS string DI tokens containing escapes no longer become confirmed raw-source token identities. A shared TypeScript static-string reader now serves NestJS, TypeORM, Fastify, and WebSocket string consumers; unresolved escape syntax remains unconfirmed until decoded. Parser default/full and indexed `NestEscapedToken.ts` tests retain the plain-token contrast. Extractor revision advances to 69. Coverage is 88.0% (3337/3793), still 77 covered statements short of 90%; P0/P1 audit remains open.
- tRPC quoted procedure keys now use the same static-string evidence; an escaped key cannot become a literal contract ID. NestJS Controller and HTTP method decorator paths are parsed from AST literals, so dynamic or escaped paths no longer create confirmed contracts; an unknown Controller prefix invalidates its class routes. Parser and indexed `TrpcRoutes.ts`/`NestStaticPaths.ts` contrasts cover revisions 70–71. Coverage is 88.1% (3341/3794), leaving 74 covered statements to reach 90%; P0/P1 and D27 review remain open.
- TypeScript static import and re-export paths now require exact string literal evidence. Escaped paths no longer claim a raw-source module identity; dynamic imports retain their raw expression while leaving `ImportPath`, module class, and unit hint unconfirmed. Parser and indexed `EscapedImportPath.ts` contrasts cover revisions 72–73. P0/P1 and D27 remain open.
- Switch case lexical declarations now shadow a same-name import across the shared switch body; outside the switch, the import remains visible. Parser and indexed `SwitchImportShadow.ts` regressions cover this at revision 73, alongside catch destructuring and generator parameter contrasts. Coverage is 88.1% (3352/3804), still 72 covered statements short of 90%; P0/P1 and D27 remain open.
- Direct `new Alpha()` initializers now provide the same local receiver type evidence to calls as to the existing constructor value-flow facts. Switch-local writes remain separate from an annotated outer receiver. Parser and indexed `ConstructorReceiver.ts` tests cover revision 74. Coverage is 88.1% (3358/3810), still 71 covered statements short of 90%; P0/P1 and D27 remain open.
- Calls inside a switch now resolve a case-local annotated receiver without borrowing an outer same-name type. Other cases in the shared switch lexical scope stay unconfirmed when that binding has no proven initializer; the outer type resumes after the switch. Parser and indexed `SwitchReceiverType.ts` regressions cover revision 75. Coverage is 88.1% (3368/3823), still 73 covered statements short of 90%; P0/P1 and D27 remain open.
- Field flow now isolates a switch-local lexical receiver across case arms. `BetaField.value` in the declaring arm and `AlphaField.value` after the switch keep their own read/write targets; the default arm does not borrow either field. Parser and indexed `SwitchFieldScope.ts` regressions cover revision 76. Unknown ordinary property accesses currently emit no field edge, so the default arm is checked for absence of a false resolved target. Coverage is 88.2% (3394/3849), still 71 covered statements short of 90%; P0/P1 and D27 remain open.
- Switch-local function and class declarations now use the same lexical binding index as call and import visibility, preventing their property access from borrowing an outer annotated receiver. Parser contrasts and indexed `SwitchDeclarationShadow.ts` cover revision 77. Constructor and switch call fixtures use distinct method names to avoid overwhelming the shared integration fixture's name-based candidate limit; this preserves the earlier `ScopedCalls.ts` resolver contract. The 90% and P0/P1 gates remain open.
- A `new Box()` initializer no longer supplies class receiver evidence when the constructor name is a callable parameter. The constructor call carries `receiver_evidence=none`; codeindex must not infer a local variable's type from that unconfirmed constructor edge, even when a same-file class has the same name. Parser default/full and indexed `ShadowConstructor.ts` contrasts cover TypeScript revision 78 and resolver rule revision 21. Coverage is 88.2% (3407/3863), still 70 covered statements short of 90%; remaining P0/P1 gates stay open.
- NestJS WebSocket contracts now require visible `WebSocketGateway` and `SubscribeMessage` bindings from `@nestjs/websockets`. Local same-name decorators cannot create a NestJS route; named import aliases retain the contract. Parser default/full and indexed `NestWebSocketImports.ts` contrasts cover TypeScript revision 79. The package 90% and remaining P0/P1 gates stay open.
- NestJS WebSocket gateway messages with the same contract ID now retain each distinct source handler. Contract ID is route identity, not a per-file occurrence deduplication key. Parser and indexed `NestWebSocketImports.ts` regressions cover revision 80. Coverage is 88.2% (3410/3867), still 71 covered statements short of 90%; remaining P0/P1 gates stay open.
- TypeScript revisions 81–83 preserve distinct NestJS HTTP and Express route occurrences with source columns, and read re-export symbols from Tree-sitter `name`/`alias` fields. Parser and indexed fixtures cover repeated contracts, comments, quoted aliases, and namespace/wildcard exports; import semantics revision advances to 5.
- TypeScript revision 84 requires visible `@nestjs/common` bindings for NestJS HTTP decorators. Local same-name decorators cannot create confirmed routes, while named import aliases remain supported. HTTP and WebSocket use one provider-binding check. Parser and indexed `NestHttpImports.ts` contrasts cover this.
- TypeScript revisions 85–86 retain unresolved ordinary member reads/writes when no declared field is proven. Codeindex no longer binds an edge marked with no receiver evidence to an unrelated same-name field; an explicitly typed field still resolves. Resolver rule revision advances to 22. Wildcard re-exports with intervening comments use the AST `*` token, and import semantics revision advances to 6. Parser and indexed fixtures cover these contracts; the 90% and overall P0/P1/D27 gates remain open.
- TypeScript revisions 87–89 preserve individual Fastify, Hapi, and tRPC route occurrences while retaining a shared contract ID in metadata. Source position and method identify each event, so repeated handlers and provider/consumer uses persist independently. Closure capture analysis now scans default parameter expressions, including object assignment patterns, because those expressions execute in the closure. Parser and indexed regressions cover these changes. The 90% and P0/P1/D27 gates remain open.
- TypeScript revision 90 indexes nested closures inside parameter defaults and attaches their capture and ownership facts to the inner callable. Default, FullValueFlow, and Full-only tests also check that calls and arguments inside the nested default keep that callable as owner. A redundant function-name capture check was removed because `isTSClosureCapture` already enforces it; update-expression field writes use the existing dedicated read/write handler. Parser and indexed `NestedDefaultCapture.ts` regressions cover the change. Final package coverage is 88.5% (3408/3852), 59 covered statements short of 90%; P0/P1/D27 remain open.
- TypeScript revision 91 preserves both callable alternatives of logical and nullish returns as `returns_to`; a parameter alternative keeps its separate `value_flow` edge. A computed `+` result is not treated as a direct call return. Return edge materialization moved to the existing dataflow materializer file to keep source files within 400 lines. Parser default/full/Full-only and indexed `LogicalReturns.ts` regressions cover these facts. Coverage is 88.4% (3413/3862), 63 covered statements short of 90%; P0/P1/D27 remain open.
- TypeScript revision 92 unwraps grouped, asserted, non-null, `satisfies`, and awaited return expressions before splitting logical or ternary alternatives. The shared branch walker also feeds local assignment call-result facts. Parser default/full/Full-only and indexed `LogicalReturns.ts` contrasts keep both parameter `value_flow` and call `returns_to` sources.
- TypeScript revision 93 stops copying a destructured container annotation onto each member binding. `const {x}: Box = box` no longer resolves `x.value` to `Box.value`; it retains an unresolved field read until member-type evidence exists. Parser three-mode and indexed `DestructuredReceiver.ts` contrasts cover the change. A redundant Fastify `ALL` conversion was removed because the shared method parser already returns `ANY`. Package coverage is 88.6% (3407/3846), 55 covered statements short of 90%; P0/P1/D27 remain open.
- TypeScript revisions 94–96 preserve only the final sequence operand as a return source, reject an overridden NestJS WebSocket namespace, and infer member call receivers from class field constructor initializers while respecting constructor shadowing. The related parser and Phase 1–3 fixtures pass. Shared type annotation extraction now has one path. Exact TypeScript package coverage is 3400/3777 (90.02%); the final full workspace gate is pending. The D27 cross-language state and the user-deferred package split remain separate.
- 2026-10-12 C++ continuation: Full-only call arguments now retain simple sources when BaseValueFlow is disabled. Call-site columns separate same-line `arg_of` facts, and AST callable ownership separates same-line functions. Typed field and method targets no longer borrow a same-named class from an `auto` local with unknown type; the shared symbol endpoint pass honors `receiver_evidence=none`. C++ lambdas receive column-specific identities before structural/call stages, and their read, call, and return facts use closure ownership, including nested lambdas and selected FullValueFlow candidates. C++ `operator[]` no longer masquerades as a named field. Parser package and indexed `cpp-flow` tests pass. C++ coverage is 78.5%; its 90% gate and the C#/Go/Rust language closures remain open. Full module tests are deferred until all four language closures finish, as requested. C++ extractor revision 8 and parser contract revision 20 invalidate changed persisted facts.
- 2026-10-12 four-language continuation: C# revision 9 preserves same-line field/call owners and Full-only call results, with indexed `csharp-flow/SameLine.cs`. Go revision 10 resolves same-line field owners by AST position and records proven Temporal environment-default names with source evidence; unknown parameter names retain no confirmed origin. Rust revision 8 resolves same-line field and method-call owners using function-local type declarations, without borrowing another function's receiver type. Targeted parser and Phase 1–3 regressions pass. Latest independent coverage: C++ 78.6%, C# 76.3%, Go 77.7%, Rust 75.1%. All four semantic and 90% gates remain open; full workspace testing remains deferred.
- 2026-10-12 Rust revision 9 reads `match` alternatives from Tree-sitter's `match_block`, preserving both Full-only return sources through Phase 1–3. Function-local receiver bindings now expire at the lexical block boundary, preventing an inner `Beta` shadow from changing an outer `Alpha` field edge. C# Full-only conditional returns preserve both parameters; the old unused EF Core tree walk and return helper were removed. Latest targeted coverage: C# 76.9%, Rust 76.6%. Go Temporal name tracing tests also exposed and fixed a test parser lifetime bug; its package coverage is 77.7%. All four 90% gates remain open.
- 2026-10-12 C++ revision 9 accepts Tree-sitter `optional_parameter_declaration` in signatures, type environments, and flow binding. Default expressions are excluded from declared type text. Full-only parser and Phase 1–3 indexed regressions retain the parameter source and `arg_of` endpoint. Independent C++ coverage remains 78.6%; all four language closures and comprehensive testing remain open.
- 2026-10-12 C# revision 10 traverses every interpolation child to collect embedded expressions; the first named child is a brace token in the current Tree-sitter grammar. Full-only parser and indexed `Formatter.Format` regressions preserve both parameter-to-return flow edges. Independent C# coverage is 77.3%; its 90% and other language gates remain open.
- 2026-10-12 C# revision 11 includes built-in `predefined_type` children in tuple signature references. Parser and indexed `Pairing.Echo` tests verify both `int` and `string` constituents for the parameter and return value. C# package coverage is 77.8%; language closure and comprehensive testing remain pending.
- 2026-10-12 Rust revision 10 includes primitive constituents of composite tuple signatures; parser and Phase 1–3 tests verify `i32` and `String` references on both parameter and function. Rust coverage is 77.2%. Go revision 11 traverses composite literal values in FullValueFlow and skips keyed field names; `Pair{Left: left, Right: right}` returns only the two parameter sources in parser and indexer tests. Go coverage is 78.1%. Four-language closure remains open.
- 2026-10-12 Rust revision 11 reads Tree-sitter `field_initializer_list`, including shorthand struct fields, for Full-only return sources; parser and indexed regressions verify both parameters. Rust coverage is 77.5%. Go removed unused parallel call/return, Gin/gRPC, and binding helper paths while preserving the active emitters; a same-file zero-argument Temporal helper with a single literal return now has positive parser/indexer evidence, while multiple returns stay unresolved. Go package coverage is 80.3%. Comprehensive testing is still deferred.
- 2026-10-12 C++ revision 10 reads template parameter names from AST `name` and `declarator` fields, including non-type `N`, defaulted `T`, and qualified `U`. A qualified parameter is not stamped with a concept bound because this grammar also uses the same node type for scoped value types. Parser and indexed regressions pass; C++ coverage is 78.8%, with P1 concept-bound resolution and the 90% gate still open.
- 2026-10-12 C# revision 12 keeps a shared environment key node while emitting each `Environment.GetEnvironmentVariable` read from its own AST call position. Two same-line methods and repeated reads in one method retain distinct owners and columns; comment text is ignored. Parser and indexed regressions pass. C# package coverage is 78.6%; P0/P1/D27 and the 90% gate remain open.
- 2026-10-12 C# revision 12 also requires the complete environment-key argument to be one unescaped string literal. A computed `"PRE" + suffix` no longer creates a confirmed `PRE` key or `reads_config` edge. Parser and indexed positive/negative contrasts pass; coverage stays 78.6%.
- 2026-10-12 Rust revision 12 replaces text-regex environment reads with complete AST call arguments and innermost function-body ownership. Repeated reads share one key node but retain three distinct source columns and owners; computed arguments and comments do not create confirmed keys. Restricted visibility, C# array returns, and Rust configuration have targeted parser/indexer regressions. Current independent coverage: C++ 78.8%, C# 78.8%, Go 80.3%, Rust 79.0%. Four 90% gates and full workspace testing remain open.
- 2026-10-12 Rust configuration reads inside closures are not attributed to their outer function. The current edge contract disallows `reads_config` from closure nodes, so those reads remain unconfirmed until the shared contract and closure identity can be revised together. The closure contrast is covered by a parser regression; Rust coverage is 79.1%.
- 2026-10-12 Rust revision 13 adds declared parameter types to the structural receiver environment before local bindings, preserving local shadowing. Parameter field writes now resolve to declared fields; FullValueFlow no longer adds a conflicting unresolved write. Parser Full-only, shadowing, and indexed `Pair.left` regressions pass. Rust coverage is 79.9%; its 90% gate and other three language closures remain open.
- 2026-10-12 Go revision 12 retains AST call positions for configuration reads, selecting the exact function body for same-line functions and preserving repeated read columns. A config read inside an unmodeled function literal is not attributed to the outer function; `reads_config` cannot currently originate from closure nodes. Parser and indexed occurrence regressions pass. Go coverage remains 80.3%; full workspace testing is still deferred.
- 2026-10-12 Go revision 12 also requires the first configuration argument to be a complete static string literal and decodes it with Go literal semantics. `"PRE\\x41"` now identifies `PREA` rather than the source spelling; parser and indexed contrasts pass. Go coverage remains 80.3%.
- 2026-10-12 Rust removed three unreachable legacy helpers: the old call-to-local return emitter, a symbol unquoter, and a single-import wrapper. The active return-fact and grouped-import paths remain; the Rust package test still passes and independent coverage is 80.8%. No persisted fact change beyond revision 13 is expected from this cleanup.
- 2026-10-12 C++ revision 11 preserves qualified friend type names such as `ns::Trusted` in access metadata, instead of truncating them to `ns`. Parser and indexed `Vault` regressions pass; independent C++ coverage is 79.3%. The four remaining 90% gates remain open.
- 2026-10-12 Rust revision 14 traverses actual named children for unary, reference, and dereference expressions in FullValueFlow. `-value` and `*value` now preserve parameter-to-return edges; parser table tests also cover parentheses and binary expressions, and Phase 1–3 tests verify the two repaired forms. Rust coverage is 81.1%; the 90% gate remains open.
- 2026-10-12 C# revision 13 selects only switch-expression arm results as FullValueFlow return sources. The selector and constant patterns no longer become return flow. Parser Full-only and indexed `Switcher.Choose` regressions pass; C# coverage is 78.9%. A proposed `var` multiple-declarator case was removed after confirming it is invalid C# (CS0819); no production support was retained for that syntax.
- 2026-10-12 Go revision 13 resolves constant aliases from lexical AST declarations. The old file-wide name map confused normalized string literals with references and could borrow a constant from another function. Local shadows, forward package aliases, and chained aliases pass parser tests. The indexed constant sidecar now retains the same values in Memory and SQLite. Go coverage is 81.1%; its 90% gate remains open.
- 2026-10-12 C++ revision 12 consumes a unique, previously declared `using` alias chain when resolving a parameter field receiver. A chained `Alias2 -> Alias -> Box` read now targets the declared field, with parser and indexed regressions. Multiple same-name aliases remain unresolved to avoid inventing a target. C++ coverage is 79.5%; its 90% gate remains open.
- 2026-10-12 C# Full-only unary return regressions verify negation, complement, and parenthesized negation preserve parameter provenance. No production change was needed; independent coverage is 79.1%.
- 2026-10-12 Rust revision 15 gives closure nodes source-column identity and permits `reads_config` from closures. Two same-line closures now retain distinct config-read owners instead of losing their reads or claiming the outer function; parser and Phase 1–3 regressions pass. Shared edge semantics now allow closure sources for `reads_config`. Rust coverage remains 81.1%, so its 90% gate stays open.
- 2026-10-12 Go Full-only nested call argument regression preserves both the nested callee and direct parameter as `arg_of` sources. The existing implementation passed; Go coverage increased to 81.2%.
- 2026-10-12 Rust Full-only nested call argument regression preserves both the nested callee and direct parameter as `arg_of` sources. The existing implementation passed; Rust coverage increased to 81.3%.
- 2026-10-12 C# revision 14 replaces line-regex pub/sub extraction with AST calls, exact callable owners, source columns, and complete literal topic arguments. Repeated same-line emissions remain distinct; comments and dynamic topics do not create events. Transport participates in event identity. Parser and indexed occurrence regressions pass; C# coverage is 79.3%, below 90%.
- 2026-10-12 Go revision 14 gives function literals source-column identity and assigns configuration reads to their closure nodes. Two same-line literals retain distinct owners in parser and indexed regressions instead of dropping their reads. Go coverage stays 81.2%, below 90%.
- 2026-10-12 C# pub/sub transport matrix confirmed that event node identity must include transport on the emitted node itself; setting only the target ID was overwritten during normalization. Kafka, Redis, RabbitMQ, NATS, and Azure Service Bus now keep distinct same-topic nodes. C# revision stays 14; coverage is 79.5%.
- 2026-10-12 C++ alias consumption now selects the nearest lexical alias scope. Same-name aliases in separate functions resolve to their own `Left.value` and `Right.value` fields in parser and indexed fixtures; ambiguous declarations within one scope remain unresolved. C++ coverage remains 79.5%.
C# HTTP call evidence (2026-10-12): `GetAsync`-style method names alone are insufficient to classify an argument as an HTTP client source. The C# flow walker now passes its receiver type evidence into the existing semantic classifier. Only recognized `HttpClient` or WebRequest receivers receive `http_client`. Parser default/full and codeindex default/full-only regressions cover a same-name user method. C# package coverage is 79.7%; the remaining 90% language gate stays open.

C# query receiver evidence (2026-10-12): substring matches such as `RunQuery` and a `Fake.Query` method previously labeled their argument `query_get`. Query semantics now require a recognized HttpRequest receiver and an exact query method name. Parser and Phase 1–3 default/Full-only tests pass. C# revision 16, coverage 79.8%; 90% remains open.
Rust and Go pub/sub occurrence evidence (2026-10-12): Rust replaced line-text scanning with AST call facts, complete string literals, per-receiver transports, and exact callable owners. Go retains its query collector but resolves each event by the call AST body, records source columns, and gives transport-specific event identities. Parser package and Phase 1–3 targeted regressions cover same-line calls and transport separation. Rust coverage is 81.6%, Go 81.2%; both 90% gates remain open.

Go pub/sub topic position (2026-10-12): a dynamic topic argument previously borrowed the first later string literal payload and emitted a false confirmed topic. Static extraction now accepts only the complete first literal argument, using Go string unquoting. The parser and Phase 1–3 fixture reject `Publish(topic, "PAYLOAD")`. Go coverage is 81.3%, revision remains 15, and its 90% gate remains open.

Rust pub/sub follow-up (2026-10-12): transport-matrix and closure-owner regressions cover NATS, RabbitMQ, Pulsar, Kafka, an unrelated receiver, and a closure publish. The pub/sub edge targets the specific topic node and retains closure identity. Rust coverage is 81.8%; the 90% gate remains open.

Rust Actix server evidence (2026-10-12): an imported Actix module previously caused any bare `run()` to emit `spawns`, while `HttpServer::new(...).run()` was missed. The extractor now requires the factory-call receiver and assigns the exact AST callable owner and column. Constant literal sidecar forms are also covered. Parser/indexer targeted regressions pass; Rust coverage is 82.6%, its 90% gate remains open.

Rust route evidence (2026-10-12): Actix route attributes are separate AST siblings of their function declarations; line-range lookup missed them. The extractor binds the next function sibling and accepts only a complete literal path. Axum explicit `axum::routing::get` now records GET instead of ANY. Parser and Phase 1–3 regressions pass. Rust revision 19, coverage 82.6%; language closure remains open.

Rust consecutive route attributes (2026-10-12): attribute-to-handler binding skips adjacent `attribute_item` siblings before selecting the next function declaration. GET and POST attributes on one handler persist as separate route events. Rust coverage remains 82.6%.

Rust scoped call and flow evidence (2026-10-12): scoped `reqwest::get` is now classified from its explicit package path; `fake::get` stays unclassified. Full-only assignment and return provenance is verified. A scoped constant path such as `Module::value` previously matched a same-named local by final segment, producing a false `value_flow`; this unsupported partial lookup is removed. Parser and Phase 1–3 regressions pass. Rust revision 21, coverage 83.8%; its 90% gate remains open.
C# response and binder evidence (2026-10-12): response_encode on member calls requires an HttpResponse or Controller receiver, and request_binding requires ModelBinder/IModelBinder. Ordinary same-name methods remain unclassified. Parser and Phase 1–3 default/Full-only regressions pass. C# revision 17, coverage 80.0%; its 90% gate remains open.
Rust receiver spelling evidence (2026-10-12): HTTP argument categories no longer use substring matches on receiver names. The queryLogger/pathfinder/jsonClient/reqwestClient false positives are excluded in parser and Phase 1–3 regressions. Rust revision 22, coverage 83.8%; its 90% gate remains open.
C++ lexical receiver evidence (2026-10-12): block-local shadowing and restoration of an outer parameter resolve to the correct field in default and Full-only modes. The existing AST-scoped lookup passes; no extractor revision change is needed. C++ coverage remains 79.6%.
Go HTTP receiver evidence (2026-10-12): HTTP client category on selector calls now requires a net/http import binding visible at the call site, not a substring in the receiver name. FakeClient.Get and a locally shadowed http.Get are unclassified, while default and explicit import aliases are classified after checking lexical scope. Default, Full-only and Phase 1–3 regressions pass. Go revision 16, coverage 81.8%; its 90% gate remains open.
Rust index field facts (2026-10-12): removed duplicate typed/untyped branches that emitted identical unresolved reads and writes. Existing index read/write regression tests pass without a fact change, so revision 22 remains. Rust coverage is 83.9%; its 90% gate remains open.
C++ Qt signal evidence (2026-10-12): the `emit` source spelling is still detected by the existing pattern, but each occurrence is checked against its narrowest AST node to reject comments, strings, and preprocessor definitions. Its edge owner now comes from the exact callable syntax body, and its source column is preserved. Parser and Phase 1–3 same-line regressions pass. C++ package coverage is 79.6%; its 90% gate remains open.
Rust lexical flow ownership (2026-10-12): the value-flow walker now copies bindings on block entry and restores the outer mapping on exit. An inner `let value` no longer replaces the source of a return or argument after the block. Nested `function_item` bodies are processed under their own function owner; closure bodies are excluded from the outer function's value flow until closure value flow has a separate owner. Default and Full-only parser tests and Phase 1–3 indexing tests pass. Rust coverage is 84.1%; the 90% gate remains open.
Rust index and import evidence (2026-10-12): index writes now capture the left index expression, and index reads/writes use source-position callable ownership so same-line functions keep separate facts. Nested `use` groups expand to leaf bindings rather than a synthetic group name; `self` leaves bind the enclosing module, including aliases. Parser and Phase 1–3 regressions pass. Rust coverage remains below 90%; revision 24 covers these persisted fact changes.
Rust Axum route ownership (2026-10-12): route emissions now use the function-body source range and column rather than a line-only owner. Two functions on one line persist separate `/first` GET and `/second` POST route events under their respective owners. Parser and Phase 1–3 tests pass; revision 25 covers the persisted owner change.
Rust Axum raw path (2026-10-12): `route(r#"/raw/items"#, ...)` now uses the complete raw string literal as route evidence; dynamic path calls remain unconfirmed. Parser and Phase 1–3 tests pass. Extractor revision 26 invalidates prior missing raw-literal route facts.
Rust Axum import evidence (2026-10-12): framework routing is gated by a structured import path beginning with the exact `axum` package segment. `fake_axum::Router` no longer creates a false route, while a real `axum::Router` still does. Parser and Phase 1–3 tests pass; extractor revision 27 invalidates the prior false route fact.
Rust implicit return flow (2026-10-12): final expressions in Rust function bodies now contribute return value flow; semicolon-terminated statements remain unit-valued. Full-only mode also preserves both sources of an implicit `if` return, while default mode records only its bounded simple tail cases. Parser and Phase 1–3 regressions pass; revision 28 invalidates prior missing return facts.
Rust tail block scope (2026-10-12): expression-bodied returns now retain each block's tail source before restoring the enclosing lexical binding map. A shadowed inner `let` supplies the tail value without leaking into later outer statements; semicolon statements remain excluded. Parser and Phase 1–3 regressions pass. Revision 29 invalidates previously incorrect or missing tail-block flow facts.
Rust initializer evaluation order (2026-10-12): `let` binding is installed only after walking its initializer. A block initializer now flows from its inner tail local to the new outer local, and `let value = sink(value)` reads the prior binding instead of the new declaration. Parser and Phase 1–3 tests pass; revision 30 invalidates the affected flow and argument facts.
Rust source owner boundaries (2026-10-12): a top-level constant's index expression preceding a function on the same line no longer falls back to that function as its read owner. Exact body lookup remains primary; declaration lookup preserves parameter type evidence before the body begins. Parser and Phase 1–3 tests pass, including existing typed field writes. Revision 31 invalidates the false global-index read.
Rust response receiver evidence (2026-10-12): response_encode no longer derives from arbitrary `.json()` / `into_response()` or bare `json()` names. It requires an explicitly scoped Actix response or Json constructor path. Parser and Phase 1–3 regressions reject ordinary object and unbound HttpResponse names while retaining `actix_web::HttpResponse::Ok().json(body)`. Revision 32 invalidates false semantic categories.
Rust trait default methods (2026-10-12): a trait `function_item` with a body is emitted as a method owned by its trait; it is no longer duplicated as a free function with a second parameter owner. Parser and Phase 1–3 regressions pass. Revision 33 invalidates missing method facts. Rust package coverage is 85.7%; the 90% gate remains open.
Rust method generics (2026-10-12): type parameters declared on trait signatures, trait default methods, and impl methods now use the existing generic-param graph emitter with the method as owner. Parser and Phase 1–3 regressions pass. Revision 34 invalidates missing method generic facts; the 90% coverage gate remains open.
Go generic embedding (2026-10-12): type canonicalization now removes type arguments before selecting a qualified base name. `GenericBox[time.Time]` composes `GenericBox`, not `Time]`; parser and Phase 1–3 regressions pass. Extractor revision 17 invalidates wrong composition targets. Go coverage remains 81.8%.
C# nullable receiver (2026-10-12): type normalization now removes a trailing nullable marker before looking up a declared field. `NullableProfile? profile` reads the declared `NullableProfile.Name` field rather than an unresolved target. Parser and Phase 1–3 regressions pass; revision 18 invalidates affected read facts. C# coverage remains 80.0%.
C++ reference-return methods (2026-10-12): class declarations now recognize a function declarator wrapped in a return reference or pointer as a method. A function pointer member remains a field. Parser and Phase 1–3 regressions verify `factory.make().value` resolves to the declared field. Revision 14 invalidates former field/method and chained read facts; C++ coverage is 79.8%.
Rust assignment field reads (2026-10-12): only the left field of an ordinary assignment is excluded from read facts. `value.left = value.right` emits a write to `left` and a read from `right` in default and FullValueFlow modes. Parser and Phase 1–3 regressions pass; Rust coverage is 85.8%. Revision 35 invalidates graphs missing right-side reads. Rust, Go, C#, and C++ remain below 90%; comprehensive workspace tests remain pending.
Go asserted receiver chains (2026-10-12): a pointer assertion is no longer treated as the final type when more calls follow. `value.(*Parent).Next().Run()` resolves the `Run` receiver to `Child`; parser and Phase 1–3 regressions pass. Go coverage is 82.0%, revision 18 invalidates stale receiver facts. Four language coverage gates remain open.
C# nested field types (2026-10-12): field declarations now take their type from the variable declaration AST child; FullValueFlow resolves a member expression to its field value type. `parent.Next.Value` reads both declared fields in parser and Phase 1–3. C# revision 19, coverage 80.2%.
C++ unknown local shadow (2026-10-12): a visible `auto item` with unknown inferred type blocks fallback to an older parameter named `item`; the inner field access no longer resolves to the parameter's field. Parser and Phase 1–3 regressions pass. C++ revision 15, coverage 79.9%. Four language coverage gates remain open; comprehensive workspace tests remain pending.
C++ nested field facts (2026-10-12): structural reads, writes, and calls now follow the declared type of each field in `parent.next.value` and `parent.next.run()`. The previous structural path emitted a spurious unresolved `Parent.value` alongside the correct dataflow read; parser and Phase 1–3 regressions now reject it. Unknown member chains remain unresolved instead of inheriting the outer receiver type. C++ revision 16, coverage 80.3%. C# chained writes were verified without a production change; C# coverage is 80.4%. Four language coverage gates remain open.
C++ nested method flow (2026-10-12): BaseValueFlow and FullValueFlow reuse the structural call target at the exact callable, line, and column. `parent.next.send(item)` now gives `calls`, `arg_of`, and `returns_to` the same `Child.send` identity before indexing; Phase 1–3 binds the argument to `Child.send`'s parameter. Exact-position matching avoids same-line call collisions, and ambiguous structural targets retain the prior unresolved fallback. Full-only nested updates also preserve one read and one write. C++ revision 17, coverage 80.4%; the 90% gate remains open.

C# same-arity overloads (2026-10-12): a typed `Box.Convert(value)` call no longer selects an arbitrary overload when declarations share the receiver and method name. The shared return-source endpoint resolver now reuses its callable ambiguity index, so later value-flow facts cannot overwrite an unresolved call. Parser and Phase 1–3 regressions preserve unresolved evidence; revision 20 invalidates prior false call targets. C# coverage is 80.9%; the 90% gate remains open.

C# overload arity and reflection constants (2026-10-12): a call selects a method only when one declaration accepts its argument count; same-arity overloads remain unresolved. C# value flow now reuses that target for `arg_of` and `returns_to`. Reflection through `GetMethod(nameof(Run))` records a constant dynamic key, while malformed `nameof` stays unresolved. Parser and Phase 1–3 regressions pass; revision 21 invalidates changed call and dynamic facts. C# coverage is 81.1%; the 90% gate remains open.

C# bare controller helpers (2026-10-12): bare `Ok`-style calls now require a `Controller` or `ControllerBase` owner before receiving response evidence. Same-named calls in ordinary classes remain unclassified. Parser and Phase 1–3 default/Full-only tests pass; revision 22 invalidates prior false response facts. C# coverage remains below 90%.

C++ overload arity evidence (2026-10-12): method resolution now selects a C++ method only when the receiver, name, and argument count identify one signature. Same-arity declarations remain unresolved instead of selecting an arbitrary target; exact structural targets continue to align calls, arg_of, and returns_to. Parser and Phase 1-3 fixture regressions pass. Revision 18 invalidates affected call and value-flow facts; coverage remains below 90%.

C++ namespace-qualified receiver calls (2026-10-12): method indexing now records both the declared receiver and its package-qualified receiver key. A local pi::Client therefore resolves Client.ping inside namespace pi; a differently qualified type still cannot borrow an unrelated method key. Parser and Phase 1–3 regressions pass. Revision 19 invalidates corrected call targets; C++ remains below the 90% gate.

C# local function owner boundary (2026-10-12): a local function body is no longer traversed as part of its containing method for reads, writes, calls, or value flow. Local functions are not yet emitted as callable nodes, so their internal facts remain unconfirmed rather than being assigned to the outer method. Parser and Phase 1–3 regressions pass. Revision 23 invalidates false outer-owner facts; C# remains below the 90% gate.

C# lambda owner boundary (2026-10-12): lambda bodies now use the same nested-callable boundary as local functions. Their reads, writes, calls, and flow are not assigned to the containing method while closure-owned facts lack a callable identity. Parser and Phase 1–3 regressions pass. Revision 24 invalidates false outer-owner facts; C# remains below the 90% gate.

C# conditional field access (2026-10-12): receiver?.Member now reads the AST condition and member-binding nodes rather than treating the expression as an opaque access. Nullable ConditionalProfile?.Name resolves to its declared field in default and FullValueFlow modes. Parser and Phase 1–3 regressions pass. Revision 25 invalidates missing conditional read facts; C# remains below the 90% gate.

C# conditional method calls (2026-10-12): receiver?.Method(args) now reuses the conditional receiver and member-binding syntax for deferred calls and value flow. The extractor resolves Profile?.Ping(value) to Profile.Ping and excludes the member name from field reads. Parser and Phase 1–3 regressions pass. Revision 26 invalidates corrected calls and removes false reads; C# remains below the 90% gate.

C# named call arguments (2026-10-12): the dataflow argument reader now skips a named-argument label and uses its value expression. Full-only and Phase 1–3 regressions preserve `arg_of` for `profile?.Ping(value: value)`. Revision 27 invalidates graphs missing the argument edge; C# coverage is 81.8% and remains below the 90% gate.

C++ lexical namespaces (2026-10-12): class and inline method identity now uses the AST namespace enclosing each declaration. Two same-named classes in `api` and `other` retain distinct method identities, and a typed `other::Client` call resolves only to `other::Client.ping`. Parser and Phase 1–3 regressions pass. Revision 20 invalidates collided method facts; C++ coverage is 81.0% and remains below the 90% gate.

Rust value-flow and generic receiver closure (2026-10-12): BaseValueFlow records a call result only as returns_to and recognizes wrapped calls; Full-only branch sources retain if/match block tails. Generic impl member identities now normalize instantiated receivers such as Boxed<i32> to Boxed. HTTP and route classification reject unsupported dynamic evidence. Parser and Phase 1-3 regressions pass; revision 37 invalidates affected Rust call and flow facts. Rust package coverage is 90.2%.

Go reflection and Temporal coverage progress (2026-10-12): MethodByName(identifier).Call now preserves symbolic dynamic-key evidence instead of dropping the reflection call. Plural Temporal registration retains its worker type, and parenthesized identifiers preserve bounded BaseValueFlow. Parser and Phase 1-3 reflection regressions pass; revision 19 invalidates the new Go reflection facts. Go package coverage is 82.6%, so the language closure remains open.

Go generic, gRPC, configuration, and Temporal progress (2026-10-12): Tree-sitter's generic type-instantiation call form now produces local generic call and arg_of facts without classifying a generic type conversion as a call. gRPC registration edges retain service and implementation metadata. Viper facts require the imported receiver alias, and aliased os.Getenv remains recognized. Temporal registration recognizes pointer function arguments; function-local constants remain unconfirmed Temporal name evidence. Parser and Phase 1-3 regressions pass; extractor revision 25 invalidates affected Go facts. Go package coverage is 84.2%, so the language closure remains open.

Go value-flow ownership progress (2026-10-12): selector ownership now compares 1-based source columns with converted Tree-sitter body bounds, preserving exact same-line function ownership. Indexed assignment keeps the container binding, standard-library method values retain typed chain evidence, and Temporal defaults distinguish literals from constant references. Parser and Phase 1-3 same-line regressions pass; extractor revision 26 invalidates affected Go facts. Go package coverage is 84.7%, so the language closure remains open.

Go generic local declaration progress (2026-10-12): explicit generic locals such as Box[string] and *Box[string] now emit typed_as edges to their named type. Parser and Phase 1-3 indexing regressions pass; extractor revision 27 invalidates affected Go type facts. Go package coverage is 84.9%, so the language closure remains open.

Go GORM TableName override (2026-10-12): the receiver resolver now prefers the declared receiver type over its parameter name, so User.TableName() rewrites the emitted table node and models_table metadata to custom_users. Parser and Phase 1–3 fixture regressions pass; extractor revision 28 invalidates affected ORM table facts. Go package coverage is 85.0%, so the language closure remains open.

Go generic composite literals (2026-10-12): generic_type composite literals such as Box[string]{} now normalize to Box in the local type environment, allowing later method calls to retain receiver evidence. Parser and Phase 1–3 fixture regressions pass; extractor revision 29 invalidates affected Go call facts. Go package coverage is 85.0%, so the language closure remains open.

Go conditional GORM TableName handling (2026-10-12): a TableName override now requires every outer return path to use the same string literal; divergent, non-literal, and nested-function returns retain the conventional table fact. Parser and Phase 1–3 fixture regressions pass; extractor revision 30 invalidates false Go ORM override facts. Go package coverage is 85.0%, so the language closure remains open.

Go generic constraint self-reference (2026-10-12): a type parameter's own name is now excluded from its constraint targets, so T GenericConstraint[T] emits typed_as GenericConstraint without a false typed_as T edge. Parser and Phase 1–3 fixture regressions pass; extractor revision 31 invalidates affected generic type facts. Go package coverage is 85.0%, so the language closure remains open.

Go generic Temporal registrations (2026-10-12): RegisterActivities(&GenericWorker[string]{}) and qualified generic workers now normalize to GenericWorker for Temporal registration evidence. Parser and Phase 1–3 regressions pass; revision 32 invalidates affected Go Temporal facts. Go coverage remains pending this batch.

Go qualified generic composites (2026-10-12): pkg.Worker[string]{} retains Worker and the exact import path for subsequent selector calls. Parser and Phase 1–3 regressions pass; revision 33 invalidates affected Go receiver facts. Go coverage will be refreshed after this batch.

Go closure constants (2026-10-12): const declarations inside func literals now materialize KindLocal nodes before nested edge rewriting, so closure reads resolve to their local constant. Parser and Phase 1–3 regressions pass; revision 34 invalidates affected closure facts. Go coverage is refreshed below.

Go nested closures (2026-10-12): func literals nested inside another closure now emit their own KindClosure node, member_of relation, and captures. Parser and Phase 1–3 regressions pass; revision 35 invalidates affected Go closure facts. Go coverage is refreshed below.

Go Temporal nested helper returns (2026-10-12): goTemporalFuncReturnName now ignores returns from nested func literals, retaining an outer helper's unique literal name. Parser and Phase 1–3 regressions pass; revision 36 invalidates affected Temporal facts. Go coverage is refreshed below.

Go method expressions (2026-10-12): pointer method expressions now preserve typed receiver evidence, while a visible local binding takes precedence over a same-named type. Parser and Phase 1–3 regressions pass; extractor revision 37 invalidates affected Go call facts. Go coverage is 85.4%, so the language closure remains open.

Go revision 38 (2026-10-12): value method expressions now retain typed receiver evidence through Phase 1–3, using the same shadow-aware receiver lookup as pointer method expressions. The go-flow MethodExpression fixture verifies both receiver forms. Go coverage remains 85.4%, so the language closure remains open.

Go grouped var import shadowing (2026-10-13): every identifier in a var spec now hides a net/http import alias before HTTP semantic classification. Parser and Phase 1–3 fixture regressions pass; extractor revision 39 invalidates affected Go HTTP call facts. Go coverage remains 85.4%, so the language closure remains open.

Go typed HTTP clients (2026-10-13): dataflow call classification now uses the current callable's parameter and local type evidence to recognize net/http.Client Get and Do calls. Parser and Phase 1–3 fixture regressions pass; extractor revision 40 invalidates affected Go HTTP call facts. Go coverage remains 85.4%, so the language closure remains open.

Go default HTTP client (2026-10-13): http.DefaultClient now has explicit net/http receiver evidence for consumer HTTP semantics. Parser and Phase 1–3 fixture regressions pass; extractor revision 41 invalidates affected Go HTTP call facts. Go coverage remains 85.4%, so the language closure remains open.

Go HTTP header evidence (2026-10-13): Header.Get semantics now require a current-scope net/http.Request receiver, preventing same-shaped local fields from being classified as request headers. Parser and Phase 1–3 fixture regressions pass; extractor revision 42 invalidates affected Go header facts. Go coverage remains 85.4%, so the language closure remains open.

Go HTTP query evidence (2026-10-13): URL.Query().Get semantics now require a current-scope net/http.Request receiver, preventing same-shaped local query chains from being classified as HTTP input. Parser and Phase 1–3 fixture regressions pass; extractor revision 43 invalidates affected Go query facts. Go coverage remains 85.4%, so the language closure remains open.

Go request accessor evidence (2026-10-13): FormValue, PostFormValue, and PathValue now require net/http.Request receiver evidence, while framework-specific accessors retain their existing classification. Parser and Phase 1–3 fixture regressions pass; extractor revision 44 invalidates affected Go request-input facts. Go coverage remains 85.4%, so the language closure remains open.

- 2026-10-13 Go：BaseValueFlow 现过滤缺少来源或目标的返回事实，避免持久化无效 `returns_to` 边；新增导入绑定与调用目标身份契约测试。revision 45；覆盖率 86.4%，尚未达到 90%。

- 2026-10-13 Go：闭包引用判定现仅排除真实函数或方法名，局部使用可保留为值引用和捕获事实。revision 46；覆盖率 86.7%，尚未达到 90%。

- 2026-10-13 Go：补充匿名函数调用、Temporal 注册空/字面量参数和无接收者复合字面量的契约回归；未改变生产语义。覆盖率 86.8%，继续审计 `calleeRef` 与值流表达式分支。

- 2026-10-13 Go：Temporal 注册支持括号包裹的结构体字面量；特性开关仅接受首个字符串字面量作为开关键，避免动态键后的回退值被误判。revision 47；覆盖率仍为 86.8%，尚未达到 90%。

- 2026-10-13 Go：特性开关的端到端回归确认动态键不会生成伪标识；覆盖率升至 86.9%，继续审计调用、类型和框架语义分支。

- 2026-10-13 Go：空白标识符参数现保留其槽位，后续具名参数的 `MetaPosition` 不再错位。revision 48；覆盖率为 87.0%，尚未达到 90%。

- 2026-10-13 Go：分组泛型声明 `[T, U any]` 现为每个名称生成参数节点与约束边，同组名称不会误作约束。revision 49；覆盖率仍为 87.0%，尚未达到 90%。

- 2026-10-13 Go revision 50：调用实参取址/解引用保留正确指针层级；原始参数类型按可见声明消费，覆盖分组参数、变参、块遮蔽、声明前访问与 if 初始化作用域。复用已有声明名称识别，不建立第二套声明名字规则。map 的数组/泛型键通过标准库 go/parser 解析，避免首个方括号截断。Temporal 名称追踪排除不可见短声明但保留捕获写入的不确定性；字符串使用 strconv.Unquote，单返回字面量不再受前置注释影响。当前绑定的 Go grammar 明确不允许 composite_literal.type 为 pointer_type，删除两处不可达旧分支，保留真实取址字面量回归。指针与 Temporal Phase 1–3 核心测试分别为 0.90s/0.88s，无 short 跳过。最新覆盖率 4314/4792=90.025%，独立覆盖率已达标。
- 同批补充：普通括号和明确泛型实例化调用复用现有调用发射器；单参数泛型存在类型转换语法歧义时保持原保守规则。命名错误返回值由标准 Go AST 提取；无 Workspace 的 ParserContext 不再触发 ScopeID 空指针。索引反例确认同源不同参数槽位在持久化前被合并，EdgeArgOf 的 RelationIdentity 现包含参数索引；overlay 仍以原拓扑和独立 binding 比较，ParserContractRevision 升至 22。Memory/SQLite 槽位去重与括号调用 Phase 1–3 回归通过（1.06s，核心门禁不跳过 short），相关共享包回归继续执行。

- 2026-10-13 C++ revision 21：修复 Qt 标记的注释/字符串误识别、未命名参数槽位、模板指针/引用参数、嵌套限定调用名和内层类方法归属；结构调用目标复用于参数与返回值流，保留规范化未解析端点。可见性反例修复匿名命名空间嵌套、friend 归属和字段访问级别，struct 复用现有成员遍历。参数包展开由共享 arity 判为未知。C++ 全包非 short 测试通过，覆盖率 90.2%；声明与归属 Phase 1–3 测试分别 0.53s/0.45s。Go 已达 90.025%，Rust 先前 90.2%；下一阶段 C#（81.8%），全面工作区测试仍按约定留至四包全部达标。

## 2026-10-13 C# 调用、类型与框架审计

- C# revision 28：泛型调用名称与结构目标统一，var 初始化接收者和 cast/as/is/conditional 表达式按真实 AST 字段取证；params 数组按 parameter_list 的直接 name/type 字段建立参数身份、槽位与 arity。
- ASP.NET 属性路径只确认完整字面量，保留逗号和 verbatim 字符串，拒绝常量/拼接/插值；EF Core 只确认外层 DbSet 泛型，拒绝名称近似与嵌套容器。System/Microsoft 导入按命名空间边界分类。
- 统一参数枚举与返回类型发射，删除经固定语法字段验证不可达的旧回退。新增默认、FullValueFlow、Full-only、候选过滤及表达式来源回归。
- C# 独立覆盖率 1864/2070=90.0483%；Phase 1–3 检查 calls、arg_of 参数槽、returns_to、路由及实体事实，耗时 0.71s，属于核心门禁，不加 short 跳过。C++ 定向索引复跑通过。
- Go/C++/C#/Rust 四包达到独立覆盖率门槛，开始完整工作区非 short 验收。工作区脚本仍覆盖规范固定缓存，因此直接执行同等前端构建、静态门禁与各模块编译/测试命令，统一固定 GOCACHE/GOMODCACHE。不拆包，保留已有结构债；全量结果尚待记录。

验收执行方式补充：首次按脚本 GOWORK=off 启动的任务已停止，未计入验收；最终使用绝对 go.work 路径、固定缓存及 -p 2 测试本地六模块依赖，四个业务模块分别编译与完整非 short 测试。codeindex 根据既有长测记录使用 -timeout=30m。四模块 go vet、五项架构门禁与前端构建已通过。semantic 的 LSP 测试增加有序通知接收屏障后，20 次定向回归及完整模块复跑通过；其他模块全量结果仍待完成。

最终 parser 全量回归发现 gofulldemo/framework.go 的旧预期仍要求约定表名 products，而源码 TableName() 明确返回 shop_products。单返回字面量 AST 修复已使覆盖值生效；已按源码同时更新表节点及 models_table 目标的精确断言。独立 gofulldemo 回归通过，parser 完整非 short 正在复跑；生产逻辑与 revision 未再次变更。

## 2026-10-13 本轮最终验收

- Rust 1621/1797=90.20590%、Go 4314/4792=90.02504%、C++ 1712/1898=90.20021%、C# 1864/2070=90.04831%；四包独立语句覆盖率达标。
- 四模块 parser、semantic、codeindex、mgsast 完整非 short 测试最终均通过；四模块编译与 go vet、前端 npm ci/build、五项架构静态门禁均通过。固定缓存与当前绝对 go.work 生效；Go 包调度 -p 2，codeindex 完整复跑使用 -timeout=30m，无 short 跳过参数。
- 全量门禁中处置三项问题：Go fulldemo 的表名预期改为源码明确的 shop_products；semantic 的异步通知观测使用有序请求屏障；C# 同名方法集成测试按源码位置选择 owner。后两项均连续 20 次定向通过，各所属模块随后完整复跑通过。
- 本轮语义修复、覆盖率和集成验收目标完成。动态常量、未知接收者、歧义调用等仍按既有契约保留未确认；不宣称全部语言/框架语法完备。既有生产文件数量结构债继续独立保留，未拆包，变更未提交。
- 后续进入回归维护：新增语法或框架需求须独立建立正反例和证据，再更新相应缓存 revision；结构治理须按独立范围安排，不在本轮自动扩张。

## 2026-10-13 验收入口与缺陷账本校正

- D23/D28 的笼统旧描述由当前测试证据替代，D27 的已验收语义与覆盖率独立记录；旧路线图明确标为历史，保留原始测量记录。
- 在现有字段矩阵补 Full-only、Full-only 未命中候选两种模式，复用源码与 owner/目标/方向/位置/去重断言。覆盖 11 语言基础字段，以及 C++/C#/Python 的遮蔽、未知接收者、复合读写；定向测试通过，无生产事实变化，不提升 revision。
- D26 仍有明确缺口：C# 已通过共享发射器生成 GenericParam，声明外 where 约束尚未接入；Kotlin 构造 calls 已有测试，但 instantiates 统一仍未实施。这两项作为后续能力任务，不伪装成动态未解析值或覆盖率问题。
- 本批全面验收以修订后的根脚本最终退出码为准；不拆包，不提交既有工作区改动。
## 2026-10-13 验收账本与统一脚本实施结果

本批 1–4 已执行：校正现行缺陷表与历史路线图；修复正式测试/编译入口的缓存、workspace、超时与日志行为；扩展既有字段契约的 Full-only 和候选未命中模式；最后通过统一入口验收。模式反例未发现新的生产语义错误，无 extractor revision 变化。C# where 与 Kotlin instantiates 属于审计后明确保留的下一批能力任务，不能记作已修复。

验收命令：根目录 `script/go-test-workspace.ps1 -CountOne`，非 short，默认 `-p 2 -timeout 30m`，固定缓存、CGO 和本地 go.work。退出码 0、WORKSPACE_TEST_RESULT=PASS，总耗时 1973.60 秒；前端构建、四模块编译/完整测试/vet、五项架构检查及精确覆盖率自测全部通过。

| 包 | 已覆盖/总语句 | 覆盖率 |
|---|---:|---:|
| C | 856/950 | 90.10526316% |
| C++ | 1712/1898 | 90.20021075% |
| C# | 1864/2070 | 90.04830918% |
| Go | 4314/4792 | 90.02504174% |
| Java | 2580/2866 | 90.02093510% |
| JavaScript | 1595/1772 | 90.01128668% |
| JavaScript routing | 354/393 | 90.07633588% |
| Kotlin | 2034/2259 | 90.03984064% |
| PHP | 2276/2528 | 90.03164557% |
| Python | 2278/2527 | 90.14641868% |
| Rust | 1621/1797 | 90.20589872% |
| TypeScript | 3400/3777 | 90.01853323% |

覆盖率比较使用语句计数交叉相乘，拒绝四舍五入后显示 90.0% 但实际未达标的情况。原始 profile：`C:\Users\jackma\AppData\Local\Temp\mgcodesec-coverage-d29cd97f7acb44b19e21f7d87fd1abeb.out`；测试日志目录：`C:\Users\jackma\AppData\Local\Temp\mgcodesec-03c614d1b5e548fbb5ac16e55c7b2089`。

结构复核：C/JS 各 15 个生产文件；C++ 23、C# 25、Go 53、Java 33、Kotlin 24、PHP 25、Python 27、Rust 24、TS 34。按约定不拆包，九包结构债保留。本批新增的是测试与脚本，没有增加语言包生产文件，未提交现有工作区变更。

下一批顺序：先用 C# `where T : IBase` 及组合约束反例确定 MetaBound、typed_as 和泛型 owner 契约，再处理 Kotlin 构造 calls 与 instantiates 的互补事实，分别验证 FullValueFlow、参数端点和索引持久化；生产事实改变时更新 revision。历史诊断脚本的缓存迁移另列工具维护，不冒充本轮正式入口已覆盖。
## 2026-10-13 C# where 与 Kotlin 构造关系收口

- C# 以声明 AST 的 type_parameter_list/constraints_clause 建立参数归属，MetaBound 保留原始约束；仅 type 字段的类型约束经 csharpDeclaredTypeRef 生成 typed_as。class/struct/new()/notnull/unmanaged 不伪造成类型。泛型节点复用 declare.EmitGenericParamNode，增加精确行列避免同行同名参数合并；共享旧入口保持原有参数位置策略。
- Kotlin 构造调用增加 instantiates；结构与值流复用 kotlinConstructorTarget，已声明的大写函数不再误判构造。保留调用 AST，按精确可调用体位置归属，同一行函数和闭包不串归属。
- 修复构造 calls 与 arg_of/returns_to 的类型端点不一致，以及 Full-only 局部初始化/赋值漏 returns_to。CallFact 保存调用列号，Base/Full 的去重与 materialization 使用该位置。Main.kt 快照只随调用/参数位置精度变化更新。
- 回归覆盖结构、默认、Full、Full-only、Full-only 候选未命中；跨模块 fixture 位于 vulndemo/others/generic-constructor-contracts。Phase 1–3、semantic 和 Memory/SQLite 校验 bound owner、构造类型与导入别名；JSON 实测核心集成测试 0.91 秒，保留普通/short 模式。
- C# revision 29、Kotlin revision 12。未新增语言生产文件，修改的生产文件均低于 400 行；按用户要求不拆包。
- 定向包级测试通过，C#/Kotlin 覆盖率显示均为 90.1%；最终精确计数与全面工作区验收尚待统一脚本完成。

## 2026-10-13 本轮能力补全最终验收

C# where 与 Kotlin instantiates 两项约定任务已完成，连同复现出的 Kotlin 构造值流端点、Full-only 返回边和同行归属缺陷一并修复。本轮进入完成状态，不把尚未提出或验证的新语法无限追加为当前待办。

最终统一命令：`script/go-test-workspace.ps1 -CountOne`，完整非 short、固定缓存、本地 go.work、CGO，退出码 0，`WORKSPACE_TEST_RESULT=PASS`，耗时 1775.60 秒。前端构建、四模块编译、parser/semantic/codeindex/mgsast 完整测试与 vet、五项架构检查、覆盖率契约自测均通过。

| 包 | 已覆盖/总语句 | 精确覆盖率 |
|---|---:|---:|
| C | 856/950 | 90.10526316% |
| C++ | 1712/1898 | 90.20021075% |
| C# | 1892/2099 | 90.13816103% |
| Go | 4314/4792 | 90.02504174% |
| Java | 2580/2866 | 90.02093510% |
| JavaScript | 1595/1772 | 90.01128668% |
| JavaScript routing | 354/393 | 90.07633588% |
| Kotlin | 2054/2279 | 90.12724879% |
| PHP | 2276/2528 | 90.03164557% |
| Python | 2278/2527 | 90.14641868% |
| Rust | 1621/1797 | 90.20589872% |
| TypeScript | 3400/3777 | 90.01853323% |

测试日志：`C:\Users\jackma\AppData\Local\Temp\mgcodesec-f46b84ad0e4a405fbc499d290e93de25`。
编译日志：`C:\Users\jackma\AppData\Local\Temp\mgcodesec-f246c119c04642ec97931968641fe77f`。
覆盖率：`C:\Users\jackma\AppData\Local\Temp\mgcodesec-coverage-2685d9a2ef37422fbb3f67ec58b35244.out`。

最终 C# revision 29、Kotlin revision 12；其余 extractor revision 和 ParserContractRevision 22 未变。未新增语言生产文件、未提交工作区。九包超过 15 个生产文件的既有结构例外按用户不拆包要求保留，不能称全部结构规范达标。后续进入独立维护：新语法按反例登记；历史诊断脚本缓存迁移另列工具任务，不阻塞本轮已完成的语义与测试门禁。

## 2026-10-13 跨语言路由身份审计

- 对照 C#、PHP、Python 的多方法及重复注册：Flask 多方法身份已有公共层保证，新增反例通过；Symfony 重复 Route 只保留末项、Flask 不同 Blueprint 同路径被去重两项真实漏发已修复。
- Symfony 每个属性独立提取路径/方法/handler，并使用该属性行号；动态末项不再抹掉前序静态事实。复用原有 symfony.go，不新增语言生产文件。Symfony Route 的 IS_REPEATABLE 依据：https://github.com/symfony/routing/blob/7.4/Attribute/Route.php 。
- Flask 去掉路径级二次去重，仍由统一 NodeEmitter/ExtractionResult 处理身份。集成反例额外发现 Flask 接收者被 FastAPI 同时识别；两条检测路径共享导入构造类型冲突检查，复用 pyLocalReceiverTypeAt。构造别名被赋值或参数遮蔽时不排除原启发式候选。
- 该检查仅覆盖有直接局部类型和对应命名导入证据的接收者；未知、模块限定工厂、复杂工厂返回和动态重绑定不据此宣称已完成框架裁决。现有启发式事实状态需要独立审计。
- 默认/Full/Full-only、框架别名及遮蔽回归通过；C# 同类已有回归通过。统一 fixture 位于 vulndemo/others/route-registration-contracts，Phase 1–3/Memory/SQLite 精确验证 contract、handler、行号和 provides，JSON 耗时 2.40 秒，核心回归不跳过 short。
- PHP revision 32、Python revision 19；ParserContractRevision 22 不变。统一非 short 门禁首次在 mgsast 回执重放计数（期望 1、实得 2）失败；其他三模块全量测试/vet 通过。失败用例单独连续 5 次及 mgsast 全量复跑/vet 通过，未修改断言，时序波动根因仍开放。补执行覆盖率门禁全部通过：PHP 2268/2519，Python 2310/2558，12 包均超过 90%。日志和覆盖率路径见整体计划末尾。下一批按调用/类型证据和上述未知框架边界登记反例，本批不是 11 语言所有语义的全面证明。

## 2026-10-14 Python 定义遮蔽与调用接收者审计

反例确认两条路径仍沿用旧证据：函数/类声明绑定覆盖导入构造别名后仍排除框架候选；方法调用读取全文件类型表，忽略词法作用域。另确认局部 def 覆盖 import 后调用仍携带旧 import_path。

修复复用 pyAssignedReceiverType：记录定义名但不进入定义体；直接标识符调用接收者使用 pyLocalReceiverTypeAt，并同步清除旧 chain_type。导入调用遮蔽检查复用同一绑定扫描，保留既有解构赋值检查。未新增生产文件，helpers.go 381 行、edges.go 393 行；Python revision 20。

默认/Full/Full-only 回归覆盖函数、类、导入别名遮蔽及无关嵌套函数体。共享 fixture 扩展到 vulndemo/others/route-registration-contracts/rebound.py；Memory/SQLite Phase 1–3 检查接收者、导入证据、owner 和行列。JSON 首次耗时 14.10 秒；这是确定性的核心语义门禁，继续保留普通模式，未按耗时排除。

Python 全包非 short 与 vet 通过，覆盖率 2328/2570；覆盖率文件 C:\Users\jackma\AppData\Local\Temp\mgcodesec-python-binding-audit.out。parser 完整非 short 测试通过；加强后的三模式 Memory/SQLite 集成、analysiscontract 和相关 vet 均通过。完整日志位于 C:\Users\jackma\AppData\Local\Temp\mgcodesec-definition-binding-parser.log，索引 JSON 位于 C:\Users\jackma\AppData\Local\Temp\mgcodesec-definition-binding-index.json。本批不重跑整个工作区；前批 mgsast 回执时序波动根因仍开放。

下一阶段核查模块级导入重绑定、属性链根接收者及未知工厂候选状态，按反例逐项推进；未宣称全部 Python 动态语义无缺口。

## 2026-10-14 Python 链根作用域审计

三模式反例确认 client.child().execute() 会借用其他函数内的 Client 类型；无类型参数与 unknown_factory 重赋值后均被错误标记 chain_type=Child。修复在现有 edges_semantics.go 内统一直接接收者和链根词法取证，再复用 callsutils.ResolveChainType；未知链根不回退到全文件类型表。已知链根仍保留原返回类型证据。不新增生产文件。

Python revision 21；全包非 short 测试通过，2343/2588 语句覆盖，保持 90% 以上。共享 fixture chains.py 与三模式 Memory/SQLite Phase 1–3 通过，JSON 耗时 2.50 秒，继续作为普通核心回归。日志：C:\Users\jackma\AppData\Local\Temp\mgcodesec-chain-index.json；覆盖率：C:\Users\jackma\AppData\Local\Temp\mgcodesec-python-chain-audit.out。

parser 完整非 short 回归、Python 及 codeindex indexer/analysiscontract 的 vet 全部通过。完整日志：C:\Users\jackma\AppData\Local\Temp\mgcodesec-chain-parser.log。本批未执行全工作区测试；未修改公共链式解析器。模块级导入重绑定、直接工厂调用的返回类型裁决仍待下一批反例，不能据此宣称全部属性链或未知工厂已收口。

## 2026-10-14 Python 模块级导入重绑定

三模式红测确认模块级 assignment/def/class 覆盖导入别名后仍携带旧 import_path。修复在既有 imports.go 中按源码顺序检查模块绑定：复用 ImportBindingFact 的位置确认直接模块导入，覆盖后重新导入恢复证据；不进入嵌套函数/类体，也不让其中的导入恢复外层证据。调用与配置读取共用 pyCallShadowsImport。该策略是单文件源码位置证据，不推断运行时调用顺序或动态模块状态。

Python revision 22，生产文件数不变；imports.go 274 行、edges.go 387 行。Python 全包非 short 测试通过，覆盖率 2377/2625。三模式单测覆盖模块赋值、函数/类定义、重新导入、无关绑定及嵌套导入。共享 module_rebound.py 用于 Memory/SQLite Phase 1–3。

parser 完整非 short 测试、Memory/SQLite 三模式集成和相关 vet 均通过。集成 JSON 耗时 3.30 秒，核心回归不跳过 short。证据：C:\Users\jackma\AppData\Local\Temp\mgcodesec-module-parser.log、mgcodesec-module-index.json、mgcodesec-python-module-audit.out。本批不重跑全工作区。下一批优先验证不同模块重复导入同一别名的目标选择，以及直接工厂返回类型的唯一性；复杂条件导入和运行时 global/nonlocal 状态仍未作为已完成能力。

## 2026-10-14 Python 重复导入别名选择

红测确认普通 import 固定选择最早模块，而 from import 将最后模块错误用于较早调用。修复 lookupPyImport：调用位置向外查找直接词法导入，复用 ImportBindingFact 与 AST 位置匹配，一次返回模块路径和原始符号。删除独立的 pyImportedName 首项查找，防止路径/符号来自不同绑定。保持其他复杂导入的既有回退，未宣称条件导入、未来执行顺序全部解决。

Python revision 23；不新增生产文件，imports.go 306 行。默认/Full/Full-only 单元测试及 Python 全包通过，覆盖率 2393/2641。共享 repeated_alias.py 增加模块和命名别名的前后调用，验证 Memory/SQLite Phase 1–3 的路径、目标名及列号。

parser 完整非 short 回归、三模式 Memory/SQLite 集成和相关 vet 均通过。集成 JSON 耗时 3.95 秒，核心回归保留普通模式。证据文件前缀：C:\Users\jackma\AppData\Local\Temp\mgcodesec-import-selection-（parser.log、index.json）；覆盖率为 mgcodesec-python-import-selection.out。本批不重跑全工作区。下一批针对直接工厂返回类型的同名候选、局部遮蔽和返回注解冲突写反例；不提前宣称工厂语义收口。

## 2026-10-14 Python 工厂返回类型的词法证据

反例确认 make().execute() 会借用参数遮蔽、局部赋值、无关嵌套函数、类方法及重复定义的返回类型。Python 侧限定直接可见且唯一的函数定义，匹配已发射节点位置读取返回注解，再复用 callsutils.ResolveChainType；共享解析器不变。条件定义、装饰器和导入冲突保守保留未知。本批不建模运行时 global/nonlocal、条件绑定以及重复定义的执行顺序，也不声明这些能力已收口。

默认、Full、Full-only 单测及 Python 全包非 short 测试通过，2442/2692 语句覆盖（90.7%）。Python revision 24；不新增生产文件，edges_semantics.go 353 行。共享 factories.py 验证 Memory/SQLite 的目标证据、owner、位置及去重，仍属普通模式核心回归。parser 完整非 short 回归、Python 与 codeindex 相关 vet、analysiscontract 均通过；Memory/SQLite 三模式集成通过（测试 14.80 秒，核心正确性门禁不跳过 short）。日志位于临时目录 mgcodesec-factory-parser.log、mgcodesec-factory-index.json。本批未重跑整个工作区。

下一阶段：核查工厂链的后续方法返回类型同名冲突，先写反例，再决定是否修正；全工作区首次门禁的 mgsast 回执时序波动根因仍开放。

## 2026-10-14 Python 重复方法的链式返回证据

同一接收者重复声明方法时，现有节点去重保留首个节点及返回注解，导致 client.child().execute() 错误携带首个返回类型。红测覆盖返回冲突和后续声明无注解；在 emitMethodNode 的已有重复分支撤销 MetaReturnType，不改变共享链式解析器或新增生产文件。唯一方法、不同接收者同名方法仍保留原有类型证据。

默认、Full、Full-only 与 Python 全包非 short 测试通过，2446/2695 语句覆盖（90.8%）；Python revision 25。共享 method_chains.py 验证 Memory/SQLite 持久化不恢复旧返回注解或 chain_type。该修复保留既有节点去重和首个声明的结构签名事实，不宣称重复定义的完整运行时语义已建模；下一批核查重复定义的签名/返回类型边与调用绑定一致性。

parser 完整非 short 测试、Python 及索引相关 vet、analysiscontract、三模式 Memory/SQLite 集成均通过。日志为临时目录 mgcodesec-method-chain-parser.log 和 mgcodesec-method-chain-index.json。本轮未重跑整个工作区。

## 2026-10-14 Python 重复声明的结构事实

红测确认按名称去重会丢弃第二个函数/方法及其参数、返回边和函数体调用 owner。函数与方法改用规范节点 ID 去重，保留源码位置不同的声明；撤销 revision 25 在重复方法上删除首个返回注解的处理。链式推断通过 pyUniqueChainType 排除重复 receiver/name 候选，再复用 callsutils.ResolveChainType，不修改共享算法。声明事实与推断证据分别处理。

Python revision 26；默认、Full、Full-only 回归精确验证四个声明的返回类型、参数数量及函数体调用归属，Python 全包非 short 通过，2453/2704 语句覆盖（90.7%）。无新增生产文件，edges_semantics.go 373 行。共享 method_chains.py 验证 Memory/SQLite 中各声明与 returns 端点保留，重复方法的 chain_type 仍未知；索引包 JSON 耗时 4.16 秒，核心门禁保留普通模式。

parser 完整非 short 测试、Python 与索引相关 vet、analysiscontract 及 Memory/SQLite 三模式集成均通过；本批未重跑整个工作区。日志为临时目录 mgcodesec-signature-parser.log、mgcodesec-signature-index.json。本批不实现 Python 重复定义的运行时覆盖顺序，也未证明 resolver 对重复被调函数的候选选择已收口。下一批写调用点反例，检查不同签名重复定义的 calls/arg_of/returns_to 候选是否一致。

## 2026-10-14 Python 重复调用端点与 Full-only 结果边

反例确认歧义函数调用的 calls 使用源码位置候选，而 arg_of/returns_to 使用无位置的名字候选；Full-only 赋值调用另缺 returns_to。统一 pyCallEndpoint：按 owner/行/列复用已发射 calls 的 ToNode，调用参数、表达式来源和返回事实消费同一入口；未建模调用保留既有回退。recordPyCallResult 在没有 Base 收集时发射 Full-only 返回边，避免 Base+Full 重复。

Python revision 27。默认、Full、Full-only 单测及 Python 全包非 short 通过，2463/2716 语句覆盖（90.7%）。共享 repeated_call.py 的两个条件定义在 Memory/SQLite 下均保留两个候选，参数边与 calls 的候选、位置和 owner 一致；未解析 returns_to 留在 PendingDataflowEvidence。索引层允许参数候选 ID 规范化，集成验证语义候选集合，parser 单测验证精确端点 ID。集成包 JSON 耗时 2.00 秒，普通模式核心回归。

不增加生产文件，不修改共享 resolver。parser 完整非 short、codeindex 的全部 TestPython 回归（43.63 秒）、analysiscontract、三模式 Memory/SQLite 及相关 vet 均通过。日志为临时目录 mgcodesec-call-endpoint-parser.log、mgcodesec-call-endpoint-index.json、mgcodesec-python-index-regression.log。本批未重跑整个工作区。下一批检查同一行多个调用的端点隔离，以及嵌套调用结果的值流；运行时重复定义覆盖顺序仍不在本批完成范围。

## 2026-10-14 Python 同行与嵌套调用验收

新增 TestPythonCallSiteFlowIsolation：同一行 transform(x)/transform(y+1) 分别记录列 9/27 的参数和结果；outer(inner(x)) 在 Full/Full-only 中以 inner 结果供给 outer，默认 Base 不承担复杂表达式传播。精确比较来源名、目标名、行列、槽位及边数量。所有用例直接通过，没有新增生产缺陷或实现修改。

共享 call_sites.py 扩展三模式 Memory/SQLite Phase 1–3 验收，参数边连接对应参数节点，returns_to 分别指向 a/b/c，四个调用位置互不混淆。集成测试 1.88 秒（包 1.98 秒），为普通模式核心门禁。Python 全包非 short、相关 vet、格式与差异检查通过，覆盖率 90.7%，revision 保持 27。本批仅测试变更，未重复执行整个 parser 或工作区全量测试。证据文件：临时目录 mgcodesec-call-sites-index.json、mgcodesec-python-call-sites.out。

下一批审计关键字参数和解包参数的槽位归属，先用反例检查调用、参数和返回证据，避免将源码顺序误当作形参位置。

## 2026-10-14 Python keyword/unpacked argument slots

三模式反例确认：Base 漏收集关键字和解包参数，Full 将源码顺序误当成形参槽位。现在在现有 handleCall 中读取参数值，关键字、解包及解包后的参数使用未知槽位 0，确定的位置前缀仍使用 1-based 槽位。未实现按关键字名称匹配形参，不将未知槽位伪装成确定参数。Python 全包覆盖率 90.7%，extractor revision 28。下一阶段验证这些未知槽位经过 Phase 1–3 后的实际持久化结果，并审计关键字名称映射契约。

验收：parser 完整非 short 测试通过；codeindex analysiscontract、resolver/dataflow 全包及 Python/RouteRegistrationBackendParity 相关 indexer 回归通过（indexer 111.266 秒）；Python go vet、gofmt 和差异检查通过。未运行整个 workspace 全量测试。parser 日志位于临时目录 mgcodesec-python-arguments-parser.log。
## 2026-10-14 Python unknown argument slots: Phase 1–3

新增共享 argument_shapes.py 及 assertPythonArgumentShapes，复用既有三模式 Memory/SQLite 核心门禁。精确断言六条参数边的来源、槽位、目标、行列和 owner：关键字、解包以及解包后的参数保持槽位 0、目标为 callable；确定的首个位置参数连接 first 参数节点。六种组合全部通过，无生产修改，Python revision 维持 28，覆盖率沿用上一批 90.7%（本批未复测）。JSON 首次耗时 2.28 秒（包 2.392 秒），保留普通模式核心门禁。证据：临时目录 mgcodesec-argument-shapes-index.json。

审计发现 resolver/dataflow 仅按 MetaArgIndex 映射形参，尚无 Python 关键字名称到形参的消费路径。MetaArgNames 是通用名称列表，不能直接当作已定义的逐实参映射契约。下一阶段先建立重排关键字、仅关键字形参、位置专用形参及解包混用的反例矩阵，再设计名称证据与 resolver 消费规则；未知解包保持保守。此测试批次不重复运行整个工作区全量。
## 2026-10-14 Python variadic parameter identity

关键字参数审计发现前置缺陷：extractPyParamName 将任意可变形参写成 *args/**kwargs；带注解的可变形参未生成参数节点，函数体按裸名引用也未绑定。新增三模式红测后修复：保留 *items/**options 等真实声明名，递归读取 typed_parameter 内的 splat pattern，统一以去星号名称建立正文绑定，MetaVariadic 根据声明名前缀识别。沿用现有文件和入口，没有新增生产文件。

Python 全包非 short 通过，覆盖率 90.7%，revision 29。共享 argument_shapes.py 增加带注解的 forward_shapes，验证 Phase 1–3 参数来源与 first/second 目标。关键字名称到形参的映射仍未实现；下一阶段建立重排、仅关键字和位置专用形参的映射契约，避免仅按名称连接不允许关键字传入的参数。

本批最终验收：parser 完整非 short 测试、analysiscontract、三模式 Memory/SQLite 集成以及 Python/indexer go vet 全部通过。集成测试 JSON 耗时 28.96 秒，为确定性核心回归，保留普通模式；未运行整个 workspace 全量。日志：临时目录 mgcodesec-variadic-parser.log、mgcodesec-variadic-index.json。格式和差异检查通过。
## 2026-10-14 Python keyword argument binding

新增 argument_name（单条 arg_of 的显式关键字名）和 parameter_kind（positional_only、positional_or_keyword、keyword_only、var_positional、var_keyword）事实。Python 从 AST 分隔符和 splat 声明提取类别，实参保留未知 MetaArgIndex=0 与独立名称证据；resolver 只对已解析目标的唯一同名、允许关键字的参数改写端点。位置参数不会按序号连接 keyword_only/var_keyword；缺类别、未知名称、动态解包不伪造命名映射。本次不展开 **kwargs 字典，也不实现整个调用的重复赋值或签名合法性判定。

红测证实重排关键字未连接形参、同一来源的两个关键字参数被合并。共享 EdgeRelationIdentity、DataflowEdgeIdentity 和 CallArgumentFact 去重现都保留名称；无名称的旧身份不变。未新增生产文件或包。Python revision=30、ParserContractRevision=23、ResolverRuleRevision=23。Python 全包覆盖率 90.8%；参数类别、resolver 禁止映射与共享去重测试通过。Memory/SQLite 的默认、Full、Full-only 集成通过，JSON 耗时14.40秒，为核心门禁，保留普通模式。

下一阶段审计跨文件关键字映射以及仅关键字必填参数的 arity 证据，补复杂表达式关键字与解包混用反例；不得将本批标为 Python 全部语义完成。

最终验收：parser 与 codeindex 完整非 short 测试均退出 0；相关 go vet、gofmt、差异检查通过。未执行 semantic/mgsast 全量。日志位于临时目录 mgcodesec-keyword-parser.log、mgcodesec-keyword-codeindex.log、mgcodesec-keyword-index.json。
## 2026-10-14 Python keyword arity and cross-file binding

红测确认：函数参数计数将 /、* 分隔符计为必填参数，带注解的 *items/**options 误判为固定参数。现在通过共享 arity.CountFieldParameters 和 Python 专用分类器计数；方法继续排除既有 self/cls 隐式接收者，复用同一分类规则，删除重复的范围构造逻辑。必填关键字参数计入最小数量，默认参数只计入最大数量，可变参数保留开放上界。

TestPythonKeywordArity 精确断言 keyword=1..2、mixed=2..3、variadic=1..*、method=1。共享 keyword_api.py/keyword_client.py 验证跨文件导入、重排名称、默认值、复杂表达式和 **extra：默认模式保留简单来源，Full/Full-only 补齐复杂表达式来源；未知解包保留 callable 目标。Memory/SQLite 六种组合通过，核心集成耗时 4.77 秒（包 4.951 秒），保留普通模式。Python 全包覆盖率 90.9%，revision 31；公共 parser/resolver revision 保持 23。

下一阶段审计实例/类/静态方法接收者对参数槽位的影响，以及同一调用中重复关键字/位置赋值的证据边界。当前 arity 是数量范围，不代表已验证所有 Python 调用合法性。日志：临时目录 mgcodesec-keyword-import.json。

最终验收：parser 完整非 short 测试退出 0；跨文件三模式 Memory/SQLite、analysiscontract 和相关 go vet 全部通过。格式与差异检查通过。未重复执行整个 codeindex/workspace 全量。parser 日志：临时目录 mgcodesec-keyword-arity-parser.log。

## 2026-10-14 全语言审计与 Python 接收者参数

复核现有全语言字段读写、作用域、导入绑定、类型关系及语言专用调用/框架契约；languages 与 testdata-parser 非 short 回归通过。12 个包精确覆盖率门禁通过，Python 为 2501/2752，其余计数见当前账本。

Python 最小反例确认：普通函数/静态方法的 self、cls、_ 被按名字漏掉，而自定义实例/类方法接收者误占显式参数槽。现统一通过 pyImplicitReceiver 按直接类成员、首参数及静态方法装饰器判定；声明计数、参数节点、值流参数初始化共用该规则。TestPythonReceiverParameterRoles 与跨文件 receiver_parameters.py 在默认、Full、Full-only 及 Memory/SQLite 下精确验证来源、目标和槽位；核心集成约 10.24 秒，作为正确性门禁保留普通模式。Python revision=32，公共 parser/resolver revision=23。

审计结论仅覆盖当前静态提取契约，不等于完整运行时语义：动态装饰器/装饰器别名、重复关键字与位置赋值的调用合法性、运行时定义替换仍不声明已解决。九包文件数结构例外按用户要求保留，不拆包。历史 mgsast 回执重放计数偶发失败未确认根因，不因一次复跑通过删除记录。四模块统一全量门禁正在执行，结果随后补录。

最终验收（2026-10-14）：关闭 npm 更新提示后执行 script/go-test-workspace.ps1 -CountOne，退出 0，WORKSPACE_TEST_RESULT=PASS，耗时 1949.93 秒。前端安装/构建、四模块编译、架构与工具契约检查、parser/semantic/codeindex/mgsast 完整非 short 测试、四模块 go vet、12 包精确覆盖率门禁全部通过。测试前最后改动仅调整两个新增测试的导入分组。未拆包，未提交变更。

日志：C:/Users/jackma/AppData/Local/Temp/mgcodesec-final-workspace-audit-retry.log；各模块详细日志位于 C:/Users/jackma/AppData/Local/Temp/mgcodesec-67e4a416b8984218804782839a90b8ad。首次 npm 提示中止的日志为 mgcodesec-final-workspace-audit.log。本轮约定契约审计及测试目标完成；运行时建模边界与九包结构债继续作为明确例外，不宣称所有语言运行时语义或全部结构规范完成。

## 2026-10-14 Python decorated receivers and argument conflicts

红测确认 @static_alias 等未知装饰器下首参数被错误排除，导致 arity、param_of 和 arg_of 丢失。现在仅对无装饰器、明确 @classmethod 或 @property 的直接类成员排除首个隐式接收者；其他装饰器保留显式参数证据，不猜测运行时绑定方式。TestPythonReceiverParameterRoles 在默认、Full、Full-only 模式通过；共享 receiver_parameters.py 的 Memory/SQLite 六种组合验证别名路径。Python extractor revision 33。任意装饰器的运行时替换规则仍未实现。

同一调用中的位置与关键字双重绑定被 resolver 同时提升到同一形参，红测确认了错误确定性。MaterializeParams 现在仅对同调用点、同形参且同时有位置/关键字角色的边保留 callable 目标；其他实参仍逐条按既有规则处理。单元和三模式 Memory/SQLite 索引回归通过。ResolverRuleRevision=24。重复显式关键字、动态 ** 解包与整次调用是否合法仍不是当前图契约的已验证结论。

## 2026-10-14 风险收口最终验收

Python 最终覆盖率 2503/2754（90.89%）。四模块统一非 short 门禁 `script/go-test-workspace.ps1 -CountOne` 通过，耗时 1920.69 秒；parser 完整测试、vet、编译、架构检查及 12 个语言包（含 JavaScript routing）覆盖率均通过。日志：`C:/Users/jackma/AppData/Local/Temp/mgcodesec-risk-closeout-workspace.log`。未拆包；九包文件数限制仍作为用户明确保留的结构债。动态装饰器运行时替换、重复显式关键字、动态 `**` 解包等仍不纳入静态提取结论。

## 2026-10-14 剩余 Python 边界评审

对照 `vulndemo/others/route-registration-contracts` 与现有 parser/indexer 回归后，确认 `argument_shapes.py`、`keyword_client.py` 已覆盖未知位置和 `**` 展开保持不确定，`rebound.py`、`module_rebound.py`、`chains.py` 已覆盖源码可见的局部/模块重绑定。尚有一项可静态证明的缺口：`pyImplicitReceiver` 仅识别字面 `@classmethod`/`@property`，未解析 `class_alias = classmethod; @class_alias`，可能把绑定接收者误计入 arity 和参数槽位。下一批建议仅解析可证明且未重绑定的模块级内置 classmethod 别名，并验证参数节点、调用实参及 Memory/SQLite；任意 decorator 执行、`exec`/monkey patch 和重复显式关键字不纳入实现范围，除非真实项目样例证明影响。

## 2026-10-14 Python module-level classmethod alias

红测确认 `class_alias = classmethod` 后使用 `@class_alias` 会把隐式 owner 错计入方法 arity 和形参槽位。接收者绑定逻辑移入同包 `receiver_binding.go`，以满足单文件 400 行限制；只识别源码中直接、模块级且未被后续直接/条件赋值重绑定的别名。别名被覆盖或模块名 `classmethod` 被覆盖时保留显式参数，不尝试执行任意 decorator。`TestPythonClassmethodAliasReceiver` 覆盖稳定别名、别名重绑、内置名遮蔽与条件重绑，默认、Full、Full-only 均通过。跨模块 fixture 验证方法 arity、`param_of`、调用与 `arg_of` 参数位置在 Memory/SQLite 三模式一致。Python revision=34；包覆盖率 2557/2837（90.13%）。

## 2026-10-14 Python builtins classmethod import alias

最小反例确认 `from builtins import classmethod as cm` 后的 `@cm` 将 `owner` 错计入 arity 和 `param_of` 槽位。`pyModuleClassmethodAlias` 现复用已有 import binding 解析，只识别模块路径精确为 `builtins`、导入符号为 `classmethod` 的直接绑定；其他模块来源或别名重绑定仍保留显式 receiver。默认、Full、Full-only parser 测试通过；共享 fixture 的 Memory/SQLite 三模式验证方法 arity、参数槽位、调用和 `arg_of`。Python extractor revision=35，覆盖率 2579/2851（90.46%）。parser 完整非 short 测试与 Python `go vet` 通过。

## 2026-10-14 Python chained classmethod alias resolution

红测确认模块导入扫描遗漏未出现在装饰器表达式中的新绑定名，导致 `from builtins import classmethod as cm` 后的 `class_alias = cm` 丢失内置身份。现按 AST 顺序应用每个模块导入绑定，再处理赋值及重绑定。直接导入、qualified builtins、链式别名、直接与条件重绑定均在 default/Full/Full-only 回归中验证。共享 `receiver_parameters.py` 覆盖链式别名的 persisted arity、`param_of`、calls 与 arg_of 槽位/端点。Python revision=36；全包覆盖率 90.7%。parser 完整非 short 测试、codeindex analysiscontract/indexer/resolver-dataflow 完整测试及相关 vet 均通过。动态导入、exec 与运行时 monkey patch 仍保守未知。

## 2026-10-14 Python deleted decorator aliases

红测确认模块级 `del class_alias` 后，静态绑定扫描仍保留旧的内置 classmethod 证据；另一反例确认 try/except 内部的导入可能重绑定旧别名，而扫描原先只识别直接顶层导入。扫描现识别 `delete_statement`，只使直接名称及 tuple/list 解包目标失效；并用既有 import binding 提取器识别控制流中的模块名写入。对象属性删除不会误判为删除局部名称。删除与条件导入重绑定在 default、Full、Full-only 下通过。Python extractor revision=38；全包覆盖率 90.6%。parser 完整非 short 测试、codeindex analysiscontract/indexer/resolver-dataflow 完整测试及两模块相关 vet 均通过。

## 2026-10-14 Python builtins attribute deletion

`del bi.classmethod` 的失败回归证明，仅跟踪模块别名是否重绑定不足以确认 `@bi.classmethod`：删除已导入 builtins 模块上的属性也会改变解析。删除分析现仅在接收者已被证实为 builtins 模块别名时，使该模块成员证据失效；删除普通对象属性不视为本地变量删除。default、Full、Full-only 回归通过。Python extractor revision=39；包覆盖率为 90.4%，parser 完整非 short 测试、codeindex analysiscontract/indexer/resolver-dataflow 完整测试及相关 vet 均通过。

## 2026-10-14 Python exhaustive classmethod alias branches

红测确认简单 `if/else` 两臂都将同一模块别名直接绑定到 `classmethod` 时，旧扫描仍丢弃确定证据，令方法显式参数槽位偏移。现仅合流条件为简单标识符、存在 `else`、每臂仅有一条对同名别名的直接赋值，且 RHS 两边均静态解析为内置 `classmethod`；冲突分支、无 `else`、复杂条件和嵌套语句仍保持未知。模块扫描同时只关注 decorator 表达式的实际根绑定，避免将赋值后重绑来源名称误当作别名对象被重绑。default、Full、Full-only 的稳定/冲突用例通过；共享 `receiver_parameters.py` 在 Memory/SQLite 下验证持久化 arity、`param_of`、`calls`、`arg_of` 槽位。Python extractor revision=40，包覆盖率 90.3%。本批只运行 Python 包与针对性的索引 parity 测试；按用户要求，全工作区测试留待静态语义审计完成后执行。

## 2026-10-14 Python classmethod alias loop and finally audit

新增三模式回归确认模块级 `for` 目标重绑定及 `finally` 中的赋值都会撤销旧 decorator alias 证据；异常目标与无关异常目标已有正反测试。本批未发现新的生产缺陷，未改变持久化事实，Python extractor revision 保持 41。`TestPythonClassmethodAliasReceiver`、Python 全包非 short（90.5%）及 `go vet ./languages/python` 通过；codeindex analysiscontract、Memory/SQLite 的 default/Full/Full-only parity 与相关 vet 通过。按用户要求，全工作区测试留到静态语义审计完成后运行。
## 2026-10-14 Python with-as decorator alias rebinding

红测确认模块级 `with context as class_alias` 会覆盖旧绑定，但扫描器未识别 `with_item` 中的 `as_pattern`，导致后续方法被错误当作 classmethod 并排除 owner。现统一扫描 AST `as_pattern.alias`，同时处理 `except ... as name` 与 `with ... as name`，避免两套特殊分支。default、Full、Full-only 精确断言 arity 与参数槽位通过；共享 `receiver_parameters.py` 的 Memory/SQLite parity 验证持久化 arity、param_of、calls、arg_of。Python extractor revision 从 41 升至 42；全包非 short 覆盖率 90.5%，Python 包 go vet、codeindex analysiscontract/indexer parity 与相关 vet 通过。全工作区测试仍留待静态语义审计完成后运行。
## 2026-10-14 Python type-alias rebinding and control-flow audit

红测确认 Python 3.12 `type class_alias = object` 覆盖模块名后，旧 classmethod 别名证据仍被使用，导致 owner 参数被错误排除。现将 `type_alias_statement.left` 纳入既有名字绑定扫描；不增加生产文件，`receiver_binding.go` 为 398 行。default、Full、Full-only 回归通过。循环 `else` 和 `try/else` 写入反例也通过，确认递归扫描会保守失效旧证据。共享 fixture 在 Memory/SQLite 下验证 with-as 与 type-alias 重绑定后的 arity、param_of、calls、arg_of；Python extractor revision 从 42 升至 43。Python 全包非 short 覆盖率 90.5%，parser Python 包与 codeindex parity/vet 均通过。workspace 全量仍待静态语义审计完成。
## 2026-10-14 Python walrus decorator-alias rebinding

新反例发现 `named_expression` 的目标字段为 `name`，而统一模块绑定扫描误读 `left`，导致 `(class_alias := custom)` 未清除旧 classmethod 证据。现对 walrus 按其 AST 字段取绑定目标；同时验证多个 context manager、循环 `else`、`try/else` 的目标扫描。default、Full、Full-only 回归通过。此修复与 type-alias 变更同批，Python extractor revision 保持 43；全包覆盖率 90.5%，parser Python 包和 codeindex parity/vet 通过。`receiver_binding.go` 恰为 400 行。
## 2026-10-14 Python match-pattern decorator alias audit

红测确认裸捕获模式 `case class_alias` 会绑定模块名并覆盖旧 classmethod 证据；qualified value pattern `case module.class_alias` 不绑定该名称，必须保留原 alias。现仅在完整 `case_pattern` 文本等于目标名称且不是 `_` 时视为捕获，解构捕获通过嵌套 pattern 回归；qualified value pattern 保持已解析。此前同时验证多目标 with、loop else、try else、嵌套控制流。default、Full、Full-only 全部通过，Python revision 43、覆盖率 90.5%，Python 全包、Memory/SQLite parity、相关 vet 均通过。此处收口仅覆盖可静态识别的模块级 decorator alias 重绑定，不涵盖动态执行与任意 decorator 运行时行为。
## 2026-10-14 Python static decorator alias audit final gate

The in-scope module-level alias writes are audited across assignment, augmented assignment, walrus, imports/deletion, def/class declarations, loop targets, except/with `as`, type aliases, match captures, and nested if/try/loop/with branches. Python coverage is 2651/2929 (90.51%). `script/go-test-workspace.ps1 -CountOne` passed: compile regression, parser/semantic/codeindex/mgsast complete non-short tests, all four module vet checks, architecture/diagnostic contracts, and all 12 language-package coverage thresholds. Workspace duration 1878.62s; compile duration 583.97s. Logs: `C:/Users/jackma/AppData/Local/Temp/mgcodesec-81874c79a75a4ea2aba3fc9b564a7692` and `C:/Users/jackma/AppData/Local/Temp/mgcodesec-e97c0b0ccdad4aab88b19625ab1a34b0`. Runtime decorator execution, dynamic imports, exec, and monkey patching remain outside the static alias audit.

## 2026-10-14 Remaining-language P0/P1 audit: Go import alias scope

P0/P1 review found Go call classification consumed a file-wide import alias map without checking lexical shadowing. A local parameter or nested-block declaration named `fmt` could therefore turn `fmt.Println()` into an imported package function. Calls now consult the existing lexical declaration/scope evidence before applying imported-package target metadata. Scope starts after short-var, range-clause, and var-spec declarations, so the imported alias remains visible in the initializer; after the declaration it is shadowed, and the enclosing import becomes visible again after an inner block.

Hard-coded parser regressions cover parameter shadowing, nested-block shadowing/restoration, and short-var/var initializer timing. Go package tests pass. A `go-flow/ImportAliasShadow.go` fixture plus Phase 1–3 indexing regression preserve the unresolved method target and local receiver metadata. Go extractor revision advances from 50 to 51 because persisted call target identity/classification changes. This is the first language in the remaining-language audit; runtime-only cases listed in the current plan are excluded.

## 2026-10-14 Remaining-language P0/P1 audit: C#, Kotlin, and Java imports

C# namespace-local `using` aliases were being treated as file-wide by deferred call resolution. Alias visibility now follows the containing namespace, local parameters shadow aliases, and parser-owned `import_local_name` evidence tells the resolver when an alias is explicitly usable or out of scope. Resolver import matching honors that evidence instead of re-deriving aliases from receiver text. Kotlin no longer treats an uppercase local callable shadowing an imported alias as a constructor. Java static import declarations now trim the `static` modifier before persisting the import path.

Parser regressions cover namespace alias visibility plus parameter/local-variable shadowing, Kotlin uppercase callable shadowing under function/lambda/catch bindings and restoration after a nested lambda, and Java static-import binding consumption. C# local-declaration lookup now reads the AST's `variable_declaration` child and compares Tree-sitter node identity rather than wrapper pointers. `vulndemo/others/import-alias-audit` plus a Phase 1–3 indexer regression checks persisted calls and import bindings. C# extractor revision advances 29→30, Kotlin 12→13, Java 28→29, and ResolverRuleRevision 24→25. Coverage is C# 1980/2195 (90.21%), Kotlin 2088/2315 (90.19%), Java 2581/2866 (90.06%). Full workspace gate passed on 2026-10-14 (`-CountOne`, non-short) in 1927.00 seconds with all four modules' full tests and vet, workspace compile regression, architecture checks, and all 12 parser coverage gates ≥90%; logs are under `C:/Users/jackma/AppData/Local/Temp/mgcodesec-d00fae3c0f4f47beb87efcfcbdf0390d`.

## 2026-10-14 SQL callsite owner byte-range audit

A reproduced C# regression showed that SQL callsites on one physical line were all assigned to the first method because ownership used only the line number. The shared SQL callsite scanner now exposes exact byte offsets; `FunctionBodyIndex.FindEnclosingFuncAtByte` selects the smallest indexed AST declaration containing the offset. JavaScript, TypeScript, Java, C#, PHP, Python, Rust, and Go SQL adapters now use source-position ownership. Regression tests cover same-line methods/functions for C#, Java, JavaScript, TypeScript, PHP, Rust, and Go; Python definitions cannot be declared as sibling functions on one line. A C# vulndemo fixture verifies ownership survives Phase 1–3 indexing.

Extractor revisions were advanced for all affected languages: Go 52, Java 30, JavaScript 10, PHP 33, Python 44, Rust 38, TypeScript 97; C# remains at 31 from this audit's initial change. The legacy line-based shared API remains only for unit tests; no language production adapter calls it. Further audit remains for SQL calls inside unindexed nested callables and for other line-based framework callsite emitters.

## 2026-10-14 Nested callable SQL and Go event ownership

PHP closures, Python lambdas, Rust closures, and Go function literals now participate in SQL callsite ownership by AST byte range. Python's framework PubSub path also resolves the concrete call node through the same callable index, preventing its duplicate event edge from retaining the outer function owner. Go SQL table facts, call edges, observability, flags, Gin/Gorilla routes, router facts, and WebSocket callsites use byte-offset ownership where their facts are emitted from call expressions. Go route scopes intentionally use the function/method-only index because route contracts reject closure nodes as scope owners. The callable index is cloned before adding literals so SQL processing cannot mutate the shared function-only route index.

Regressions cover PHP/Python/Rust/Go SQL calls inside closures, Python PubSub inside a lambda, Go same-line observability calls, Go calls inside function literals, and chi route closure scopes. Full package tests passed for Go, Python, PHP, Rust, Java, JavaScript, TypeScript, and C#. Extractor revisions advance to Go 53, PHP 34, Python 45, and Rust 39. Workspace-wide tests remain deferred until the agreed audit phases finish.

## 2026-10-14 PHP framework route ownership

Laravel and ThinkPHP route emitters now resolve their owner from each scoped call's AST byte offset through the PHP function-body index. Same-line methods registering distinct routes previously assigned both `EdgeEmits` edges to the first method; parser regressions cover both frameworks, and a `vulndemo/others/php-route-owner` Phase 1–3 integration test verifies persisted ownership. PHP extractor revision advances from 34 to 35. PHP package coverage is 90.1%; workspace-wide tests remain deferred until the callsite ownership audit closes.

Rust Actix builder route facts now resolve owners at the regex callsite byte offset through the Rust function-body index. A same-line sibling-function regression exposed both routes being assigned to the first function; parser and Phase 1–3 `vulndemo` regressions now verify distinct persisted owners. Rust extractor revision advances from 39 to 40; Rust package coverage is 90.2%.

Kotlin Ktor calls now resolve by route-call byte offset; Spring annotation routes resolve from the exact annotated method declaration. C# ASP.NET action attributes use their method AST declaration, and Azure Function triggers use the containing method at the trigger byte offset. Java `System.getenv` facts now use regex match byte offsets through the method-body index instead of line lookup and first-string search. Same-line regressions reproduce and prevent cross-method ownership for all four paths, with Phase 1–3 fixtures. Extractor revisions advance to Kotlin 15, C# 33, and Java 31; package coverage is Kotlin 90.2%, C# 90.3%, Java 90.1%.

## 2026-10-14 Rust tracing and channel event ownership

Tracing macros and channel calls now resolve their owner from the call AST byte offset instead of the line number. Event nodes and `EdgeEmits`/`EdgeListensOn` facts preserve the occurrence column, so two same-line `info!` events no longer collapse into one node. Same-line parser and Phase 1–3 index regressions cover two sibling functions; Rust extractor revision advances from 40 to 41. Focused Rust package and indexer tests pass. Workspace-wide tests remain deferred until the ownership audit closes.

## 2026-10-14 Python config and WebSocket callable ownership

Python config-key reads and WebSocket call facts now use AST byte offsets and the callable body index. Reads inside lambdas are owned by their closure; direct client WebSocket calls retain the call node's source column. FastAPI decorator and Django Channels route facts resolve their enclosing callable from the declaration/call offset. A shared `vulndemo/others/receiver-flow/python/LambdaConfig.py` fixture and Phase 1–3 integration regression verify persisted closure ownership. Python extractor revision advances from 45 to 46; Python package coverage remains 90.5%. Focused Python package/indexer tests and vet pass. Workspace-wide tests remain deferred.

Python ownership follow-up: callable ownership now uses executable body ranges rather than full declaration ranges. This keeps calls in lambda bodies on their closure while assigning lambda and nested-function default expressions to the enclosing function that evaluates them. Regressions cover both cases; Python package coverage is 90.3% after the current package run.

## 2026-10-14 C# event declaration ownership contract

A same-line event declaration and method reproduced a line-only owner lookup that emitted an invalid `EdgeEmits` relation from the method to an event field; the edge semantic contract rejected the extraction. Event declarations now emit only their field/container structure, not an emission fact. The regression passes, C# package coverage is 90.3%, and C# extractor revision advances from 33 to 34. Focused C# indexer tests pass; workspace-wide tests remain deferred.

## 2026-10-14 Go same-line type and value reference ownership

Go type instantiation, type-reference, and identifier-read facts now resolve their enclosing callable from the captured AST node byte offset. Reference edges preserve their source node, avoiding line-based reassignment when sibling functions share a line. A parser regression and the `vulndemo/others/go-flow/SameLineReferences.go` Phase 1–3 integration test cover two same-line functions. Go extractor revision advances from 53 to 54. The Go package passes with 90.0% statement coverage; focused codeindex integration passes. Workspace-wide tests remain deferred until the owner audit closes.

## 2026-10-14 Go reference owner follow-up

A same-line Go regression exposed a shared reference-candidate bug: callback-function and distinctive-constant references in the second function were deduplicated under the first function's line-derived owner. Shared reference collectors now accept AST owner resolvers and preserve each identifier source node. Go passes a resolver backed by its callable body index, including closures; Java and Python pass their existing exact callable-owner logic. Revisions advance to Go=54, Java=32, Python=47. Package coverage: Go=90.0%, Java=90.1%, Python=90.3%. Focused Go index integration, package tests, and vet pass. Full workspace testing remains deferred.

## 2026-10-14 Kotlin anonymous-function ownership

A Kotlin regression with two anonymous functions on one line reproduced that neither expression emitted a closure node, so calls and property reads were attached to the outer function. Kotlin now emits closure identities for `anonymous_function` AST nodes, recursively handles nested callable bodies, captures parameters correctly, and resolves call/property owners from the exact AST callable. Structural, BaseValueFlow, and FullValueFlow regressions pass. The Kotlin package passes at 90.3% coverage; focused Phase 1–3 indexing and vet pass. Kotlin extractor revision advances from 15 to 16.

## 2026-10-14 Callable-owner audit inventory closed

Remaining line-based lookups were classified. Python call/property owners are line-derived only for block-bodied definitions, which cannot share a source line; lambda and generator callable bodies use AST closure ownership. Go selector ownership is constrained by AST body ranges and source columns; identifier captures carry AST nodes, with line fallback only for absent captures. Shared reference-candidate collectors receive exact owner resolvers at every repository callsite. C#/Java/Kotlin/Rust range helpers remaining in declaration-index construction are not callsite owner decisions; unused line-helper wrappers remain compatibility utilities. No additional concrete owner defect was found. The focused language/index regressions and vet are green; proceed to full workspace acceptance.

## 2026-10-15 Callable-owner audit workspace acceptance

The prescribed `script/go-test-workspace.ps1` full non-short run passed, including frontend build, workspace compile regression, static architecture checks, parser/semantic/codeindex/mgsast tests and vet, plus language coverage gates. All 11 language packages and JavaScript routing meet the 90% coverage threshold. The first run exposed stale integration assertions for Java FullValueFlow stage totals and newly added same-line Kotlin Spring/Ktor fixture routes; assertions now accept the additional successful Java candidate and explicitly verify all six Spring and three Ktor contracts with source lines. The second full run passed: parser, semantic, codeindex, and mgsast tests/vet all green; coverage gate passed.

## 2026-10-15 JavaScript and TypeScript loop-local flow scope

Nested `for`/`while`/`if` tests reproduced flow binding leakage: an inner `let value` was used as the source of a call after its block, and a loop's `const row` replaced a same-named outer parameter after loop exit. JavaScript and TypeScript walkers now temporarily shadow lexical declarations in statement blocks and loop scopes, restoring only those bindings at scope exit while preserving writes to outer bindings. Default, FullValueFlow, and Full-only parser tests verify exact `arg_of` sources. A shared `vulndemo/others/nested-loop-flow` fixture and Phase 1-3 index test cover persisted facts. JavaScript and TypeScript package coverage remains 90.1%; extractor revisions advance to 11 and 98 respectively. After user-synchronized updates, the complete non-short workspace gate passed after migrating stale mgsast tests to the current `NONE + CODE` rule contract and restoring their missing fixture/rule paths. All module tests and vet passed; all parser language coverage gates passed.
## 2026-10-16 Workspace gate rerun and audit status

After the user disabled antivirus blocking, `script/go-test-workspace.ps1 -CountOne -SkipNpmInstall` completed successfully in full non-short mode (2434.69 seconds). Frontend build, workspace compile regression, static architecture checks, parser/semantic/codeindex/mgsast tests and vet, and all 12 language coverage gates passed. Coverage ranged from Go at 90.05% to Python at 90.34%; mgsast tests completed in 415.91 seconds. Vite emitted a large-chunk warning. The worktree remained clean before this documentation update.

At the time of that gate rerun, the current plan recorded the agreed P0/P1 static semantic contract audit as complete, and the rerun itself did not identify a new defect. A separate post-gate constructor-callsite audit then found the reproducible issue documented below; excluded runtime-dynamic behavior remains out of scope. Package-count debt is unchanged.
## 2026-10-16 Constructor callsite identity follow-up

A Phase 1–3 TypeScript fixture with two `new Box` expressions on one line reproduced loss of the second persisted instantiation. Resolver input deduplication used source columns only for Java; the replacement instantiation also discarded `SourceCol` and `ArgCount`. Callsite deduplication and resolved-callsite identity now use `SourceCol` for every language, and constructor replacement preserves its source column and arity. Parser and resolver regressions plus the persisted TypeScript test pass. `ResolverRuleRevision` advances from 25 to 26. The full workspace gate passed after this follow-up; details are in the 2026-10-16 acceptance record below.

## 2026-10-23 Java lexical binding: shared namespace contract (in progress)

The Java batch first extends the existing basetypes facts and modelutils/lexical authority, with no new production package. Names are keyed by scope, spelling, and explicit namespace throughout the builder, index, redirects, and ambient writes. LookupNamespace selects value/type/method; Lookup retains the default empty namespace used by Go, Python, JavaScript, TypeScript, and Kotlin. Unsupported categories produce unknown queries and validation errors, never proven absence. AdditionalDeclarations continues to hold overload source locations; overload applicability stays outside lexical lookup. LexicalVersion advances to 5 and ParserContractRevision to 37; no legacy decoding or migration is introduced. Java producer/consumer migration and language acceptance remain pending.

Structural preparation: Java currently has 33 production files (all individually below 400 lines). A Java-specific syntax package owns declaration syntax readers and type-name normalization, with exported AST readers consumed by the root and later lexical/framework packages. It depends only on basetypes and tsitter, never on the Java root. The root retains orchestration and current semantic behavior. Framework emission and declaration emission will be separated in later structural steps before producer semantics change. Tests calling syntax readers migrate to the same authoritative API rather than retaining production compatibility wrappers.

The syntax extraction reduces the Java root to 32 production files, with two production files in syntax. Root and syntax race coverage is 90.4% and 95.4%; vet and pipeline snapshot regressions pass. Shared lookup race coverage is 97.7%. Analysis-contract tests now cover malformed metadata, previous lexical identities, detached revision maps, and runtime callable-fallback policy mismatches; race coverage is 95.8%. The five existing language root packages and shared adapters, calltarget, and dual-store lexical review lifecycle pass in full non-short mode. Extractor revisions advance to Go 59, Python 51, JavaScript 15, TypeScript 102, Kotlin 19; resolver rule revision advances to 39. These are prerequisite results, not Java batch acceptance.

After flattening ImportMap's nested conditions while preserving behavior, the final Java/syntax race run reports 90.4%/95.3%; both remain above the 90% gate. Namespace regressions additionally assert declaration kind and reject substituting homonyms from other namespaces. Diff checks pass; Git emits existing line-ending conversion warnings.

Specification basis: Java Language Specification 25, sections 6.3, 6.4, and 6.5 (https://docs.oracle.com/javase/specs/jls/se25/html/jls-6.html). Repository grammar support must still be verified before the Java producer is implemented. This is a shared-contract step, not Java or six-language acceptance.

## 2026-10-22 Builtin callable materialization boundary

`system.ResolveBuiltinCall` checks global versus receiver call shape and qualified/shadowed targets without graph dependencies. Parser-owned function materialization only accepts function-shaped endpoints; method placeholders remain available for resolver binding instead of being collapsed to global builtin names. Same-file source homonyms are also deferred. Kotlin records receiver expressions for typed, explicit and unknown member calls. PHP exact builtin function materialization now preserves builtin evidence, upgrades weak Origin and clears stale unresolved/candidate markers; compiler-grade Origin is preserved. Source endpoint materialization does not inherit a target-only import-shadow flag. The Kotlin extraction snapshot intentionally changes because a callable placeholder is retained; other language snapshot digests remain unchanged. Existing builtin type attribution is unchanged.

## 2026-10-23 Java declaration and framework package boundaries

Java's root package now contains 18 handwritten production files; declarations, framework, and syntax contain 8, 7, and 5. `declarations.Context` owns per-file mutable state and exposes `EmitDefinition`, `EmitField`, and `EmitLocalVariable`. Pure parameter, return, parent-type and annotation readers and prunable named-node traversal belong to syntax. The root supplies the class callback to framework. No child package imports the root, and declarations does not import framework.

Framework entry points accept source, emitter and explicit callable-owner evidence. HTTP classification reuses `basetypes.FlowSemanticFact`; configuration line counting reuses `srcutils.LineAt`. Existing pipeline interfaces remain root adapters in handler.go. Temporal stays at the root until its legacy typeEnv and deferred-call inputs are migrated with lexical consumers; moving those inputs now would create a temporary duplicate model. This leaves two root file slots for lexical integration.

Declaration and framework black-box tests move to their owning packages and call the production Java pipeline. Direct declaration tests verify callback ordering, idempotent declaration emission, field deduplication and local emission. Syntax tests cover the new public readers and traversal boundaries. A test-function split initially mishandled braces inside Java raw strings; the split was corrected with string/comment-aware boundaries before rerunning all tests.

Full, non-short Java package tests, race, vet, pipeline snapshot regressions and AST checks pass. AST checks verify comments, function lengths, parameter counts and control nesting in all three child packages. The four package test suites jointly instrument Java production packages; distinct statement blocks are combined by package, never averaged across packages: Java 1564/1728 (90.51%), declarations 410/453 (90.51%), framework 464/501 (92.61%), syntax 224/235 (95.32%). Standalone test-package coverage differs because several tests exercise the root through external black-box packages: root 89.6%, declarations 82.6%, framework 92.2%, syntax 93.2%. These measurements describe structural refactoring, not Java lexical acceptance. Graph snapshot expectations and semantic revisions are unchanged by the move. Remaining work starts with the actual-grammar lexical matrix and producer.

J1 final independent test-package gate: constructor signature, Bean provision, documented constant and handler lifecycle tests raise standalone race coverage to Java 90.4%, declarations 90.3%, framework 92.2%, syntax 93.2%. All four meet 90% without joint instrumentation. Callable-owner composition tests stay in the root; the unused line-based findEnclosingFunc entry point and unused handler funcRanges field are removed. The actual JLS and installed Java grammar field inventory have been read for J2; producer and consumer migration remain outstanding.

## 2026-10-23 Java lexical counterexample matrix — J2

Added ten reusable Java sources and an independent oracle under vulndemo/others/builtin-binding/java: 52 namespace queries, two complete method targets and one explicit field target. Default tests validate real grammar parsing, source coordinates, declaration identities, overload positions and target signatures. Eleven inline syntax cases pin actual loop, resource, catch, lambda and pattern fields. No production behavior, contract revision or digest changes.

The java_lexical_acceptance build tag exposes the pending J3 gate. All ten file cases fail at the missing Java lexical snapshot; semantic queries have not executed. This is a recorded red gate, not passing binding coverage. Remove the tag after J3 implements the producer. Graph target and flow consistency remain J4/J5 work. Full Java race/coverage and vet pass with standalone package coverage 90.4%, 90.3%, 92.2% and 93.2%; the full workspace gate was not run for J2.

## 2026-10-23 Java lexical producer and consumers — J3–J5 acceptance

The new java/lexical package owns file-local declaration selection. Its Build(root, source) API depends only on syntax, basetypes and shared lexical facts. The root prepares the index before consumers run and persists through the existing file-node codec. Source name-token positions are retained independently of declaration spans; lexical_declaration metadata correlates graph declarations exactly, including multiline and same-line overloads. Implicit record fields use unknown declaration positions as required by the shared contract.

Value, type and method namespaces remain separate. Class members precede explicit imports; unresolved inheritance has a dynamic parent below own declarations. Member accessibility, overload applicability and inheritance graph resolution remain separate consumers. Static contexts preserve occupancy instead of claiming legal instance access. Explicit static imports supply receiver evidence only from parser-owned import facts.

Locals retain their own initializer occupancy; enhanced-for iterables and resource catch/finally regions use their real environments. Pattern scopes model if branches, short-circuit outcomes and unconditional return/throw exits. Record/switch patterns and pattern flows in loops or ternary expressions currently make the snapshot incomplete with diagnostics; no unsupported form is treated as absence. Flow scopes copy source identities and sort names to keep snapshots deterministic.

The legacy Java type_env.go and local declaration scanners are removed. Receivers, field access, captures, value sources, framework classification and Temporal receiver checks consume the shared query. Java resolver lookups select explicit namespaces and correlate exact graph identities. Incomplete selector receivers remain bounded unresolved candidates; they cannot become builtin or definite source targets. Existing locationless graph-only receiver tests still exercise independent graph evidence.

The default 52-query oracle passes; its temporary acceptance build tag is removed. All five Java package race tests pass with standalone coverage root 91.1%, declarations 90.3%, framework 92.2%, lexical 93.8%, syntax 93.2%. Lambda capture checks initialization at creation, so a later outer assignment cannot initialize an earlier capture retroactively. Conflicting imports remain unknown. Core dual-store lifecycle checks cover complete target identities, parameter owners, return sources, edits/restoration, deletion/restoration, repeated resolution, memory clone and SQLite reopen with full edge and file-snapshot JSON comparison. A return-flow regression exposed wrong overload selection after endpoint resolution; materialization now uses the preserved original caller and exact callsite.

Parser contract 38, resolver rule 40 and Java extractor 33 invalidate affected results; lexical format remains 5. The Java golden changes only after an independent semantic oracle and a projection restoring the previous graph digest pass. Java has 18 root production files and four lexical files; AST checks find no functions above 100 lines, more than five parameters or more than three control levels. Temporal remains a root call adapter consuming shared selected receiver facts. Java-specific indexer checks pass; expanded indexer tests expose Kotlin failures, so no whole-package/workspace success is claimed. See codeindex/TODO/[已实施]Java词法绑定验收记录.md for the exact scope.

## 2026-10-16 Constructor callsite identity — workspace acceptance

The full non-short `script/go-test-workspace.ps1 -CountOne -SkipNpmInstall` gate passed in 1,736.67 seconds: frontend build, compile regression, architecture checks, all four modules' tests and vet, and all language coverage gates. Coverage: C 90.11%, C++ 90.20%, C# 90.29%, Go 90.05%, Java 90.10%, JavaScript 90.13%, JavaScript routing 90.08%, Kotlin 90.28%, PHP 90.06%, Python 90.34%, Rust 90.19%, TypeScript 90.11%. The first run surfaced a stale DVWA dynamic-dispatch baseline: preserving distinct source-column callsites reveals two separate `b('0x2')` sites on one minified line. The baseline is now 15 dynamic edges, 13 unknown keys, and 15 boundaries; its focused test and the subsequent full gate pass. Vite emitted only the existing large-chunk advisory. Nine package-count exceptions remain unsplit by scope.
## 2026-10-24 Real-project PHP, C and C++ extraction corrections

PHP traits now use the existing class/interface member producer, preserving abstract declarations and exact call owners. C arity treats only a bare unnamed `void` parameter as an empty parameter list; named and unnamed `void *` parameters count normally. C++ lexical declarators reject missing recovery tokens, flow traversal stops at nested function definitions as well as lambdas, and definition queries include pointer/reference return wrappers. No alternate resolver or package boundary is introduced.

Independent regressions cover each correction. Real-project truth preserves the original declarations: C++ namespace and PHP canonical type-name normalization only correct serialized identities. TinyXML2 export macros remain unexpanded; recovered header members are recorded as missing declarations rather than silently relabeled as top-level functions. This is a measured preprocessing capability gap, not a confirmed binding. Parser contract 48, PHP extractor 37, C extractor 6 and C++ extractor 23 require graph rebuilds; resolver revision remains 47.

## 2026-10-25 Export annotations and C# member evidence

The optional pipeline SyntaxNormalizer receives the initial AST and returns an offset-preserving parse buffer. C++ alone implements it, masking locally declared object-like macros whose every observed replacement is empty or a recognized visibility annotation. Original bytes remain the source of graph text and ParseTree.Source. Unknown replacements, function-like macros and undefinitions are not expanded. This is bounded syntax recovery, not build-configuration preprocessing; damaged directives, continuation lines and imported macro definitions remain unsupported.

C# emits explicit outer-type defines edges for nested declarations, a nongeneric top-level partial marker, and the declared this-parameter type for static extension methods. Source declaration/call arity is unchanged. Existing producers, graph contracts and package responsibilities remain authoritative; one export-annotation file is added to the C++ package without creating a new production package. Parser contract 49, C++ extractor 24 and C# extractor 38 require graph rebuilds.

## 2026-10-25 Conservative C++ redeclaration facts

C++ records an explicit body flag, qualified out-of-line definition flag and a strict supported callable shape. The first equivalence domain uses builtin parameter/return types, preserving pointer/reference and member cv/ref qualifiers. Templates, aliases and custom parameter types, compound declarators, variadics, damaged declarations, anonymous namespaces and conditional branches do not claim equivalence. A file-level empty ifndef/define include guard is recognized separately from build conditions. Source node identity, locations and arity remain unchanged. Cross-file matching belongs exclusively to codeindex. Parser contract 50 and C++ extractor 25 require graph rebuilds.
# Read-only operation anchors (2026-10-27)

- `pipeline.SourceOperationSpans` reuses each registered handler's grammar and GrammarRouter. It returns parser-owned syntax ranges and does not infer reachability or propagation.
- Candidate operations are expression, assignment, variable-binding and return grammar categories. Operations containing compound scopes are excluded. Ranges are bounded to 32 line transitions and 8,000 bytes; syntax errors fail explicitly.
- Grammar names, category fragments and diagnostic text are named constants owned by the syntax capability. No language, framework, import alias or API name is selected in the verifier.
- Real grammar unit regressions cover Go, Python, JavaScript and TypeScript. This does not claim end-to-end audit coverage for all registered languages.

## Source operation syntax ownership (2026-10-27)

- Optional pipeline.SourceOperationSyntaxProvider declares exact grammar operation/scope identities in each language handler. There is no generic substring-based language fallback.
- Both indexing and syntax queries reuse ExtractPipeline.parseSource for GrammarRouter and offset-preserving SyntaxNormalizer behavior.
- Oversized operations preserve available smaller facts and return ErrSourceOperationBudget; absent descriptors return ErrSourceOperationUnavailable. Syntax ranges are source anchors, never propagation proof.
- Registry integration covers Go, Python, JavaScript, TypeScript, C, C++, C#, Java, Kotlin, PHP and Rust using their actual grammars. Complete audit support is not implied by this parser-level test.


## 2026-10-28: Crashpool sidecars and shared route registration identity

- Isolated extraction now carries ConstValues and ImportBindingFacts through worker response, public Result and pool submission without altering parser-owned source positions. A real subprocess parity test asserts the complete collections against direct extraction; malformed transport and clean EOF have in-process coverage.
- Added graphrelations RouteSiteKey/RouteIdentityKey/RouteMethod/RoutePath as the shared codeindex RouteMap, resolver and query registration contract. Identity keeps scope/project/language/file/line plus normalized path/method; unlocated facts retain their IDs. The shared RouterDiagnosticMetadataConflict constant describes conflicting duplicate-route evidence.
- Changes are confined to existing crashpool, graphrelations and basetypes responsibilities. No grammar, language extractor, external dependency or additional package layer is introduced. Race regression coverage passed; crashpool package coverage is 82.2% and graphrelations is 91.0% in the final targeted profile.

## 2026-10-28：路由位置证据与引用快照

- 路由身份增加源码列或 authoritative 注册身份；缺少定位证据的事实使用自身 ID，防止同一行多次注册被猜测合并。方法和路径同时读取根级及嵌套契约元数据，契约名称回退遵守同一路径规范化规则。
- Go Gin 与 Gorilla Mux 路由将真实行列写入节点及 ID；CodeIndex 的契约投影保留列号，新增同一行同方法同路径的不同注册回归。未改动语法定义，Go 提取规则修订为 60，整体解析契约为 52。
- `MetaCandidateID` 统一结构化候选中的节点引用字段；图元数据复制支持类型化候选证据和映射列表，防止原子归并准备阶段修改原图。回归检查说明文本与候选原因不会因内容恰好等于旧节点 ID 而改变。

## 2026-10-29 Python 固定序列解构缺口

- Python 已知固定嵌套序列继续输出精确投影路径；含星号展开的 return 与解构 target 现在输出 `SourceGapSequenceProjection`，并将 gap 绑定到实际 `*other` / `*rest` 语法节点，不生成部分投影路径。
- `RequireTarget` 仅由 Python 描述器启用，保留 Kotlin/C++ 既有 gap 语义。`go test ./tsmgr ./languages/python -count=1` 通过。
# Callable source-operation literal boundary (2026-10-30)

- Exclude grammar-declared callable nodes from opaque value literals while extracting operation occurrences. Callable bodies remain scoped by the existing owner contract; string and comment interiors remain opaque. Real Go closure syntax regression passed.
# 2026-11-01 Route participant registration facts (in progress)

- Express, Hono and Fastify direct route events retain every syntactic argument after the path, including duplicates and dynamic expressions, with one-based source positions. Named expressions are syntax candidates, not resolved callable identities; other forms and roles remain unknown. The fact records registration syntax only and makes no middleware role or execution-order claim.
- The shared `basetypes.RouteParticipant` contract belongs to parser facts; the language-specific extraction remains in JavaScript routing. CodeIndex projects partial facts and conflict states, but actual middleware roles, other frameworks, and complete end-to-end acceptance remain open. JavaScript extractor revision advances to 25.

## FullValueFlow location bindings (2026-11-02, in progress)

- Subsequent Go changes include closure bodies in both flow passes and bind lexical function values to actual closure declarations. Uncalled literals do not create caller-to-result shortcuts. Channel send/receive values share a bounded allocation identity across immediately spawned literals; message alternatives remain candidate because schedules and execution are not proven. Pending receive subscriptions are capped and report explicit value-budget truncation.
- Lexical local definitions now retain the actual emitted node identity. This removes unresolved local IDs from memory bindings before indexer identity conversion. External parameter alias groups use declared reference types; value-type parameters do not gain an arbitrary shared alias group. Scope and context joining, named async functions and other callback forms remain unfinished.

- `basetypes.ValueBinding` owns operation, proof, typed key and uncertainty metadata; compact `DataflowFact` preserves these fields. Objects and actual read/write value nodes remain separate identities. No reads/writes access edge is promoted to value proof.
- `modelutils/valueflow` owns the bounded, AST-independent location state; language adapters depend on it and basetypes, never on graph stores or query engines. It performs exact strong updates, uncertain weak updates, deterministic candidate merging, value-copy snapshots and explicit budget truncation. The package currently has 100% statement coverage.
- The Go adapter resolves lexical allocation identities, pointer/slice/map aliases and value copies; actual source-anchored read/write nodes replace container-wide element assignment. Literal keys retain type and empty-string identity. External parameter reads remain candidate evidence. Composite initializers populate locations. Conditional lexical definitions retain entry alternatives; complete control-flow joins and multi-object alternatives remain work in progress.
- Frozen resource thresholds precede production changes; see `TODO/FullValueFlow值绑定契约与门槛-20261102.md`. Parser package tests pass. Source baseline rerun has 192 observations; location positives and provably distinct negatives now have explicit gates. Cross-function/callback/async gaps remain; this is not final acceptance.

## Route participant contract expansion (2026-11-01)

- Shared JS/TS registration syntax belongs in the existing `languages/langutils/jsts` capability package (12 production files), not a new per-framework query layer. Fastify hook properties preserve source field/array positions; these are not lifecycle execution ordering. Existing Go emitters retain raw syntax independently of legacy named-candidate extraction.
- `graphrelations` projects existing framework candidates with position zero and partial state. It never manufactures order, complete middleware chains, call edges, or proof of protection. This common boundary applies to every existing route event; unsupported forms retain unknown state.
- Typed and JSON-decoded participant metadata share one decoder in basetypes. Conflicting extractor observations are separately retained rather than dropped. Global parser revision 65 invalidates cross-language projection caches; Go/TypeScript extractor revisions advance to 70/110.
- Next.js app routes now accept repository-relative paths, including a root `app/` directory, so real indexing retains the exported handler rather than relying on a text fallback.

## Route participant acceptance closure (2026-11-01)

- Supersedes the initial in-progress milestone: the bounded static-fact scope is complete. The full workspace driver passed frontend build, all-module compilation, architecture checks, complete tests and vet. The eleven-language coverage gate passed (12 packages, 90.1%–92.0%). Unsupported lifecycle/execution relationships remain unproven; no execution or protection claim is introduced.
# 路由生命周期事实扩展

- 公共注册事件发射统一至 `tsemitter.NodeEmitter.EmitRouterFact`；语言包只负责 AST/框架证据。`modelutils/lexical.Package` 提供共享包级聚合；`graphrelations.AppendRouteParticipants` 保留既有 handler 和冲突备选。
- Python 在已有能力包增加 Flask 请求阶段和 FastAPI middleware/add_middleware；要求本地接收者构造器对应框架导入。Rust Axum 仅收集路由 AST 调用链上后续 layer/route_layer；后添加的路由不继承先前层。Ktor install 使用已导入的 application 扩展和实际词法 DSL 范围。
- Java 使用 addInterceptors 的 InterceptorRegistry 参数和导入身份；C# 使用 ASP.NET 导入和显式 IApplicationBuilder/WebApplication 参数。部署容器不能证明时发射 global 候选，不生成普通 Calls 边或证明控制有效。
- PHP Laravel 在已验证 Route facade 上提取路由局部及词法 group 链的 middleware，数组和动态表达式完整保留为候选，不猜中间件别名。
- 新文件分别归属各框架既有职责包；未增加业务分层。跨语言/跨模块样例统一放在 `vulndemo/others/route-lifecycle`，孤立 AST 边界用单元片段。公共参与者补充范围、阶段、注册位置及适用性标注，缺失仍为未知。
- 语义参考：[Flask 请求阶段](https://flask.palletsprojects.com/en/stable/reqcontext/)、[Spring 注册接口](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/servlet/config/annotation/InterceptorRegistration.html)、[ASP.NET 管线](https://learn.microsoft.com/en-us/aspnet/core/fundamentals/minimal-apis/middleware?view=aspnetcore-10.0)、[Axum route_layer](https://github.com/tokio-rs/axum/blob/main/axum/src/docs/routing/route_layer.md)。这里只存储语法候选，不把文档语义升级为当前程序的运行时证明。
## 2026-11-02 Conditional reference identities

- Bounded owner-local may-alias components retain both actual object identities after a conditional reference assignment. Reads retain field/typed-key separation and candidate proof; writes through joined objects are weak. Alias expansion uses MaxValues and MaxStates and reports explicit value-binding budget loss. Clones and returned identity lists have independent ownership.
- Persisted reference and operation nodes retain the actual bounded object component. The common value-binding rewrite owns scope changes for every identity; Phase3 replays only references preceding the actual call, using the same shared state authority. Configured Phase3 abstraction limits and remaining language adapters still require follow-up.
- Native JS/TS/Python/Java/Kotlin/C# fixtures exercise old/new object alternatives, distinct fields, callee reads and references established after a call. The current actual ten-language Memory/SQLite forward/reverse baseline passes 948 observations, including 120 new conditional-reference observations (`full-value-flow-conditional-reference-native-v4.jsonl`). This is targeted acceptance, not completion of all alias, callback or async mechanisms.
- TS/Kotlin preserve the previous lexical reference when assignment uses a new position node. Java/C# distinguish occupied lexical storage from an unknown runtime value without selecting absent or dynamic bindings; uncertain invocation arguments remain candidate facts and cannot be marked BaseComplete while missing. C# call-argument materialization now uses the same owned CallFact boundary as base facts.
- Parser contract 83, resolver 64; JS 34 / TS 118 / Python 65 / Java 46 / Kotlin 32 / C# 56. Whole workspace acceptance remains pending.

## 2026-11-02 Java invocation-bound expression values

Java full expression sources now use owned temporary call results and the existing CallFact returns_to materializer instead of callable-to-local value_flow shortcuts. Direct assignments retain their existing result target. Nested argument tests require the argument to be that exact bound result; callable shortcuts are rejected. The unchanged default context budget is enforced for the real nested-reference fixture on both stores and directions. Parser contract 99 and Java extractor 53 invalidate old graph facts.

## 2026-11-02 Owned value-definition diagnostics

Final W16 acceptance passed: complete parser tests (105 tested packages), vet and race on basetypes/tsemitter/Java/Go. Ten non-Go native baselines preserve 1532 observations; Java nested-reference combinations have no gaps or truncation and retain candidate proof. Frozen evidence is archived under W16-definition-attribution; actual engine effect scans remain excluded.

StageDiagnostic now retains the actual operation NodeID and source column. Completeness metadata preserves the original diagnostic throughout its owning callable instead of broadcasting a code to every file node. Missing ownership or reliable source ranges retain file-wide conservative attribution. This includes source/target nodes even if the omitted value edge is never traversed. Structured metadata is rewritten with canonical scope identities and decoded with errors preserved.

Java implicit construction initializes same-file instance fields only when lexical type selection is exact and constructors, inheritance, instance blocks and dynamic field initializers cannot introduce unknown effects. Literal/default initial values are anchored to each allocation separately. Unknown constructors retain definition losses. Go lexical variable/parameter identifiers use references while package storage stays reads. The changes reuse existing lexical selection, location state and emitters; no new traversal or production package was introduced. Parser contract 100, Go extractor 84 and Java extractor 54 invalidate prior facts.
## 2026-11-02 Conservative opaque values

Content-model follow-up: shared finite-port contracts belong to basetypes; signature validation stays in langmeta/internal/metaconfig and runtime metadata uses the existing stdlib catalog loader. Effects distinguish external response content from request arguments and explicitly enumerate covered return slots. No new catalog loader or AST traversal is introduced.

FullValueFlow postprocessing retains object-to-read candidate provenance for actual reads that lack definitions. It reuses the emitted location identity, field and read node; no fields or definitions are invented and original missing-definition diagnostics remain. Callable admission is persisted for the resolver, so base extraction cannot activate opaque-call propagation. The existing stage budget covers these additional edges.
# External content follow-up boundaries (2026-11-02)

## W20 generic boundaries and HTTP adapters (2026-11-03)

JS and TS retain distinct walkers. Their adapters select actual receiver values and existing inline callable identities; shared endpoints owns exact occurrence matching and closure precedence. Local resolved method targets remain authoritative. TypeScript flow-created parameters carry their real argument positions. No callback execution is verified by registration and query filtering is unchanged.

Java and C# record actual constructor calls, argument slots and constructed result values through existing CallFact materializers. Unknown constructor dependencies remain opaque candidates; no constructor body or library-specific AST rule is invented. Shared opaque result obligations are distinct from original return bindings and do not duplicate receiver payload metadata. Other language adapters only refine lexical receiver values at actual source occurrences.

The common missing-read fallback follows earlier same-owner lexical object bindings without merging unrelated allocations. Go captured and loop effects reuse location state and budgets. fasthttp v1.58.0 package functions enumerate body return slot 1 independently of status and error. Full regression, coverage and resource acceptance remain required before marking W20 complete.

C and C++ mutable pointer adapters use tsemitter.LocationValues.OpaqueCallEffects with actual lexical objects and argument positions. The shared authority reads prior content before candidate output writes, retains unrelated objects and reports the source operation as opaque. C++ function-valued arguments reuse existing callable entities at their declaration positions. Go nested result locals explicitly retain their caller source only for unresolved external values; known local functions preserve their original callee source. Configured fasthttp Client/HostClient and Request/Response APIs add signatures, not unconditional exact content models.

Known container keys cannot inherit an aggregate lexical value merely because that value is bound to the allocation. Missing-key reference recovery requires an actual call-result binding for that lexical value; original object provenance and missing-definition evidence remain. This retains unknown response subscript propagation without joining distinct literal array slots. The JS/TS array_initializer_distinct native cases remain negative regressions.

W20 final acceptance passed complete Parser/Semantic/CodeIndex/MGSAST regression, related race, vet and architecture gates. Resource/source timing gates ran independently for three repetitions without changing thresholds. Modified extractor package coverage is at least 90%; shared package coverage is at least 80%. The final four profiles use the same production source. W20-generic-http archives the evidence; actual MGSAST engine-effect scanning remains excluded.

Resty follow-up (authorized tasks 1–3): externalapi carries ContentModel through the existing metaconfig loader and fingerprint; thirdparty remains package classification only. The pinned reference is Resty v2.16.5. Semantic-major import suffixes use one shared Go heuristic in both import collection and binding emission; explicit aliases/configuration still take precedence and heuristic names are not dependency-declared names. Short-variable aliases reuse lexical binding evidence. Full-flow nested expressions receive source-anchored first-result locals rather than treating a shared callee as a value. Nested call identity includes the closing byte, and repeat processing cannot replace a pre-call receiver with its own post-call write. No Resty AST special case is introduced.

- Content effects retain a written-prefix extent and a declared length return slot for partial reads. Unknown intervals remain candidate evidence rather than complete-buffer definitions.
- Go emits actual receiver/argument post-call writes and invocation identities; the existing externalflow interpreter owns receiver/argument/return content semantics. Catalog loading and signature validation remain in stdlib/metaconfig.
- Scanner and Decoder object identity uses existing factory return types and lexical receiver binding. No second AST walker or query traversal is introduced.
- Partial effects retain previous buffer candidates; Decode and Copy use an unknown partial extent without fabricating a count slot. Go reports the actual read assumption through LocationAccess. LocationValues.Read owns prior-stage proof refinement and index invalidation in tsemitter; language handlers never mutate constructed edges.
- Final identity: parser 104, Go extractor 87, stdlib catalog 10. The emitter boundary regression and full related packages pass v216; native memory/SQLite and eleven-language baselines pass v217. Final workspace and race records remain separate acceptance gates.
# Rust mutable borrow parentheses (2026-11-03)

Opaque mutable-call effects follow transparent parentheses around an explicit `&mut` argument and its borrowed object. The same weak update, candidate evidence, and prior-value preservation apply; unknown borrow targets are not assigned fabricated identities. Parser and native indexer regressions cover the resulting write and later read.

An explicit dereference of a previously bound borrow follows that borrow to the original object. Unknown mutable targets instead record a located value-definition gap; overloaded dereferences are not treated as proven aliases.

Direct arguments reuse a previously established mutable-borrow identity; read-only references do not create possible output writes. Borrow permission is retained through the existing conditional reference binding.

Explicit reference parameter permissions also seed callable-local borrow identities, preserving possible writes through `&mut` parameters without treating `&` parameters as writable.

A mutable slice borrow declared in the current scope retains a separate conservative content root for opaque calls, without equating offset indices with the parent object's indices. Branch-local declarations remain weak updates; conditional reassignment joins known previous and new objects as bounded candidates. An unknown previous object records a located gap.

# PHP opaque object arguments (2026-11-03)

Call-produced values and unknown parameters may be objects or resources. Passing an actual such value to a later call records bounded weak content effects and a located opaque diagnostic; subsequent uses read the candidate content without claiming the value's type or a particular library protocol. PHP scalar false positives and unknown initial object identities remain limitations.

Actual method receivers with the same possible object identity also retain opaque weak writes. Their previous content is read at the call site before the possible output, preserving temporal order without claiming method execution or a precise effect.

Inline callback arguments bind to the existing PHP closure declaration at the exact syntax position. Closure bodies are not read as inputs at registration; opaque callback execution remains a candidate and does not prove scheduling or handle identity.

# C and C++ opaque array arguments (2026-11-03)

Native array arguments, including transparent parentheses, participate in bounded opaque weak writes through their actual lexical object. Call arguments are read before those writes; later uses expose candidate content without treating registration as proof of callback execution. Concrete ranges, lifetime and library-specific callback scheduling remain separate concerns.

Uninitialized C++ arrays receive lexical storage identity without an invented initial value, so later opaque writes remain visible; initialized arrays retain their own independently tracked storage.

Explicit address arguments such as `&target` also receive a bounded opaque candidate write to that exact lexical object; earlier reads remain unaffected. This does not establish the callee's actual mutation or arbitrary pointer aliasing.

For `&buffer[index]`, the weak output belongs to the resolved buffer content and does not assert a precise written range or offset.

Subsequent field and element reads retain opaque content dependencies as candidates; this may conservatively affect other fields of the same object until a more precise effect is proven.

An address of a direct field, such as `&object.field`, also targets the resolved object's opaque content; field precision is not claimed for the unknown write.

An explicitly readdressed `&*alias` retains the alias's resolved object; unknown or computed pointer targets remain outside this guarantee.

Unresolved explicit writable addresses, such as unsupported multi-level dereferences, retain a located `value_definition_missing` diagnostic on the callable instead of an invented target.

Python `with` and `async with` evaluate each manager before binding its target. The unknown entered value is a candidate with a located gap, including destructured names; known attribute and subscript targets use weak location writes. Conditional bindings retain earlier values. Unknown location targets remain diagnostic-only, and entering or exiting does not assert lifecycle precision.

JavaScript and TypeScript nested call receivers retain actual receiver values for Axios callback chains. Indistinguishable coincident calls merge possible receivers for conservative candidate propagation, not verified call attribution. JavaScript flow-created parameters retain their declared position. Parser contract 115 and JavaScript/TypeScript extractor revisions 43/126 invalidate older graphs.

File-local callable endpoint promotion now checks known arity and receiver compatibility before reusing a declaration. A call-produced function-shaped endpoint is not loosely bound to a same-name method without receiver evidence; unresolved targets remain available to the resolver. This avoids falsely turning an external same-name call and its returns into recursion. Parser contract 116 invalidates previous promoted edges.

For one explicitly selected mutable argument, the location state may summarize an exact, unaliased and untruncated location after the graph links its complete pre-call read to the weak candidate write. Previous definitions remain reachable through those edges; uncertain aliases, multiple mutable outputs and incomplete state keep the existing weak definitions. PHP opts in; its extractor revision 65 invalidates earlier graphs.

An opted-in syntactic loop records actual location reads and writes with a bounded per-loop budget. On exit it connects matching reaching writes inside that loop to its reads as control-flow candidates, including nested loops and initially empty locations. Reads outside the loop remain isolated; exceeding the tracking budget marks the result truncated with a located diagnostic. PHP opts in for while, for, foreach and do loops; the edges do not prove execution or library semantics.

PHP output-buffer reads retain bounded, callable-local candidate output from explicit echo/print and possible call effects, using actual call-result nodes and opaque diagnostics. This is an over-approximation, not a buffer lifecycle model; earlier output and calls that do not print may be included. Dynamic buffer-read calls, cross-callable output and exact start, clear and nesting semantics remain incomplete.

PHP structural call facts preserve explicitly written positional boolean literals and simple name spellings as bounded syntax evidence. Named arguments, unpacking, computed values and over-limit calls expose no such facts; consumers reject malformed or contradictory persisted facts. A name is only source spelling, not resolved constant identity. The evidence does not establish function/constant identity, execution, option success or object state and does not discharge conservative fallback.

- Protocol row conversion now uses named public source-line functions across language capture adapters. Negative protocol positions remain unknown.


## Shared SHA-256 calculation and explicit display length (2026-11-26)

- parser/contenthash is the single public SHA-256 calculation entry for parser, codeindex and mgsast. It depends only on the standard library; no reverse module dependency or additional module is introduced.
- Sum256 and New retain full binary and streaming contracts. Hex and ID return lowercase strings and accept one optional hexadecimal character count, defaulting to 64. Explicit lengths must be 1 through 64, including odd lengths. Invalid lengths return ErrInvalidLength and an empty result.
- ID preserves the caller prefix verbatim; length excludes the prefix and separators. Existing integrity digests, cache identities and path serialization remain unchanged. Truncation is opt-in and is not used as a substitute for model reference persistence.
- Production callers no longer calculate SHA-256 directly outside the shared implementation. Standard-library calls in tests remain independent reference implementations. semantic has no production SHA-256 caller to migrate.
- The previous mgsast/internal/contenthash implementation is removed. The model reference transport and its outstanding acceptance remain a separate work item.


## Full SHA-256 string formatting (2026-11-26)

- The shared parser/contenthash package exposes FullHex(data) and FullID(prefix, data) for complete hexadecimal digests without fallible length parameters. Hex and ID retain explicit length validation and error returns; Hex delegates formatting to FullHex.
- Pure hexadecimal call sites use the shared string API. Existing digest inputs, hexadecimal lengths, prefixes and letter casing remain unchanged. Fixed truncation converts byte counts into hexadecimal character counts; no canonical identity or storage schema changes.
- Binary digest comparisons, Base32 encoding, streaming hashes and HMAC retain Sum256 or New because they consume binary digest contracts.
- No business function signatures, error handling policies or dependency directions change. Existing packages own business identity composition; contenthash owns SHA-256 calculation and hexadecimal formatting.


## Exact candidate evidence numbers during JSON replay (2026-11-27)

- Public candidate support and exclusion readers accept json.Number from exact-number JSON decoding. ResolutionEvidence is parsed as an unsigned 32-bit integer, preserving its existing bitmask contract and rejecting overflow, negative and fractional values to the existing EvidenceNone fallback. Other numeric input behavior is unchanged.
- Regression uses real CandidateSupport and CandidateExclusion JSON round trips with UseNumber, including combined flags 48 and unsigned boundary values. No graph schema, analysis version, identity or parser emission semantics change.


## 2026-11-28 Package initializer reference ownership

- The real target metrics/metrics.go failed extraction because a package-level initializer identifier emitted a reads edge from the file node. Callable read semantics forbid that source. Preserve the initializer use as the existing references relation when its owner is the file; callable reads retain their existing kind. No endpoint validation is relaxed and no fact is dropped.
- Go extractor package tests and focused race regression pass. Indexing the real metrics directory now succeeds with one successful file, 62 nodes and 200 edges; graph integrity checks complete. CodeIndex Go extractor revision advances from 96 to 97 so old incomplete indexes require rebuilding.

## 2026-11-28 Canonical identity formatting cost

- Current target CPU profiling attributed 122.80 CPU seconds to decodeCanonicalToNodeID and its decode/re-encode validation. Replace fixed-format fmt.Fprintf calls in writeMustField/writeOptionField with strings.Builder writes, preserving field order, escaping and strict canonical validation.
- Three microbenchmarks measured encoding at 688.8-739.0 ns, 745 B and 20 allocations before, versus 220.9-233.7 ns, 504 B and 6 allocations after. Decoding measured 1236-1391 ns, 1193 B and 23 allocations before, versus 676.6-712.9 ns, 952 B and 9 allocations after. Existing basetypes tests, race and vet pass.
- The real target under the same isolated 75% CPU/12 GiB configuration completed in 352.678, 358.168 and 357.552 seconds. Earlier baseline runs were 442.186, 485.928 and 465.743 seconds; a later unchanged baseline binary completed in 399.733 seconds. The optimized median is 23.2% below the earlier median and 10.6% below the later control. Samples were collected in blocks with one trailing control, so temporal/environmental effects remain a limitation.
- All optimized artifacts retain 270 files, 34,046 nodes, 112,439 edges, 20 resolver passes and 131 successful/139 partial file statuses with zero failed files. The route-handler reads relation and handler-service calls relation match baseline including source location and evidence values. No identity revision changes because encoded bytes and validation semantics remain unchanged.
## 2026-11-28 Quality attribution and bounded value-state performance

- Freeze the same 363-file target and replay all 269 non-test Go sources. The original reports contain 5,920 missing-definition entries at 2,515 distinct original diagnostic identities; the complete index has one additional Python loss. All 139 partial Go files are accounted for. Declaration-origin categories are range_element 1,056, call_result 659, composite_literal 649, indexed_value 100, declared_zero_value 42, type_assertion 6, selected_value 2 and local_alias 1. These describe source evidence, not proof that opaque calls or object fields can safely be filled from a whole-object value.
- Deduplicate missing reads within their callable's LocationValues at the original operation ID. Do not cache read results: later writes must still create reaching value-flow edges. Preserve partial status and every unique original diagnostic. The candidate replay retains identical complete node content and unique diagnostic sets for every Go file; lower raw diagnostic counts are not a coverage improvement.
- PersistValueFlowCompleteness now resolves owners once and batches applicable evidence per node. Preserve full diagnostic equality/order, all ownership predicates, sorted gap codes and independently owned slices; no global cache or diagnostic deletion. Valueflow State indexes admitted definition keys by object, avoiding unrelated-object scans and repeated admission counts. The authoritative definitions, alias-group fallback, conditional aliases, owner filtering, copies, clones and all limits remain unchanged. Package ownership stays in the existing basetypes/valueflow/tsemitter capabilities; no new production package or second store is added.
- The config/config.go Load truncation is real capacity pressure: 235 write operations on one local app object reach the default per-object 64-location bound at line 685. Explicit MaxLocations 64/128/256 calibration takes 178/173/178 ms; only 256 removes truncation, while all three still report one original missing read and partial status. Keep the production defaults and all budget diagnostics; callers can explicitly use the existing bounded parser options after assessing resource cost. Do not widen all projects to hide this target's budget loss.
- Targeted complete basetypes/valueflow/tsemitter/pipeline/Go package tests pass, related race and vet pass. New regressions cover original-loss deduplication with later writes, evidence/slice ownership and indexed reads against the old full-scan oracle. Microbenchmarks use old production files through a TEMP build overlay with the same new benchmark tests; no repository baseline is changed. Final real-target and full CodeIndex acceptance follow after controlled measurement.
- Artifacts: TEMP/codeindex-quality-d4rdcnrq (baseline/candidate extraction, complete per-position attribution, budget calibration sources, baseline overlay and measurement binaries). The first budget experiment incorrectly passed a second .go path to go run; Go interpreted it as another source file. Compile a standalone budget.exe and pass the source path as its runtime argument; the corrected run succeeds. The earlier analysis script's default text encoding also failed on UTF-8 data; all report reads explicitly select UTF-8.

## 2026-11-28 Unique diagnostic initialization performance

- Deduplicate applicable diagnostics once per extraction result before owner resolution. Fresh nodes copy that unique evidence directly instead of building the same diagnostic map per node; annotated nodes retain the existing merge path. Preserve evidence equality, order, ownership, independent slices and sorted gap codes. No budget, coverage or revision changes.
- Reuse the previous accepted microbenchmark measurements (2.393/2.458/2.368 ms, approximately 9.30 MB and 2,718 allocations per operation). The new candidate measures 1.212/1.326/1.324 ms, approximately 4.479 MB and 1,627 allocations: median time about 44.7% lower, allocated bytes about 51.8% lower. These are local benchmark results, not whole-index gains.
- Complete basetypes, pipeline and Go extractor package tests pass; basetypes race including repeated persistence passes; related vet passes. Candidate-only frozen-target measurement completes in 286.304 seconds, sampled CPU 446.125 seconds, peak Job commit 3,602,956,288 bytes. Overall wall time is close to the historical candidate median 287.052 seconds; one sample with intervening semantic changes does not establish a whole-index speedup.
- Replay all 269 Go files: complete node content and quality fields match the historical candidate, excluding only stage duration. All 363 source hashes remain unchanged. SQLite quick_check passes; persisted graph has 34,733 nodes and 164,145 edges with matching FTS coverage. Prior semantic fixes changed persisted facts relative to H06, so no full-graph equality claim. Incomplete semantic analysis remains deferred. Evidence: TEMP/codeindex-diagnostic-init-target including verification.json; unified history H07 records measurements and limitations.

## 2026-11-28 Bounded canonical ID split reservation experiment (withdrawn)

- Keep the existing bracket-depth scanner in basetypes/tonode_encoder.go. Estimate initial slice capacity from input length at eight bytes per field, capped at 16 and any positive split limit. A single-part fast path avoids reservation for input without separators. Grow normally when needed. No production package, API, encoding or validation revision changes.
- The first candidate counted raw separators before scanning. It reduced allocation but regressed all four benchmark timings, so withdraw that extra full-count pass. The revised candidate uses length estimation and the existing scan. Representative current persisted IDs have median length 201 and maximum 745 across 34,733 nodes. Synthetic malformed input can exceed this range, and initial reservation remains bounded.
- Missing historical microbenchmarks justify a local old-source TEMP overlay, with the same new benchmark tests. Small/optional/nested/long baseline ns are 82.58/212.5/214.9/2261, bytes 192/448/192/4416 and allocations 2/3/2/6. Revised ns are 52.37/149.0/99.02/1327, bytes 80/256/160/4224 and allocations 1/1/1/4. These single local samples establish no whole-index percentage.
- Existing basetypes tests, final related parser race and vet, a 10-second fuzz comparison against the original split scanner, and CodeIndex analysiscontract/SQLite/calltarget/pipeline/shadow targeted tests pass. First fuzz and race preceded the length-based revision; final runs separately verify that revision. No full module rerun. Normal target measurement and complete persisted-fact comparison use H08 O5 as reference.
- Keep P2 encoding reservation, P3 validated-result propagation and P4 caching as separately gated follow-ups after this P1 measurement. The current change avoids adding shared mutable state or result lifetimes. A verifier preparation command failed due shell quoting and was replaced with a standalone TEMP Python script.
- Final candidate O6 takes 318.466 s versus historical O5 282.957 s, sampled CPU 459.390625 versus 430.375 s, peak Job commit 3,754,020,864 versus 3,712,503,808 bytes. One historical comparison cannot isolate environmental effects, but provides no end-to-end benefit evidence. Withdraw all production reservation changes and retain only the differential fuzz oracle and representative benchmarks for future attempts. Restored basetypes tests pass. Do not retry raw separator counting or the length-based reservation without new evidence. Keep O5 as the accepted performance reference.

## 2026-11-29 NormalizeEdge verified-target reuse H20

- Reuse the first strictly decoded target ID and resolved state inside basetypes.NormalizeEdge. The strict decoder already verifies the full canonical re-encoding and retains the original ID bytes; removing its redundant round trip and a second IsResolvedTarget decode preserves acceptance, rejection and encoded identity. Keep the original nonempty NodeKind assignment guard, and evaluate fallback promotion outside it so valid resolved empty-kind targets still promote. No schema, API, analysis revision, scope, budget, resolver round, cancellation or object ownership changes.
- Reuse the existing H19 actual-worker profile for selection; do not collect another profile or rerun the old normal baseline. NormalizeEdge's 19.14 cumulative CPU seconds and the clone/allocation stacks overlap other frames, so they are not additive savings promises. This does not implement metadata-copy elision or revive H09/H10/H16.
- Add a frozen complete pre-H20 oracle, full Edge/repeated-normalization comparisons, deterministic random cases, invalid/canonical/unresolved/empty-kind/escaped targets, and mutable Meta/Vias ownership checks. Review corrected a test fixture: Run\q is accepted literally, so use genuinely malformed Run%zz and assert strict rejection. No production defect was involved. Final 10-second fuzz run executes 682,704 inputs with no mismatch.
- Related Parser and CodeIndex normal and race runs each pass 2,851 tests/subtests (zero failures/skips); 14-package vet, diagnostic normal build, formatting and diff checks pass. No full-module rerun and no rerun of the eight previously waived symlink tests. Local 200ms raw-reset old/new benchmarks, with input construction excluded, record ns/B/allocs: resolved 1371/1384/22 -> 493.0/504/8; unresolved 1257/1528/22 -> 600.1/840/10; extensions 2696/2920/28 -> 948.7/1016/10; resolved empty-kind 870.5/944/15 -> 507.0/504/8; malformed resolved 702.8/1024/15 -> 467.5/712/9. These are local observations, not whole-index ratios.
- Run only new normal O18 with observer/CPU overlay off, the frozen 363-file target, four parse workers and the existing 75% CPU/12 GiB Job limit. Historical H19/O17 -> O18: wall 179.814 -> 176.026 s (-2.11%), sampled CPU 322.984375 -> 308.109375 s (-4.61%), Job peak 2,753,552,384 -> 2,847,432,704 B (+3.41%, +89.5 MiB); sampled working/private peaks rise 4.99%/4.85%. Retain the small equivalent optimization for local allocation evidence, lower observed CPU/time and low structural cost. This is not a memory improvement or proof of universal speedup; one historical comparison does not establish the patch as the cause of the peak increases.
- All 34,733 nodes x30 logical columns, 164,145 edges x18, 2,130 import bindings x27, 1,082 binding-unit candidates x8 and 3,632 edge-target candidates retain identical multisets. Full ordered diagnostics, 146 payloads/1,825,121 bytes/21,849 references, FTS, hashes/GC, SQLite, key source chains and all 363 source hashes pass. Keep 139 partial files, one budget truncation, 2,516 missing definitions and the deferred typed StageDiagnostic clone isolation gap.
- Evidence: TEMP/codeindex-h20, candidate SHA256 5257a4c7b9eabd34652bb9639ed4d0cf4ef528cf3255033176a29e542a65d03c, verification SHA256 3a5d8a3d251a01bed7d491fb2d0ab60c33f0b7fae14fc4b321486a109becf455, comparison SHA256 48000aba710aba91bb4c8fb3dc104b8682615522d4dd203390adb67abc6bdd03. CodeIndex source remains 7d962194; only Parser production/test sources change. Integrate into the original local Parser branch after acceptance; do not push or modify unrelated MGSAST state.

## 2026-11-29 Copy persisted edge evidence only when merging H22 (accepted)

- Retain a three-file Parser production change in basetypes/edge_dedup.go, basetypes/edge_key.go and graphrelations/edge_dedup.go. The historical H19 worker allocation profile identifies discarded normalized-edge copies, including Meta allocation and filling; its cumulative samples overlap and are neither current H22 timings nor Job peak savings. Reuse that evidence and historical H20/O18 instead of collecting another profile or rerunning the old normal target. H21 exact snapshot capacity remains withdrawn.
- Add the narrow basetypes.NormalizedEdgeKeyOf capability, returning the existing EdgeKey and a lightweight-path safety flag. False means use the original full copy/normalization path, not invalid input. Reuse a private strict target-normalization helper, NormalizeEdgeLocation and EdgeKeyOf; do not introduce another identity rule. Preserve strict canonical decoding, raw malformed targets, the nonempty NodeKind assignment guard, argument counts, alias and relation slots. This public helper leaves caller-owned Meta, Vias and arity attached and unchanged.
- Only built-in scalar argument identity values and json.Number use the lightweight path. Custom named values, Stringer/Formatter/error implementations, typed nil and composite values fall back before formatting. This preserves the old top-level Meta snapshot when formatting one slot mutates another. Other relation slots retain the existing type assertions and defaults. Keep future identity/normalization changes synchronized with this capability and its complete-key oracle.
- Unique edges still return their original pointers and raw evidence. For duplicates, create the incoming full normalized copy before copying the first output, then use the original merge order and cloned-position tracking. Preserve nil/single-edge paths, stable first position and supported ownership behavior; do not elide graph deep-copy isolation or add a cross-round cache, validation bypass, schema/revision change, budget, resolver round or runtime tuning. Duplicate lightweight edges deliberately pay a second strict decode rather than exposing an unsafe already-validated normalization API.
- Add complete frozen-old key/dedup comparisons, full ordered fields and input side effects, shared Meta and repeated pointers, scalar/opaque slots, malformed and empty-kind targets, ownership and a Stringer that changes the next identity slot. Related Parser/CodeIndex normal and race runs each pass 3,184 tests/subtests; 16 packages pass vet. New functions reach 100% coverage; 10-second/four-worker fuzz executes 710,982 inputs without mismatch. No full-module run and no rerun of the eight previously waived symlink tests.
- One local 200ms raw-reset complete-dedup comparison records ns/B per operation: unique 149118/178473 -> 93686/100650; Meta-heavy 266113/294192 -> 109811/100648. Preserve adverse workloads: mixed 207515/224810 -> 263628/249130 (time +27.0%, bytes +10.8%), high-duplicate 187755/198603 -> 256813/252715 (+36.8%/+27.2%). Input construction is outside timing; raw header reset is identical and timed in both implementations. The additional duplicate decode and temporary work make this a workload tradeoff, not universal deduplication acceleration.
- CodeIndex additionally benchmarks the complete current Graph.CloneContext, including snapshot copying, normal AddBatch validation and index rebuild. The old side overlays all three Parser production files from 61cf32051a4aa7c384625e187b18d3ed37b163f5; it is not a frozen snapshot calling the new deduplicator on both sides. One 200ms/count-one pair: spread time -2.32% and B/op -5.46%; edge-dense -4.27%/-16.22%; node-heavy time +4.01% with B/op only -0.10%. Preserve that negative case; cumulative B/op is not peak commit memory.
- Run only new normal O19 with observer/profile overlays disabled, the frozen 363-file target, four parse workers and unchanged 75% CPU/12 GiB Job limits. Historical O18 -> O19: wall 176.026 -> 171.970 s (-2.30%), sampled CPU 308.109375 -> 303.937500 s (-1.35%), Job peak commit 2,847,432,704 -> 2,763,206,656 B (-2.96%, -80.324 MiB). Sampled working/private peaks decrease 5.810%/5.768%. Resolver 96.326 -> 92.597 s; publication is slightly slower, 39.637 -> 39.703 s, and final audit 14.805 -> 14.565 s. One historical comparison does not isolate cache/system effects, prove causal Go-heap reduction or promise other workloads the same gain.
- Complete persisted multisets match: 34,733 nodes x30 logical columns, 164,145 edges x18, 2,130 import bindings x27, 1,082 binding-unit candidates x8 and 3,632 edge-target candidates x20. Ordered diagnostics retain 146 payloads/1,825,121 B/21,849 references; FTS, integrity/hash/GC/FK checks, exact key chains and all 363 source hashes pass. Analysis remains incomplete: 139 partial files, one budget truncation and 2,516 missing definitions. The deferred typed StageDiagnostic clone isolation gap remains open; this optimization does not repair it.
- Accept for this target after full-fact parity and complete-Clone evidence, with duplicate-heavy regressions explicit. Evidence is in TEMP/codeindex-h22: normal candidate SHA256 94b47256d3dcc76d470df8693bacbed1d873c9a7ddfe99418813346299a00b04, verification e9c29feb2196fe07e0ae8278d08411ae12ed66203d879a4a68c07b9893e10713, comparison 3e1eb5cd93bf5f2f24905c1e4222a74f39d2c4d69e6a16cd42753c484914e9af. Local integration targets are the original Parser fix/value-quality-and-index-performance branch and CodeIndex main; no push or unrelated MGSAST pointer change. Use O19 as the next normal reference while retaining O18 and the slower local workloads in history.

## 2026-11-29 H23 Pure persisted keys without redundant target decoding

- Scope is full-project indexing; incremental feature expansion is deferred by the user. Remove only normalizeEdgeTarget from NormalizedEdgeKeyOf. Strict target decoding either round-trips exactly the original ID bytes or leaves To unchanged on failure; it therefore contributes no identity information. Preserve location normalization, EdgeKeyOf, the formatting callback guard/fallback and all full NormalizeEdge/write validation. No API, cache, schema, analysis revision, budget, scope or pass-count change.
- Extend the existing target fixtures and fuzz oracle to assert successful strict decoding preserves ID bytes, full normalization preserves arbitrary target bytes and the raw projected key matches. Existing ordered frozen dedup, Stringer side effects, shared Meta, aliases, original pointers and input isolation regressions remain. CodeIndex adds one Memory/SQLite boundary test proving a usable pure key still cannot admit invalid endpoints or projections, and rejected batches preserve complete facts, constants and revision.
- Focused ordinary/race runs each pass 3420 tests/subtests with zero failures/skips; 16-package vet passes. Modified key functions retain 100% coverage. Ten-second/four-worker fuzz executes 692826 cases without mismatch. No full-module suite or rerun of the eight waived symlink tests.
- Measure only current candidate benchmarks, reusing archived H22 values: mixed Dedup 263628 -> 182662 ns/op and 249130 -> 192810 B/op; high-duplicate 256813 -> 214085 ns and 252715 -> 196393 B. Unique/Meta-heavy times drop 75.57%/76.74%. Complete production Clone edge-dense time/bytes improve 11.86%/16.64%, but preserve slower empty +6.85%, spread +4.19% and node-heavy +27.34% timings. A single short benchmark does not establish universal speed or patch causality.
- New normal O20 reuses historical H22/O19, without old rerun or new profile. Wall 171.970 -> 177.889 s (+3.442%), sampled CPU 303.937500 -> 306.703125 s (+0.910%), Job peak 2763206656 -> 2807336960 B (+1.597%, +42.086 MiB). Sampled working-set/private peaks rise 6.730%/6.682%. Resolver 92.597 -> 95.224 s and publish 39.703 -> 41.937 s. This run provides no whole-project speedup; do not relabel it as a performance success or attribute noise to other programs.
- Full 34733-node/164145-edge logical multisets, imports/candidates, complete diagnostics, FTS, integrity/FK, source key chain and all 363 source hashes match. Keep 139 partial files, one budget truncation, 2516 missing definitions and the typed StageDiagnostic clone gap visible.
- Retain the minimal deterministic local work reduction, with the negative full-target result explicit. Keep both O19 (faster historical normal) and O20 as references for the next independent H24; do not choose only the slower baseline to inflate later improvement. Evidence TEMP/codeindex-h23: candidate-local-benchmark-comparison.json, tests/fuzz/coverage, candidate-verification.json, comparison.json and retention-decision.json. Binary SHA256 d556a9f9a56355bc421847e39de8ebdef45b529ef4f85407650509b214ec90ab. Local checkpoint only; no push.

## 2026-11-30 H29 Stream unified ToNode fields; retain CPU efficiency with explicit peak cost

- Profile one current pre-candidate worker with a TEMP-only CPU overlay, never the memory observer: 266.35 sampled CPU seconds include unified ID decode 35.71 and bracket splitting 9.78 (nested). Resolver includes 22.52/6.31. Pending work is10.99 with context10.86, but lexical loading, edges/sorting and write/error visibility prevent casually deleting or sharing that context. Keep the original service and do not retry withdrawn H16.
- Production changes only Parser basetypes/tonode_encoder.go (316 lines). One private bracketFieldIterator replaces the complete decoder parts slice; collect all five base fields before decoding and consume extensions in original order. Existing splitBracketAware shares the scanner and preserves n/remainder/trailing-empty behavior. The strict decoder still re-encodes and compares exact ID bytes. No API, cache, unsafe, schema/revision, budget, round, range or incremental-engine change. Unlike withdrawn H09, there is no capacity guess or full intermediate slice.
- Freeze the complete old decoder except its name/legacy-splitter call. Full raw/strict/public ToNode and concrete error/text/sentinel comparisons cover37 seed forms, malformed/escaped/duplicate/overflow cases, min/max n, mutable ArgCount isolation and concurrency. Keep preexisting H09 tests. Parser ordinary/race each pass1227 test/subtest events; six CodeIndex packages ordinary/race each pass1902, all zero failures/skips. Parser/CodeIndex plus diagnostic entry total eight packages pass vet. Five-second/four-worker decoder and old-splitter fuzz execute267480/470629 inputs. Changed decode/next coverage100%, split90%; basetypes whole-package75.9% remains below80%, not a whole-module acceptance claim. Do not rerun or count the eight user-waived symlink tests.
- One200ms complete strict-decode local old/new pair includes canonical re-encoding, with construction outside timing. Six valid cases improve8.13%-24.25% time and5.71%-49.60% bytes. Go781.8/1000/11 ->608.4/504/6 ns/B/allocs; all-fields1921/2372/27 ->1711/1362/21; Java676.2/1024/13 ->512.2/528/8; C++462/488/9 ->365.6/248/5; Kotlin773.5/1057/16 ->636.1/560/11; long-escaped12229/17719/27 ->11235/16708/21. Empty remains zero allocation. These local values are not worker peak or cumulative allocation measurements.
- Run only new normal H29/O25 vs historical accepted H25/O22, never rerun the old whole index or use withdrawn O23/O24 as primary. Freeze363 source files/16244017B, four parser workers,75% total-system CPU/12GiB Job and SQLite4 readers/8MiB each; no CPU/memory observer or overlay, concurrent tests/build/DB verification, cache flush or original-server stop. Wall160.780 ->160.880s (+0.062%, effectively flat), indexer151.980 ->151.958; sampled tree CPU277.546875 ->262s (-5.602%), resolver86.336 ->82.915 (-3.962%). Preserve publication31.220 ->33.934 (+8.693%) and final SQLite audit14.944 ->16.591 (+11.021%) regressions. Job2652651520 ->2734993408B (+3.104%, +78.527MiB), sampled WS/private +2.221%/+2.172%. No normal whole-worker TotalAlloc was measured. Changed system counters have no process attribution; a single historical sample cannot assign every difference to the patch or host.
- Complete logical multisets pass:34733 nodes x30,164145 edges x18 excluding only automatic edge ID,2130 bindings x27,1082 unit candidates x8,3632 full-owner candidates x20. Ordered diagnostics146 sets/1825121B/21849refs, hashes/GC, FTS34733 full projection,46 schema objects/index flags/xinfo/six SEARCH plans, quick_check/FK, endpoint gaps0/3725, exact route-handler-service facts and all363 source hashes match. Preserve arrays, Count, duplicates and multiplicity; the existing Python decimal comparison is not arbitrary-precision JSON proof. Summary270files/34046nodes/112439edges/20passes and139 partial/one budget truncation/2516 missing definitions/typed StageDiagnostic clone-isolation gap remain.
- Retain the minimal scanner work reduction as CPU efficiency, with wall gain unproven and the bounded +78.527MiB observed Job cost accepted under unchanged12GiB. No overall acceleration or peak-memory reduction claim. Keep faster-wall O22 and current-code O25 as dual future references. Do not repeatedly sample for a positive wall result; leave other performance/semantic candidates open and incremental expansion deferred.
- TEMP/codeindex-h29 retains P0 profile, original/frozen source proof, all checks/fuzz/coverage/benchmark logs, candidate archive, sole O25, comparison/full verification and retention-decision. Binary d38b502f02f59db8cf7fe07d4000596b316c4fe8b10214c0417ba132268eaf68; source archive7e74ac068627ed4b9fe0eb5dc19d0ba100e3ed7a9c93ee9dbd73d6b241bf67ff; verification d85b9186faea48d0984b16d18405e1bcf6a50614bc8ae4058ee466ed6d860d55; comparison cfd027aed6d2fb9506944f83e939cbc87349ddf03dcec491b6f9db558dd0d004. Shared full history remains ../TODO/索引性能优化历程与对比记录.md. Preparation errors (strict old-server preflight then precise command/PID/creation-time allowlist; empty-stdin Python interrupted before writes) are outside measurements and recorded to avoid repeating them.
- Integrate only measured Parser code/tests and existing performance records locally; CodeIndex Go remains H25. Restore Parser's original fix/value-quality-and-index-performance target, CodeIndex main and root master only at final integration. Preserve BOM/line endings, all measured Go hashes, original MGSAST gitlink index state and the old server. No push.

## 2026-11-30 managed parser workers

- crashpool workers now use processkit StartStdio and the same Handle for lifetime, gob streams and process-tree cleanup. The public Config, Submit and void Close contracts are retained; cleanup failures are explicitly logged.
- Close joins concurrent closers and replacement attempts. A process created after closure is reclaimed before Close completes. TestCloseJoinsLateReplacement verifies this with the real worker entry point.
- Dependencies remain Parser -> processkit; no Semantic or CodeIndex dependency was introduced. Fixed workspace Go caches are reused.
- go test ./crashpool -race -count=1 -cover -timeout=120s passes at 83.7%; targeted vet passes.


## 2026-11-30 processkit v0.2.0 API consolidation

- Invocation owns Limits and HideWindow. Run, Start and StartStdio retain distinct execution contracts and share one internal lifecycle implementation. Removed the parallel startup entry points and their redundant options type; no compatibility shims remain.
- This supersedes the v0.1.10 positional-layout compatibility decision. Keyed Invocation literals are required when migrating positional literals; Runner and AsyncRunner method sets remain unchanged. Resource enforcement, fail-closed Windows Job creation, bounded cleanup and platform guarantees are unchanged.
- Parser, Semantic, CodeIndex and MGSAST require v0.2.0 with the existing adjacent-source replacements. API growth rules are recorded in the workspace AGENTS.common.md.
- Verification: go test ./crashpool -race -count=1 -timeout=120s and go vet ./crashpool PASS.

## 2026-11-30 processkit dependency verification

- Select v0.2.1 while retaining the repository-convention adjacent-source replacement. The replacement includes the unpublished Darwin lifecycle repair; a subsequent release version is intentionally undecided. No new public API or compatibility adapter was added.
- Targeted go test ./crashpool -race -count=1 -timeout=180s and matching explicit-package go vet PASS. No full module/workspace tests were run. Fixed workspace GOCACHE/GOMODCACHE remain in use.

## 2026-11-30 published processkit v0.2.2 migration

- Select v0.2.2, published by the user, retaining the established adjacent-source replacement. The downloaded tag resolves to afd24f9cde7765a91c2994701bf5bd0a35ab4ed0 and includes the accepted Darwin group-exit repair; all local processrunner production Go sources match the released sources. No API adapter or parallel startup entry point was added.
- GOWORK=off go test -mod=readonly -race -count=1 -timeout=240s ./crashpool and matching explicit-package go vet PASS. Semantic real-language tests require installed servers and did not use unavailable-server skips. Fixed workspace Go caches were reused. No full module/workspace tests were run.
## 2026-11-30 Full-test failure repairs

- Rust catalog method results previously prefixed the receiver package onto already-qualified generic return strings, producing identities such as std::process::std::io::Result<...>. Normalize reference qualifiers, retain the already-proven receiver for fluent self returns, and accept other results only as exact named catalog types. Complex wrappers do not prove a member receiver without explicit unwrapping. Rust extractor revision advances to 70 in CodeIndex.
- Rejected repair attempts: requiring every result in LookupType lost fluent Command evidence because callable metadata and the exported type catalog have different coverage; resolveRustTypeForMembers erased generic wrapper structure and incorrectly admitted Result. Keep normalizeRustTypeName and reject compound syntax before qualification instead.
- The shared C# fixture walker included compiler-generated obj/Debug files after real toolchain tests. Skip obj and bin subdirectories in the C# fixture root without deleting generated files or relaxing symbol assertions. TestCsharpVulnScenarios and TestBasedemoProjects pass in full mode.
- Full Rust package tests pass with 90.2% statement coverage. Focused Rust catalog regression and targeted parser vet pass. No workspace-wide rerun was requested for these repairs.

## 2026-11-30 Go spawned-loop replay binding repair

- Loop replay revisits spawned closures with a fresh lexical binding map but a shared emitted-local registry. bindLocal previously indexed an absent binding and panicked. Retain the canonical emitted node ID in that registry and restore the current binding on replay; node emission remains unique.
- Inline regression covers base/full value flow, unique inner range declaration and its argument use. Targeted TestGoroutine and TestGoDataflow tests pass; git diff --check passes. No full workspace suite or Enola performance comparison was run in this repair step.

### External Enola baseline acceptance

- The concrete trigger is Enola internal/parallel/parallel.go: MapFiles replays an outer loop containing a spawned closure whose body binds a range variable. An external overlay restoring only dataflow.go and dataflow_walk.go makes TestGoroutineLoopReplayLocalBinding fail with the original index-out-of-range panic; the working implementation passes. Registry entries now retain canonical emitted IDs rather than assuming a binding exists in each new closure scope.
- Full, non-short golang and pipeline package tests pass with 90.1% and 82.5% statement coverage. Both packages and CodeIndex analysiscontract pass race; corresponding targeted vet plus cmd/indexdiagnostic passes. CodeIndex Go extractor revision advances from 97 to 98 to invalidate prior cached facts. No dependency direction or public Go API changes.
- Three complete Enola index runs terminate normally after this repair. Remaining file-node reads contract failures and invalid doc bytes are separate baseline quality limitations, not fixed by this binding repair. Measurements and exact source identities are maintained in the root performance ledger and external benchmark evidence, rather than duplicated here.
- Verification transport note: the first negative-overlay invocation was rejected before compilation because Windows PowerShell emitted a UTF-8 BOM in overlay JSON. Rewrite that external JSON without a BOM; the subsequent run reproduces the expected parser panic. Do not treat the transport error as a parser regression.

## 2026-12-01 Enola Go extraction quality repair

- The three remaining extraction failures were invalid file-source reads: package selectors retained callable-only edge kinds, while package callback literals lacked early callable identities. Create every literal declaration, parameter and return shape during P0; retain the pipeline stage order and leave captures in the optional closure stage. File definitions use defines, nested declarations use member_of, and structural/call facts use the smallest complete AST body. Literal construction does not imply invocation; an IIFE shell belongs to its enclosing callable or file.
- Retain the actual selector AST occurrence, cover initializer and nested expression reads, exclude real callees/write targets, and respect lexical import shadowing. Resolve known package values through existing catalogs; add time.Second and math.MaxInt64 constants. Unclassified values stay unresolved variables; proven route callback positions retain function identity. Stdlib catalog revision is 19 and CodeIndex Go extractor revision is 99.
- Extract the existing UTF-8 byte-boundary operation into docs.UTF8Prefix. Go preserves its 500-byte multiline/no-ellipsis/scanning policy; common docs preserves its 400-byte first-paragraph/ellipsis policy. Valid input is never cut inside an encoding, and original invalid input is not repaired. Other language outputs are unchanged.
- For uninitialized local var declarations, reuse the prepared lexical index to select one same-file, direct non-generic struct declaration and seed only actual top-level named fields at the declaration location. Existing bounded state, strong/weak writes and opaque mutation evidence remain authoritative. Imported/unknown/alias types, nil pointers, nested projections, range elements and unknown return fields retain missing definitions. No diagnostic is deleted or status forcibly upgraded.
- Rejected shortcuts: downgrading invalid edges after extraction cannot recover facts skipped before closure creation; moving the entire common doc policy into Go changes existing output; matching struct names without lexical identity confuses type parameters and local shadows. Recursive zero seeding was withdrawn during review because an ancestor field replacement does not invalidate descendant state; regression cases preserve missing definitions after such replacements. Initializer argument/return value flow and the existing closure-capture inner-shadowing limitation are separate remaining work, not completed by structural call recovery.
- Strict selector regressions exposed a second normalization boundary: the shared parser-owned constant rule materialized imported constants as inline literals. Preserve only constants whose endpoint identity matches explicit import metadata or classification. Source endpoints reuse target metadata, so import metadata alone cannot suppress literal materialization; explicit inline values remain local. Cross-language endpoint regressions cover Go, Python, Rust, Java and TypeScript. This changes shared endpoint identity semantics and requires ParserContractRevision 121, not a Go-only conditional.
- Validation: complete targeted golang/pipeline/parserowned/stdlib/docs/analysiscontract tests and race pass; the seven directly relevant packages pass vet. Go coverage is 90.3%, parserowned 87.4%; docs package remains 33.1% while the changed boundary functions are fully covered. No workspace-wide suite ran. The pinned external Enola index accepts stable sources, recovers all three failed files and all five invalid docs, preserves MapFiles spawns and passes full persistence checks. Remaining partial quality and resource costs are recorded in the root performance ledger.

## 2026-12-01 E01 lexical storage and closure capture repair

- Reuse the prepared LexicalIndex as the authority for source declarations. Key Go reaching values by scope and declaration position, independently of emitted value versions. Block, if, loop, range and switch shadows therefore cannot replace an outer binding. Clone branch and closure scopes without sharing mutable value slices; preserve candidate alternatives at arguments, assignments and returns.
- Evaluate all assignment RHS values before changing any LHS. Snapshot call inputs before materializing short-declaration results. Grouped var names retain their own declaration positions. Structural selector reads and writes reuse the existing scoped type bindings, masking outer parameters and import aliases when a local shadows them.
- Resolve closure captures at each actual identifier occurrence, not through a whole-body name exclusion. Preserve external global captures, distinguish builtin-name parameters from builtins, and exclude named functions from storage captures. Shared capture normalization treats complete lexical evidence as authoritative and does not substitute unrelated same-name nodes. Incomplete or unavailable lexical snapshots retain the conservative legacy path.
- Keep these helpers inside the existing Go extraction responsibility; no new public API, dependency, parser, cross-file resolution, or global cache is introduced. The two small production files separate storage binding from closure capture. Existing package size remains a review concern rather than a reason to create a parallel authority.
- Regression feedback corrected three implementation assumptions: constants must still materialize as local declarations; standalone walkers can lack a lexical index; unresolved import names remain conservative in the no-snapshot capture path. A receiver-shadow regression exposed outer type metadata and was repaired through existing scoped type lookup. Do not retry name-only storage or whole-body local-name exclusion.
- Validation in complete mode: golang, langutils/references, pipeline and CodeIndex analysiscontract tests pass, with coverage 90.5%, 42.9%, 82.5% and 88.1%. The references package has an existing coverage deficit below the 80% requirement; the new authoritative/fallback cases pass, without claiming package coverage compliance. The same four packages pass race; these packages plus indexer pass vet. Targeted indexer closure, const, config, grouped-var/import-shadow, captured-timing and conditional-reference tests pass, including Memory/SQLite cases. No workspace-wide suite or new full Enola indexing/performance measurement was run. E02-E06 remain deferred.
## 2026-12-01 Canonical identity validation allocation optimization

- Reuse one writeCanonicalID implementation for the exact field order, omission, integer formatting and escaping rules. A private canonicalIDWriter either writes the encoded string or compares canonical chunks against the input. Validation no longer constructs the complete temporary encoded ID. The decoder, returned fields, error predicate, public API and analysis identity remain unchanged; there is no global cache or shared mutable validation state.
- Keep this small helper within the existing basetypes identity responsibility. No new package or dependency is introduced. Escaped fields, large numeric formatting and arity ranges may still allocate; only ordinary identity decoding is measured as zero-allocation. Encoding itself retains its existing six allocations and shows some extra comparison-mode branching cost. Do not claim all identity paths are faster or all decoding inputs allocate zero bytes.
- Differential tests compare the prior decode-then-encode predicate and full returned structure across existing endpoint cases, truncations, byte mutations, escaped/long/invalid-byte inputs and parallel subtests. A 20-second fuzz run completed 696,136 executions without a mismatch. Complete basetypes tests pass at 76.1% coverage (existing package deficit below the 80% requirement); relevant canonical/ToNode/NormalizeEdge race tests pass. Complete pipeline, graph_store, graph_memory, graph_sqlite and calltarget tests pass; these packages plus basetypes pass vet. No workspace-wide suite was run.
- The first vet run rejected a private WriteByte method because its signature resembled a standard interface; rename both private writer operations to appendString/appendByte and rerun tests/race/vet. The first Enola baseline overlapped development validation and omitted 16,132 nodes from a generated C parser file, with one failed file. Its 459.694-second result is not a comparable performance baseline. A short supplemental baseline interrupted for concurrent verification is also excluded. Preserve both external evidence directories; do not retry concurrent verification or unit testing during timed indexing.
- Final performance measurements are serial, normal (not profile), same pinned Enola LF source, CodeIndex 5dc0d426 and Semantic 64067ec, with the current candidate followed by an unchanged original-Parser baseline. Original and candidate build inputs are fingerprinted by the existing runner. Exact metrics, quality and evidence paths are maintained in the root performance ledger. Single samples do not establish stable wall-time or peak-memory improvement.
- Final Enola acceptance: all eight fact tables and quality counts are identical. Both databases pass SQLite integrity, foreign-key, graph-endpoint, Origin, scope and persisted-projection checks. Wall time improves 1.41% and sampled CPU 8.80% in the serial pair; peak Job commit increases 1.83%. Retain the encoding microbenchmark regression and single-sample limitations in the acceptance report.

## 2026-12-01 Canonical encoding buffer sizing and shared schema

- Replace the dual-mode writer with a stack-local ordered field descriptor shared by encoding and canonical comparison. The schema retains all five positional and thirteen optional fields, order, omission, escaping, integer and arity rules. The encoder escapes each value once, computes the exact output byte length and grows its builder once. The matcher has no encoding/comparison mode branch. There is no public API, dependency, cache, synchronization or analysis-contract change.
- Keep the existing basetypes identity responsibility rather than adding a parallel codec package. The fixed descriptor capacity corresponds to the existing schema; a full-extension literal regression freezes the public field order and exercises all eighteen entries. Future schema changes must review capacity and the literal together. Already escaped field helpers are private and have no remaining callers outside this encoder. Common and long decoding remain zero-allocation; escaped fields, numeric formatting and arity can still allocate.
- Extend microbenchmarks with plain, long, escaped and arity identities, three samples each at 300ms. Plain encoding median improves 328.6 to 202.8 ns/op and 504B/6 allocations to 144B/1. Long encoding improves 1051.0 to 465.6 ns/op and 4536B/6 to 1792B/1. Escaped encoding improves 596.5 to 448.6 ns/op and 568B/8 to 256B/3. Arity encoding improves 621.5 to 469.3 ns/op and 528B/9 to 216B/4. Long decoding median varies 4988 to 5268 ns/op with overlapping sample ranges and unchanged zero allocation; do not claim all decode shapes are faster.
- Complete basetypes tests pass at 76.2% coverage, with an existing deficit below the 80% requirement. Full basetypes race passes. A 20-second differential fuzz run completes 695,819 executions without changing the prior decode/encode validity predicate. Complete pipeline, graph_store, graph_memory, graph_sqlite and calltarget tests pass; these packages plus basetypes pass vet. No workspace-wide suite was run.
- Freeze code before normal Enola measurements; run baseline then candidate serially and compare only after both finish. Both extract 429 files without failed files. All eight persisted fact tables and quality counts match, and both databases pass SQLite integrity, foreign-key, endpoint, Origin, scope and projection checks. End-to-end wall time and publication do not improve in this single pair, despite the demonstrated local encoding allocation reduction. Keep this limit explicit; exact run identities and metrics are in the root performance ledger.
## 2026-12-01 Bounded syntax budget for large generated sources

- Independent no-semantic Enola comparison reproduced one generated C extraction failure twice. Full error capture identifies prequery.ParseFile's fixed5-second context deadline, not the45-second crashpool watchdog. The20,628,657-byte generated parser.c succeeds in complete baselines but can cross this wall-clock boundary in other runs. The deadline mechanism is proven; exact scheduling/GC/build contributions to the between-run difference are not isolated. Do not attribute the resulting incomplete faster index to SQLite publication or repeat identical trials without capturing errors.
- Keep ParseFile's public signature and native parse/query behavior. Preserve5seconds through4MiB, add one5-second slot per ceiling4MiB of source bytes, cap at30seconds, and clamp before multiplying to avoid integer/duration overflow. The observed source receives25seconds. This is an admission budget for syntax parsing only, not a promise that an entire extractor fits the outer watchdog; no unbounded timeout, retry, input exclusion, global cache or provider change is introduced. Timeouts still produce errors rather than partial trees, and failed native parsers remain closed instead of being pooled.
- Tests freeze empty/small/exact-boundary/next-byte/observed-large/capped/max-int cases. A zero-deadline native parse verifies errors.Is(context.DeadlineExceeded), no returned tree, and a healthy subsequent pooled parse. Nil-language failure and existing multi-grammar/concurrent lifecycle tests remain passing. No mutable timeout global or long real-time sleep is added for tests.
- Complete targeted tests pass: prequery88.7%, tsitter81.4%, pipeline82.5%, c_lang90.9%, CodeIndex analysiscontract88.1%. Matching race and vet pass. The diagnostic package recheck passes at88.1%; no workspace-wide suite. Native generated-C CLI validation succeeds for one file in28.1seconds including IPC/extraction, with16135nodes/27288edges and no failure; this is diagnostic evidence, not normal indexing performance or a graph-parity comparison.
- CodeIndex ParserContractRevision advances122to123 so snapshots produced under the previous shared admission policy are rebuilt. No individual grammar/extractor revision, persistent schema, node/edge identity or wire format changes. Both CodeIndex comparison variants use identical repaired Parser bytes and the same123 contract overlay. Full same-input Enola acceptance remains pending serial B3/O3; original failing evidence is retained outside the repository.

### Large-source budget repair acceptance

- Serial repaired B3/O3 and the one predeclared same-binary O4 supplement all complete429 files with150success/279partial, no failed/quarantined/skipped files,185parse diagnostics and3114missing definitions. All eight persisted fact tables, quality counters and SQLite/graph integrity checks agree for B3/O3 and B3/O4. Repaired B3 facts also match both complete pre-repair baseline fingerprints; the budget repair restores admission without changing successful facts. Historical Semantic-enabled results remain a separate mode.
- Candidate O3 has simultaneous parent-heartbeat/external-sampling gaps of approximately86seconds and25seconds. Preserve546.943s raw wall time and do not subtract gaps or assert a proven sleep/storage cause. The same original candidate binary, without rebuild, completes the sole O4 supplement in400.547s, with maximum heartbeat gap1.014s. Exact performance and peak-memory observations are maintained in the root ledger; this is not a claim of stable runtime or memory improvement.
- Both benchmark sides captured Parser adeb652 plus the same uncommitted budget repair in their build manifests. Runtime production input hashes still match the candidate manifest after measurement. Only test import grouping and implementation documentation were subsequently adjusted; prequery and diagnostic package rechecks pass at88.7% and88.1%. No additional performance sample, forced worker GC or whole-workspace test was added after acceptance.

## 2026-12-01 Chi router factory export ownership

- Root cause: export events used a function declaration offset, outside the function-body caller lookup range. Emission replaced the known function scope with the file scope, disconnecting mounts from local routes.
- Fix: locate export events at the function body start and reuse the existing caller lookup. Preserve the declaration source line. No Resolver matching constraints were relaxed.
- Rejected approach: preserving the function node ID directly bypassed the existing metadata owner representation; route scope metadata uses pre-canonical callable IDs while emitted edges are canonicalized. Using the same caller lookup keeps these representations consistent.
- Regression tests cover single-line and multiline factories, exact create/route/export scope metadata and canonical emits owners. Go package tests pass (90.4% statements); targeted race and vet pass. Existing CodeIndex Chi Mount integration now passes.

## 2026-12-02 Local-first metadata clone ownership integration

- User explicitly selected local sibling-field independence and keeping locally accepted performance paths as the foundation. Replace whole-operation reference memoization with an active-ancestor chain: cycles reuse only the in-progress ancestor; repeated references in completed sibling branches receive independent copies. Preserve named Go types, exact scalar values, typed nil/empty containers, exported struct fields, pointer/map/slice cycles and opaque-field boundaries from the remote implementation. Update the former shared-pointer test to require separate sibling pointers with independently closed cycles; keep all source detachment and cycle assertions, and keep CodeIndex's original ownership regression unchanged.
- clone.go owns ordinary scalar/container paths and CloneEdge/CloneMeta; clone_reflect.go owns the single generic typed fallback and active-path identity. Package remains one small copy capability without new public API, global caches, unsafe pointers or additional dependencies. Retain the existing CandidateEvidence direct path (scalar CandidateSupport fields) rather than replacing local performance with general reflection; named/unlisted types still use generic detachment. New sibling/map/slice/named-pointer/mutual-cycle/concurrent-call tests cover the ownership contract.
- Failed approach retained as evidence: the integrated whole-operation reflection/memoization candidate passed typed-source detachment but failed TestMetaOwnershipCounts and Enola +7.37% wall/+8.73% sampled CPU/+7.23% Job peak. Do not restore that behavior. An initial active-chain implementation allocated a frame for every scalar-only map (432B/3 allocations); lazily create the frame only when recursion is possible (336B/2 allocations). No semantic shortcut, shallow copy or mutable map sharing was used.
- Five 200ms micro samples: ordinary scalar-map median951.1ns/720B/26 allocations before,208.9ns/336B/2 after; nested median1292ns/1392B/27 before,645.1ns/1360B/14 after. Named composite median5222ns/4256B/41 before,5808ns/5264B/49 after, so no universal improvement claim; typed fallback remains more expensive under independent ownership. These are isolated micro measurements, not full indexing speedups. Evidence LocalAppData/mgcodesec/benchmark-results/clone-isolation-20261202. Existing budgets and full-index gates remain unchanged.
- Graphcopy targeted package tests and vet pass, coverage93.2%; unchanged CodeIndex TestMetaOwnershipCounts/Bounds pass. More affected-package verification and same-source full Enola acceptance pending. No main merge, worktree cleanup or push.

### Profile-driven typed-container repair

- First local-first candidate4d602c0 fixes ownership but full fresh Enola still fails: baseline265.235/265.650s versus280.622/280.561s, median wall+5.71%, sampled CPU+7.09%, Job peak+7.76%. Keep all samples and do not repeat the common-scalar-only proposal as a complete fix. Separate O3 diagnostic profile (excluded from timing acceptance) records507.30 sampled CPU seconds,95.22GB cumulative allocation,11.14GB under CloneMeta,5.72GB under generic slice copying and2.80GB under element reflection. Historical fixed-source type inventory has61567 node metadata diagnostic slices, explaining why ordinary-map micro gains were insufficient.
- Add one immutable Go-type copy plan authority in clone_type.go. Cache only reflect.Type -> immutable exported-mutable-field indexes/value-only classification using sync.Map; Go type descriptions do not change with graph/session/source identity. Do not cache data objects, clones, runtime interface values or unsupported-value decisions. Recursive type classification terminates at pointer/map/slice/interface; only struct/array value composition is traversed.
- Generic slices whose element has no mutable exported references use reflect.Copy into independently allocated same-type storage. Scalar-only structs/arrays copy by value; composite structs copy only the precomputed mutable exported fields after the whole value copy. All named types, nil/empty shape, exact numbers, source/sibling independence, active cycles and opaque-field boundaries remain unchanged. Concurrent cold plan initialization and dynamic-interface regression tests cover publication and classification safety; no source-dependent invalidation scheme or business-type allowlist added.
- Five micro medians against the original remote clone: scalar951.1 to220.8ns (720 to336B,26 to2 allocations); nested1292 to633.9ns (1392 to1360B,27 to14); named composite5222 to2696ns (4256 to3904B,41 to40). New diagnostic-slice micro is411.2ns/568B/5 allocations, not presented as a paired baseline comparison. Package coverage92.8%, tests/vet and unchanged CodeIndex ownership regressions pass; affected Memory/store/resolver/query/MGSAST evidence regressions pass. Full same-source acceptance for this second candidate remains pending.

### Type-plan full acceptance checkpoint

- Four fresh no-Semantic runs against accepted main: baseline268.149/265.892s, candidate273.552/270.902s; median wall+1.95%, sampled CPU+2.81%, Job peak+7.34%. Both paired wall/CPU deltas stay within3%, but paired Job commit+8.28%/+6.39% fails5%. Do not call this complete performance acceptance or substitute later samples. Both rounds retain all raw evidence.
- Complete eight-table facts match the original remote-integration candidate byte-for-byte under established JSON-key/surrogate-ID normalization, including45497 independently validated spans per candidate run; other facts also match main after removing only the declared new span field. Quality, scope counts/contracts, FTS, integrity and version repeats pass. All source manifests match. Evidence LocalAppData/mgcodesec/benchmark-results/clone-type-plan-20261202.
- User selected expanding analysis to read-snapshot lifetimes rather than accepting memory growth. The separate first-candidate profile reaches final Job high-water at72001ms, during the first pending-dataflow pass, not during contracts or publication. Final heap snapshots occur after that high-water, so they cannot alone prove the retained peak composition. Do not attribute all Job commit to live metadata or use late heap size as a peak measurement.


### 2026-12-02 Access-scope read-validation trial: reverted after full acceptance

- Trial731505a replaces defensive AccessScopes calls only inside read-only validators; NormalizeAccessScopes and public getter/setter ownership stay unchanged. Three production files remain in callable; no new API or production file. A dedicated frozen-copy differential/unit/benchmark test covers full errors, state/root/grant cases, nil/empty shape, input stability, defensive grants and revalidation after mutation. Callable full-mode targeted tests pass, coverage82.4%, vet passes. New unit events are below0.01s; no short skip needed.
- Five-repeat micro medians: complete-with-grants192.6 ->67.18ns,288 ->32B,5 ->1alloc; incomplete221.6 ->61.72ns,408 ->24B,5 ->1alloc. Native Phase2 same-input snapshot allocation900965304 ->875888040B for this trial alone (-2.78%). These are local metrics, not whole-index or peak claims.
- Combined with the independent CodeIndex endpoint-collection trial, allocation827527728B (-8.15%) and all native input/source/fact hashes match. Full fresh no-Semantic Enola B1/O1/O2/B2 wall265.618/267.481/269.760/265.549s, sampled CPU472.484375/489.53125/487.3125/473.390625s, Job peaks3796647936/4325261312/4066775040/3777142784B. Median wall+1.14%, CPU+3.27%, peak+10.80%; paired CPU+3.61%/+2.94%, peak+13.92%/+7.67%. Original3% CPU/5% peak gates fail. All eight facts, quality, FTS, scopes and integrity pass; candidate raw facts match the retained type-plan version. This rejects the combined candidate, not either change independently; GC scheduling remains an unproved hypothesis.
- Preserve731505a and complete source/tests in verified attempt-parser.bundle and complete-attempt.patch under LocalAppData/mgcodesec/benchmark-results/snapshot-validation-20261202, together with every sample/manifest/diagnostic. Restore the pre-trial production source and remove the trial-only test. Restored callable and metadata ownership regressions pass; earlier type-plan isolation repair remains. No module/workspace-wide or race run, main merge or push. Do not reintroduce this as a proved peak-memory fix from its micro result.

## 2026-12-02 动态调用证据统一

- `modelutils/dynamicdispatch` 统一源码调用证据优先级和函数／闭包声明身份匹配。语言适配器提取实际 AST、词法和类型证据；Resolver 保留作用域过滤、预算及跨文件裁决职责，不新增缓存或持久化字段。
- PHP 只从实际 callback 参数提取目标；Rust 不再根据变量拼写猜测函数指针。PHP／Rust 的稳定初始化值沿用 `CallableDeclaration`。Go、Java、C#、Kotlin 的反射识别读取实际查找接收者，源码目标优先。未知调用按用户选择保留有界候选。
- 只删除 Rust 名称启发式不足以修复问题：共享文件端点回退仍可能误提升同名函数，现已检查局部变量／参数占位。Parser 单独确认别名也不足以通过 Resolver，双方现共用持久化声明身份。共享选择器必须同时支持函数和闭包，不能只处理命名函数。
- 跨模块回归共用 `vulndemo/others/dynamic-call-evidence`，覆盖六种语言；CodeIndex 的 26 组内存／SQLite 场景包含初次索引及重开验证，全部通过。最终 indexer 包完整模式测试通过，耗时 616.902 秒；未进行配对性能验收，不据此宣称提速比例。
- 六种相关语言根包实测覆盖率均超过 90%，dynamicdispatch 为 91.3%。共享 endpoints 为 79.6%，主工作区基线为 78.9%，仍未达到 80% 门槛。
- Pipeline 的 Kotlin／Rust 提取快照及 Kotlin wire 迁移共 3 个子测试失败；未修改主工作区复现完全相同的实际摘要，属于存量问题，未改写期望值。证据位于 LocalAppData/mgcodesec/benchmark-results/indexer-package-20261202-184122。未执行 workspace 全量或 race 测试，未合并或推送。

### 2026-12-02 全提取器证据检查

- 用户要求先补齐全部解析器检查，再做性能优化。新增注册入口矩阵，集合必须等于 Registry 的实际语言集合：11 种 Tree-sitter 语言及独立 XML MyBatis 提取器。普通构建和 full tag 均检查相同语义场景；JS／TS 单独覆盖 JS、JSX、TS、TSX。矩阵与源码唯一维护在 vulndemo/others/dynamic-call-evidence，各模块独立验证所属阶段，不以调用共享包作为完成证据。
- Python 原查询把任意两参数工厂返回调用认作 getattr 反射。现在按实际 callee 的词法选择校验内置 getattr 或稳定 builtins 导入，读取实际位置参数而非无锚点 query 捕获；参数／源码同名函数／重绑定／动态 namespace 写入不产生反射事实，保留 opaque unresolved 调用。默认参数、内置导入别名及模块别名有正向回归；关键字／展开／错误参数数量保守处理。动态键必须是实际字符串或名称 AST；拼接、条件表达式、f-string 和暂不解码的三引号字符串保持 unknown。
- C／C++ 共用 callsutils.CSymbolLookupKey，只检查直接 lookup callee 和实际第二字符串参数；语言层先排除已占用的词法名称。删除整段文本正则，普通实参中的 lookup 不改变外层调用。非普通字符串、拼接字面量及运行时键不据此确认符号。
- JS／TS 共用 jsts.DynamicPropertyKey，只有实际 string AST 才可提供字面量键，保留字面量内部空格；拼接、模板和暂未解码的转义保持原表达式与 unknown。后两种保守降级不代表支持完整 JavaScript 字符串求值。
- MyBatis 的新增存储矩阵复现 foreign namespace 的 columns 被误绑定到本文件同名片段。第一步只修 Parser 仍被 Resolver 名称回退重新误连，因此同时修两层：XML 适配器保存 PkgName，按 namespace＋kind＋name 绑定唯一单文件声明，未知 include／resultMap 保留 unresolved；Resolver 的语言适配器实施精确 namespace 与现有 scope/project/workspace/repo 约束，不走普通名称回退。片段和 resultMap 均覆盖外部缺失、唯一跨文件、同 namespace 重复歧义及重开。
- 共享 CanonicalizeKnownNodeEndpoints 的精确和忽略列号路径统一保留显式语言／package 约束；这项通用规则不读取 MyBatis metadata，也不在公共包解释 XML。相应 Parser contract 为126；语言适配细节继续留在语言包及 Resolver 适配器。
- 11 种语言根包及 MyBatis 的完整模式定向包测试通过。单包覆盖率：C91.0%、C++90.4%、C#90.2%、Go90.4%、Java91.6%、JavaScript90.2%、Kotlin90.2%、PHP90.5%、Python90.2%、Rust90.2%、TypeScript89.9%、MyBatis91.2%；不是官方合并 profile 语言覆盖率门禁。shared jsts95.6%、dynamicdispatch90.7%、endpoints79.6%、basetypes77.7%、callsutils18.0%，后三者未达80%，不宣称全覆盖率达标。callsutils 原有调用链推断函数未被本轮孤立单元充分覆盖。
- Registry 包完整模式回归通过；Pipeline 仍为此前原分支已复现的3个 Kotlin／Rust 快照子测试失败，实际摘要与此前完全相同，没有改写期望。相关 vet、定向存储回归通过；本轮未重跑整个 indexer 包、workspace、race 或性能实验。性能优化尚未开始。

### 2026-12-02 验收欠项收口与身份编码分配优化

- 上节的3个 Pipeline 快照失败已归因并修复测试投影：历史摘要漏排除后来新增的 MetaCallSourceSpan。新增独立回归精确断言 Kotlin println 和 Rust macro 的 AST 类型、绝对字节、行列范围及 JSON round-trip，再由 removeHistoricalGraphExtensions 校验并移除该独立扩展。保留原摘要期望，所有旧摘要恢复一致；重复提取的原始结果仍在投影前完整比较，没有删除生产事实或放宽源码范围验证。
- 补充共享调用链的完整／未知返回类型、接收者不符及 FileFactIndex 有无的行为回归，补充闭包归属、到达定义及 unresolved reason 保留回归。callsutils 单包覆盖率18.0%→97.0%，endpoints79.6%→85.4%。本轮未修改这两处共享包的生产规则。
- 项目 go-test-language-coverage.ps1 正式完整模式验收通过：C91.0460%、C++90.4441%、C#90.5224%、Go90.9665%、Java91.6279%、JavaScript90.4887%、JS routing92.3581%、Kotlin90.3007%、PHP90.7172%、Python90.7834%、Rust90.3213%、TypeScript90.0753%。这是脚本合并语言包、Pipeline 和指定索引测试 profile 的口径；TypeScript 独立根包89.9%的事实未被改写。
- basetypes 的本包＋Pipeline＋Registry 定向联合覆盖率为85.1%，本包单独仍为77.7%；不把联合口径写成单包单元覆盖率。全部相关包测试通过，未扩大为 workspace、前端或 race 验收。
- 新剖析显示查询身份编码存在大量临时分配。ValueFlowDiagnosticIdentity 用一次字符串连接替代通用格式化，保留原分隔符、字段顺序、空／负／极限整数和 Unicode/NUL 字节；差分测试与旧 fmt 编码逐字节对照。无新增缓存、协议或分析版本变更。整体性能只引用 CodeIndex 实际同输入对照，不能用微基准推断整体索引提速。
- 覆盖率准备曾因 PowerShell 未引用原生命令参数而将 coverpkg 拆成 github 与 .com，并产生字面文件名；已改为显式引用参数、使用仓库外 profile 路径并移出临时文件。失败准备未作为验收结果，工作区未保留测试输出文件。

### 2026-12-02 PHP 词法快照确定性修复

- 完整查询指纹验收发现 SQLite 节点原始摘要不一致。独立节点对照定位到 clients.php 的 lexical_snapshot：foreach 合并后的两个不同名称绑定在数组中交换位置，全部查询结果和边事实一致。根因是 join 和 unknownWrites 将 map 遍历顺序直接写入有序快照；没有删除诊断或将数组比较改为集合比较。
- 用户选择修复后重新冻结验收。两处 map 输出改为按名称稳定排序，同名变量的源码顺序及绑定版本保持原流程。新增 foreach、if、for、短路、异常和 switch 六类完整快照字节一致性回归，修复前复现失败，修复后连续20次通过。原有控制流类型／未知状态回归继续通过。
- PHP 根包／lexical、共享 lexical 和 CodeIndex analysiscontract 定向测试通过；覆盖率分别90.5%／91.5%／未测量／88.1%，相关 vet 和 whitespace 检查通过。PHP extractor revision70→71，拒绝复用不确定顺序的旧快照。原始失败指纹和节点差异保留在仓库外 final-acceptance-20261202；重新冻结后的完整验收尚待执行，不沿用旧候选的通过声明。

### 2026-12-02 共享发射器文件身份修复

- 冻结后完整indexer验收暴露Laravel路由别名失败。新增文件完整性断言定位为两个控制器文件写入失败，而非控制器名称匹配不到：NodeEmitter构造函数对已经编码的FileID调用NormalizePhysicalPath，将PkgName／QualName中的PHP命名空间反斜杠变成斜杠，定义边From失去真实端点。本轮显式package隔离使旧的宽松端点补救不再掩盖损坏。
- FilePath继续规范化物理路径，FileID直接保留输入身份。没有修改节点ID编码器，没有放宽语言／package隔离规则。新增含PHP命名空间、Unicode及百分号／方括号的完整身份字节回归，先复现失败后通过。检索相关NormalizePhysicalPath调用，未发现其他将编码ID作为路径传入的生产入口。
- tsemitter／Pipeline／PHP相关包测试通过，tsemitter单包覆盖率89.5%，相关vet通过。CodeIndex Laravel测试扩展到Memory／SQLite初次索引及重开，要求3文件全部成功写入、精确handler及唯一正确provider，排除两个同名错误控制器。SQLite metadata数组按原始JSON完整比较，保留全部字段与顺序，不将仅内存[]string类型当作持久化契约。
- 共享Parser contract126→127，PHP extractor保留71。全语言正式覆盖率及新的冻结后完整验收待执行。修复前的完整包失败与慢测数据保留，不把定向通过写成完整包通过。
- 随后重新执行正式go-test-language-coverage.ps1，通过全部12个脚本包门槛；PHP90.7172%、TypeScript90.0753%，其余语言与上一轮正式值一致。共享发射器修复没有引入语言覆盖率回退。新的完整indexer及性能验收仍待冻结后执行。

### 2026-12-02 最终冻结候选验收结果

- 冻结根bf95766／Parserb97abef／CodeIndex92874344，保持独立工作区。Memory／SQLite各376条完整查询与图事实指纹一致。普通完整indexer包测试通过，包耗时831.617秒，命令wall834.174秒；该时间不能与上一轮JSON输出的失败运行直接比较提速比例。正式语言覆盖率门禁、相关定向测试及vet通过，未执行workspace全量或race。
- 固定Enola3095dbdf LF四轮全量索引的八张完整事实表、诊断计数和完整性检查一致。两种身份编码的字节等价得到完整输入验收；基线也保留所有正确性修复，不是与历史92cb版本的事实比较。PHP Memory／SQLite查询测试的新配对中位耗时分别下降36.1284%／14.1759%；纯索引结论和资源口径见CodeIndex对应记录。
- 此验收保留8个部分解析文件及3114条value_definition_missing诊断；不能把事实一致或测试通过解释为所有值流均已完整证明。新的WAL生命周期热点只完成定位与范围讨论，尚未修改相关生产逻辑。

### 2026-12-03 E02/E03 字段覆盖与浅复制修复

后续Q03重复诊断候选：同一文件的goroutine重放与普通闭包walker分别拥有LocationValues，原missingReads仅实例内去重，导致dashboard.go:180:28完全相同的缺失诊断被累计两次。将已报告读取身份交给同一个NodeEmitter所有，不跨文件／图保存，继续执行状态读取、后续写入及边发射。跨两个adapter的回归修复前失败、修复后通过；全languages/...、valueflow、tsemitter、pipeline测试及tsemitter／Go vet通过，tsemitter覆盖率89.3%。冻结dashboard.go同默认选项配对提取的Nodes、Edges、词法快照／索引、Pending、常量及导入事实完全相同，文件诊断48→47，唯一诊断集合相同，仅一条重复被移除；Timing差异不计语义变化。原始JSON在LocalAppData/mgcodesec/benchmark-results/remaining-valueflow-review-20261203。尚未做完整Enola候选验收，不宣称整体诊断或性能改善；不改变通用AddDiagnostic的计数语义。

- 根因一：`valueflow.State` 只按精确扁平路径覆盖，强写父字段 `N` 后仍可从旧 `N.F` 读取已验证来源；弱写父字段也没有把旧后代降为候选。根因二：Go 结构体复制直接复制所有扁平后代，既把指针字段复制成独立值，也没有清除目标中源对象不存在的旧字段。
- `State.Write` 现在按同一 owner、object 和字段路径边界更新后代：强写删除受影响后代，弱写保留并标记 candidate，兄弟字段和相似前缀字段独立；无字段未知位置与 AliasGroup 写入在后代处理前就按弱更新处理。未知父值不会合成完整子字段定义。
- 引用绑定随有界 State 定义一起克隆、分支和替换，不另设跨图缓存。Go 字段里的已知指针对象保留共同 allocation identity；结构体值字段仍复制为独立状态。指针字段替换只改该字段绑定，已保存的旧 alias 仍指向原对象。确定赋值会清掉目标旧子树；条件赋值保留旧事实为候选。对象引用备选仍受 `MaxValues` 限制，超限显式标记 Truncated。
- 新增强／弱父覆盖、兄弟字段、未知根与别名写入、字段前缀边界、目标旧字段清理、条件复制、指针别名与值字段隔离、旧指针 alias 及引用边界回归。Go 提取回归覆盖 base/full 两种模式；CodeIndex 端到端用例分别写入 Memory 与 SQLite，关闭并只读重开 SQLite 后精确比较相关值流、缺口诊断及完整节点/边 JSON 指纹。
- 完整语言／共享状态定向测试 `go test ./languages/... ./modelutils/... ./tsemitter/... -count=1` 通过；`valueflow`、Go、`tsemitter` 覆盖率分别94.4%、90.5%、89.5%；对应全范围 `go vet` 通过。未运行 workspace 全量或 race。Direct `&Nested{}` 直接放入结构体指针字段时尚不形成已知 allocation binding，保持 missing/unknown 保守证据；本轮别名回归通过具名指针变量覆盖该语义，不声称内联字面量别名已恢复。
- ParserContractRevision 127→128，因为 `State` 是多语言共享值流契约；Go extractor revision 保持102。旧契约图必须重建。固定 Enola LF 源提交3095dbd、1365个输入文件、429个索引文件完整索引成功，424.564秒，Job commit峰值4,083,826,688字节；8个既有生成文件解析错误与原快照相同，failed files为空、无超时。相对精确的预修复 O1，变化限于 Go 节点/边/诊断：65个新 local、81条新增及13条移除边（value_flow净增43，arg_of净增18，returns_to新增7），`value_definition_missing` 3114→3101；导入、常量、候选目标、文件时间戳表不变。SQLite integrity/FK/端点/Origin/scope/FTS/投影检查通过。此为单次正确性索引和跨版本事实差异，不是性能对照，也不据此宣称提速。证据保存在 `LocalAppData/mgcodesec/benchmark-results/valueflow-e02-e03-enola-20261203`。
### 2026-12-04 Inline Go pointer literal binding

- The Go walker now recognizes `&T{...}` at an exact source site, creates its allocation through the existing `LocationValues.BindConditionalObject` source-anchored identity, and binds pointer fields through the existing bounded `valueflow.State`. Allocation identities live only in the callable walker; conditional sites are candidate. No parallel identity scheme or cross-graph cache was added.
- A first fixed-input diff exposed missing zero definitions for omitted fields in locally proven keyed struct literals. Inline initialization now seeds only omitted fields through the existing lexical zero-field path before explicit writes; unknown/external types and partial positional literals remain conservative. Regression coverage checks known zero fields, explicit write identity, conditional alternatives, separate allocation sites, old aliases, and unknown external types in base and FullValueFlow modes.
- Go extractor coverage is 90.4%. Parser Go, `tsemitter`, and `valueflow` package tests, Memory/SQLite index parity with SQLite read-only reopen, analysis-contract invalidation, and relevant `go vet` pass. The CodeIndex `indexer` package suite exceeded its 10-minute package timeout in the existing `TestHTTPMultiLanguageCandidates` SQLite query; the added exact integration test passed independently.
- Go extractor revision 102→103; shared ParserContract remains 128. Fixed Enola LF commit `3095dbdfefbf61c5a91e33d865c6ecbf237f60ba`, 1,365 source files / 429 indexed files, NoSemantic, 75% CPU and 12 GiB Job limit: a same-revision baseline without the E03 production change completed in 342.912s / 4,074,004,480-byte peak Job commit; the candidate completed in 381.859s / 4,049,358,848 bytes. These are single correctness runs, not a performance acceptance; observed wall and sampled CPU increased 11.36% and 6.27%, while Job commit decreased 0.60%.
- Exact same-revision fact changes are confined to Go: 1,058 allocation/reference locals added, no nodes removed, and 278 net persisted edge rows added; edge kinds changed by +229 `value_flow` and +49 `arg_of`. `value_definition_missing` decreased 3,101→3,044. The eight persisted fact tables, schema/scope identity, FTS projection (92,695 rows), integrity/FK/endpoints/Origin/UNRS checks passed; 185 parse errors and the 279 partial / 150 success file statuses match baseline, with no failed files or timeout. Full evidence and copied verification scripts are outside the repository at `%LOCALAPPDATA%/mgcodesec/benchmark-results/valueflow-e03-inline-enola-20261204-final` and `...-baseline-current`.

### 2026-12-04 Go range element field sources

- 根因：`handleRangeClause` 只把容器表达式作为候选来源写入 range local；容器状态没有枚举有键元素引用或 struct value 字段的读取能力。另一个实际缺口是 composite literal 的 `literal_element` 包装未解开，导致切片/数组元素中的指针引用未绑定到元素位置。
- `valueflow.State` 增加 owner/object 限定的 `ElementReferences` 和 `CopyElementFields`。两者只读取同一对象或已有条件别名下的 keyed element，返回/复制结果均标记 candidate，并遵守已有状态、位置和值预算；不会把同 owner 的其他分配混入。Go range 对 slice/array/map 的值槽分别合并指针目标和 keyed struct value 字段；map 单槽仅为 key，不按 value 处理。channel send 保留同 callable 的引用消息，`make(chan T)` 类型证据使单槽 range 可以绑定消息引用；跨 owner async channel 仍不建立对象引用。
- 内联 keyed struct value 的字段事实存放在真实容器 element location；range variable 接收候选字段副本。指针元素 range variable 则保留可能对象集合，字段写入沿现有共享 allocation 与 weak loop update 语义传播。位置式 struct 元素、无来源动态元素与无法证明的消息继续保留缺口；不把整个容器内容直接当作字段值。
- 回归覆盖 base/full 的 slice 与 array 指针多候选、slice/map struct value 副本、map value 与单 key 槽、同 callable channel 多消息、range 内指针写回共享 allocation、值副本字段更新隔离，以及 state 的 owner/alias/key/field 筛选。Go extractor coverage 90.5%；Go、`tsemitter`、`valueflow` 整包测试，Memory/SQLite 关闭重开 parity、Go revision invalidation 与相关 vet 通过。
- Go extractor revision 103→104，ParserContract 保持128。固定 Enola 完整验收尚待与 E05/E06 变更合并后执行；本轮没有性能样本，不宣称提速。

### 2026-12-04 同文件直接返回对象字段交接

- 根因：Go 调用结果路径只把 `returns_to` 结果槽绑定到 caller local；字段读取访问 caller 的对象状态，但没有把 direct `return T{F: parameter}` 的字段来源按实际调用参数映射到该槽。
- `goFlowWalker` 复用既有 `FunctionBodyIndex` 与 `FileFactIndex`，只对唯一解析到的同文件普通函数、精确返回位置和 keyed struct value literal 建立内部返回对象快照；字段值仅在 callee lexical index 证明为形参且参数位置映射到本次调用实参时传入。每个 callsite 列、结果槽和 caller owner 隔离；再经 bounded State 的 CopyObject 语义写入目标值，分支/循环目标保留 weak candidate 更新。
- 所有对应返回语句必须是 keyed struct literal；位置式、递归/转发、跨文件、方法/动态目标、局部变量/计算表达式等形状不推断，仍保留缺口。字段强覆写沿现有 location write 清理旧来源。返回形状和参数绑定不会只按 callee 名或类型猜测。
- 回归覆盖同变量 call 结果重赋值、字段强覆写、同一行不同 callsite 隔离、多结果槽位置、递归返回和当前文件外 callee 保守缺口；CodeIndex Memory/SQLite 关闭重开结果一致。Go、`tsemitter`、`valueflow` 整包测试，Go coverage 90.1%，后端集成、extractor revision invalidation 与相关 vet 通过。
- Go extractor revision 104→105，ParserContract 保持128。固定 Enola 完整组合验收尚待 E06 后执行；本轮没有性能样本。

### 2026-12-04 包级初始化 IIFE 数据流

- 根因：包级初始化调用壳虽有结构 `calls` 边，但值流阶段只遍历 callable body；`ProcessBaseValueFlow` 和 `ProcessFullValueFlow` 没有处理文件级 `var_spec` 的 IIFE 实参及结果槽。
- 新增独立包级初始化遍历，只接受真正位于 package scope 且 RHS 直接调用 `func_literal` 的 var spec。调用 owner 为文件节点；参数由现有 lexical index 绑定到真实 package Variable，返回槽也只指向已证明的规范 Variable 节点。普通 callable walker 仍跳过闭包边界，闭包 body 继续由 closure owner 单独遍历。
- FullValueFlow 提供候选集合时，仅选中闭包的初始化调用进入该阶段；未识别的 lhs、非 IIFE、函数体内 var spec 和动态形状不生成新绑定。回归覆盖 Base/Full 模式，并检查不把全局变量误建为 Local。
- `go test ./parser/languages/golang ./parser/tsemitter ./parser/modelutils/valueflow -count=1 -cover` 通过，coverage 分别90.1%、89.5%、92.2%。CodeIndex Memory/SQLite 关闭只读重开回归及版本失效测试通过；完整 Enola 组合验收待后续候选完成后执行。
- Go extractor revision 105→106、ParserContractRevision 128→129，使旧图不会复用缺少 package initializer arg/return facts 的图身份。
## 2026-12-04 E04/E05 源码复审修复

- 复审通过仓库外 overlay 先复现三个错误：range 只读遍历后独立指针字段互相污染；callee 形参已覆盖仍被视为原实参透传；同名回调参数借用了顶层函数的返回摘要。Base/Full 六项均失败，记录在 LocalAppData/mgcodesec/benchmark-results/remaining-review-20261204/review-test.log。先前固定 Enola 和夹具未覆盖这些边界，不能证明其不存在。
- 根因是混淆“一个引用可选择两个独立对象”与“对象本身互为别名”，以及混淆词法声明身份与返回时到达值。采用 access/binding 所有的有界 reference alternatives，复用共享 State 的 Read/Write/BindReference/References，写入逐目标弱更新，不给分配安装全局 alias；Go 成员访问、赋值、容器、channel、opaque effects 与返回引用使用同一 location 适配。普通确定对象后续仍可强覆盖。候选集合受 MaxValues 约束，截断诊断保留；无新全局缓存。
- 返回摘要只接受 complete lexical snapshot 中精确绑定到同文件函数声明的标识符调用；selector/import/method/运行时 callback 不能按名字借用摘要。对所有 callee 形参统一扫描真实声明对应的写入、inc/dec、range 赋值和地址暴露；存在此类变更的字段不再构造“未修改实参透传”证据，保持原有 missing/opaque fallback。此边界尚不扩展为一般 callee 控制流/堆分析。
- 返回摘要在调用前的 RHS scope 中求值，避免新 LHS 遮蔽原参数。新增正反回归包含局部/回调遮蔽、地址逃逸、闭包写入与闭包遮蔽、条件/并行/短声明/range/inc/dec 写入、只读遍历、保存到局部/字段、候选弱写回和后续独立强覆盖。新增共享 State 回归验证候选集合所有权、嵌套指针、复制、跨 owner 隔离、Clone 与预算。
- 相关 Go/valueflow/tsemitter/pipeline 整包测试通过，初轮覆盖率 90.0%/94.5%/88.5%/82.5%；相关 vet 通过。CodeIndex Memory/SQLite 只读重开逐事实 parity 通过；集成用例第一次因新增源行号断言偏移失败，第二次确认默认索引有 opaque_field_content 回退，因此断言应检查其 candidate/assumption，不应错误要求回退边不存在。未为通过测试而删回退证据。生产语义变化对应 Go extractor revision 106→107。
- 初轮 Go 的90.0%为四舍五入（实际89.9806%）；补测合法单变量/无绑定range及循环/分支后候选读取后，最终为5590/6198＝90.1904%，valueflow/tsemitter/pipeline为94.4724%/88.5196%/82.4641%。末轮整包测试通过，生产代码不变。共享接口不增加包或依赖方向，valueflow与tsemitter的候选集合仍由单walker所有，受现有预算约束。
- revision107固定Enola复验完成：429文件、原始1365份字节清单一致，无失败/超时；诊断/状态与revision106相同，200个Go节点仅meta变化、边移除3/增加5，其余6张事实表完全一致。逐字段/源码归因、FTS/scope/契约与SQLite完整性验证通过，详见根仓TODO中的最新复审验收。原始数据位于LocalAppData/mgcodesec/benchmark-results/remaining-review-20261204/enola-repair；此单次运行不用于证明性能收益。

## 2026-12-04 Go 标准库与外部 API 符号元数据补全

- GoSec 真值 fixture 中的 UNRS 证据来自符号 catalog 缺项：补充 `errors.New` 返回类型、`io.EOF`、`os.O_CREATE/O_RDWR`、`archive/tar.TypeDir`、`net/http.DefaultTransport`，以及 `archive/tar.Header.Typeflag`、`mime/multipart.FileHeader.Filename` 字段。包身份使用规范导入路径，避免别名和全限定类型被当成不同符号。
- Gin `Context.FormFile` 显式声明返回 `*mime/multipart.FileHeader` 和 `error`，使后续 `Filename` 字段解析依赖类型事实而非局部名称猜测；GoSec fixture 因该类型事实转为已解析，移除旧的“仍应 unresolved”断言并增加精确目标真值。
- 定向 catalog 测试通过（stdlib 与 externalapi 共 408 项）；GoSec resolution truth fixture 的 26 个用例通过。根仓库正式全量脚本中 parser 完整测试与 vet 通过，模块测试用时 161.72 秒。
## 2026-12-04 主线整合发现的标准库变量身份缺口

- 远端catalog新增io.EOF后，整合组合的首轮固定Enola在internal/upgrade/upgrade.go写图失败：persisted external node qualified name is missing，kind=variable/package=io/name=EOF。运行summary.Error为空但FailedFiles包含该文件，只有428文件成功；完整性检查本身通过不能替代文件成功门槛。失败证据保留在LocalAppData/mgcodesec/benchmark-results/index-correctness-integration-20261204/enola-final。
- 根因在共享parserowned的knownStdSymbolNodeID/addStdSymbolNode：包级标准库变量没有receiver type时显式清空QualName，既有time.UTC也有相同潜伏问题。新catalog使errors.Is(err,io.EOF)的arg_of来源进入该路径。保留持久化严格校验，不按io.EOF特判、不修改catalog绕过识别、不丢弃节点/诊断。
- 复用basetypes.CanonicalExternalTarget一次构造完整目标，seen查询和Node物化使用相同qualified identity，不再从部分字段重建或清空限定名。英文关键注释关联TestStdGlobalEndpointsKeepCanonicalIdentity；该表驱动用例在修复前对io.EOF/time.UTC/net/http.DefaultTransport全部失败，修复后验证精确ID、file-less归属、重复物化幂等。既有net/url.Values.Get method身份回归继续通过。
- 新增CodeIndex别名导入的三个global完整索引/Memory及SQLite只读重开parity；相关共享parserowned、Go和analysiscontract整包测试通过，覆盖率87.4%/90.2%/88.1%。共享身份改变对应ParserContract129→130，Go107/Resolver124保持。最终组合完整验收需在此修复后重跑一次，原失败记录不覆盖。
- 修复后的组合完整Enola验收通过：429文件、无失败/超时，1365个源文件/43356674字节不变；原8条文件级parse errors和质量计数保留。新增4个标准库节点（os.O_CREATE、os.O_RDWR、errors.New、io.EOF），无既有节点变化/删除；其他事实差异仅在Go边/候选证据，符合远端Resolver124和catalog更新。FTS92700行与nodes投影一致，scope/schema/ParserContract130/Go107/Resolver124及完整性检查通过。证据目录为index-correctness-integration-20261204/enola-final-fixed-global-identity，失败首轮独立保留。

## 2026-12-04 Q03 跨遍历适配器重复缺失读取诊断

- 根因：同一文件提取中的不同遍历适配器各自创建 `LocationValues`，缺失读取去重集合原属 adapter，因此同一 operation NodeID 会重复累计。将集合所有权提升到文件级 `NodeEmitter`；正常构造时初始化，零值 emitter 仍由 adapter 延迟初始化。集合只屏蔽重复诊断，读取状态、值流边和后续写入仍照常执行。
- 回归覆盖同一操作在不同 adapter 重放只报一次、不同 emitter／不同源码位置／不同 owner 分别保留，以及写入后重新读取仍生成真实值流。Parser `tsemitter` 整包测试覆盖率88.1%；定向 race、`./languages/... ./pipeline` 测试和 vet 通过。
- 当前整合组合固定 Enola NoSemantic 复验通过：输入1365个文件/43,356,674字节，逐文件哈希一致；429个索引文件、0失败/超时/隔离/跳过，Job commit峰值4,052,824,064字节（限额12 GiB），CPU限额75%。文件/阶段/语言状态及8条原有文件级parse errors保持；唯一计数变化为 `value_definition_missing` 3044→3043，其余诊断计数及诊断样本完全一致。八张事实表逐行无差异，FTS 92,700行与nodes投影一致，ParserContract130/Go107/Resolver124、scope、SQLite integrity/FK/端点/Origin/UNRS与持久化投影均通过。
- 摘要节点/边数94,477/261,889与基线相同；文件级错误顺序因并行解析改变，错误记录多重集相同。运行wall 390.196秒且当时存在外部Go任务，不作为性能样本。正确运行及数据库证据在 `%LOCALAPPDATA%/mgcodesec/benchmark-results/merge-next-20261204/enola-final/results-no-semantic/O1`；此前环境变量误设的semantic_default样本保存在同级 `results/O1`，标记为无效验收，不覆盖。

## 2026-12-04 公共源码列号与协议坐标映射

- 固化公共源码列为 1-based UTF-8 字节列；Tree-sitter 的 `Point.Column` 已是 UTF-8 字节偏移，因此语言提取器输出和节点身份不需要重写或增加 extractor revision。`SyntaxFact` 的真实 Go 解析回归验证中文前缀后的标识符列与源码字节偏移一致。
- `basetypes.SourceCoordinateMap` 借用不可变源码快照，索引行起点，并在公共字节位置与 UTF-8/UTF-16/UTF-32 协议字符之间转换；不复制源码，不复用会改变 CRLF/尾随空行语义的索引。非法 UTF-8、代理对/多字节内部边界及越界位置返回错误；未声明编码只接受可证明相同的范围边界。
- `go test ./basetypes ./prequery`、`go test -race ./basetypes` 与 `go vet ./basetypes` 通过。相关模块测试还覆盖坐标往返、CRLF、空行、文件尾和未知/非法位置。

## 2026-12-04 坐标有效性与 Unicode 边界复核

- 未声明编码时只比较成功映射：唯一候选或相同候选可接受，成功候选位置冲突才报告歧义；所有编码均无法映射时返回非法坐标，源码本身不是有效 UTF-8 时保留编码错误。范围两端仍须由同一编码映射。
- UTF-8 有效性与行起点在同一遍扫描中建立，之后字节偏移的 rune 边界检查保持常数成本；有效 UTF-8 文本拒绝 rune 内偏移，含非法 UTF-8 的原始字节输入保留既有字节寻址行为。
- `go test ./basetypes`、`go test -race ./basetypes` 与 `go vet ./basetypes` 通过。`go test -cover ./basetypes` 为 78.4%（包内存量缺口未扩展到无关用例）；本次新增/修正的坐标映射函数覆盖率为 84.6%–100%。


## 2026-12-15 - F01 bounded same-file return forwarding

Root cause: keyed-object return binding accepted literal returns only, losing caller field sources through an otherwise source-bound local wrapper. The original two-layer Base/Full regression failed before production edits (Base missing sources, Full call-site fallback only). A single bounded summary now handles both direct and forwarded returns; the old direct-only collector is removed. Each intermediate parameter is resolved by lexical declaration identity and must pass the existing unchanged-parameter proof. Actual caller arguments are evaluated by the existing final binding path, and allocation identity stays caller/callsite/slot scoped. All composed fields remain candidate evidence.

Supports nonrecursive same-file ordinary functions, parameter reorder, explicit and tuple return slots and explained branches. Dynamic/import/method targets, unknown return shapes, recursion, overwritten/address-exposed parameters retain conservative evidence. Expansion is separately bounded at 8 active functions and 64 summary instances per binding; exhaustion uses the existing located value_binding_budget/partial/truncated reporting. Existing object/location defaults remain unchanged. No callee heap/control-flow solver or JSON/XML content model is introduced.

Tests cover positive two-layer composition, same-line isolation and later strong overwrite, branch returns, tuple permutation and explicit call slots; negative cases cover mutation at either wrapper/callee, address exposure, shadowing, unknown/external branches, self/mutual recursion, plus depth/work budgets. Parser Go/valueflow/tsemitter/pipeline full package tests passed at 90.4/94.5/88.1/82.5 percent statement coverage. Relevant vet passed. CodeIndex Memory/SQLite/reopen canonical facts match. Go extractor revision is 108 in CodeIndex analysiscontract; shared ParserContract131 and Resolver125 remain unchanged. Current changes are uncommitted; no fixed Enola, full workspace or performance acceptance is claimed.

F01 final targeted race: parser/languages/golang forwarded-return regressions and CodeIndex inline/forwarded-field Memory/SQLite persistence integration pass. Existing third-party Swift C compiler warnings are retained; no race failure occurred.


## 2026-12-15 - F01 boundary review and fixed-input acceptance

The additional review covers address aliases, captured/deferred parameter writes, independent shadowing, branch overwrite and mixed independent returns in Base/Full; all pass without further production edits. Existing conservative handling is retained, not described as a general alias/heap side-effect solver. Relevant Parser full package tests again pass (Go 90.4%, valueflow 94.5%, tsemitter 88.1%, pipeline 82.5%); analysiscontract, backend integration, vet and targeted race pass. No workspace-wide rerun.

Reused the existing receiver-binding-fix-20261204T182131/enola-results/O1 database (131/107/125), without rerunning the historical baseline. One frozen Enola 3095dbdfefbf61c5a91e33d865c6ecbf237f60ba NoSemantic correctness run completes 429 files with no failures/timeouts/quarantine/skips, 4 workers, CPU75% and Job12GiB. All 1365 source files / 43356674 bytes match the historical source manifest. Wall345.203s and peak Job commit4042899456 bytes are resource observations, not paired performance acceptance.

All eight persisted fact tables match row-for-row: nodes92700, edges266210, imports2402, import candidates725, constants19216, diagnostics308, edge candidates9080, file mtimes429. File status partial270/success159, parse_error185/stage_disabled429/value_definition_missing3043 and the eight historical parse-error files remain. FTS92700 matches source projection; scope counts, analysis131/108/125, schema/meta[1,17,3,3], integrity, FK/endpoints/Origin/scope/UNRS/projection invariants pass. This input shows no added F01 fact; targeted tests establish capability, while this run establishes fixed-input combination nonregression. It does not prove general recall or performance benefit.

Evidence: %LOCALAPPDATA%/mgcodesec/benchmark-results/f01-review-20261215; binary SHA256 440A1B1F84D3727CF142ADDB496816950FCA61820A3E4FB8C1631F070B4CE62E. Copied verification scripts validate Go108 without changing original baseline artifacts. Existing unrelated local changes remain separate, no gitlink/staging/commit/merge/push. Authoritative review checklist and remaining scope are in TODO index remaining-task plan.


## 2026-12-17 Immutable Value Flow diagnostic ownership

Enola full-flow profiles showed repeated diagnostic arrays retained on nodes and deep-copied by graph snapshots. Introduced extraction-local interning only after scoped identities are final. The concrete diagnostic set is private, immutable and serialized as the existing JSON array; ValueFlowDiagnostics returns detached slices. Add/remove/persist/identity rewrite replace metadata instead of mutating shared storage. graphcopy recognizes this sealed representation and shares only its immutable payload. Other mutable metadata remains detached. No global cache, snapshot-crossing identity cache, forced GC, or analysis reduction is introduced.

Targeted package tests and vet pass: basetypes 78.6% statement coverage (existing package-wide shortfall below 80%), graphcopy 92.9%. Regressions cover equal-sequence sharing, input/read isolation, sibling mutation, ordered distinctions, corrupt input, identity rewrite, persistence, JSON reopen and snapshot isolation. CodeIndex integration uses a temporary external go.work referencing this Parser task worktree. Main Parser remains untouched.

Follow-up consumer coverage includes basetypes, graphcopy, pipeline and tsemitter tests, instrumenting only the two changed packages. The first attempt failed because three pipeline tests hardcode a sibling vulndemo path; an external test-only overlay redirects those paths to the real fixture without changing inputs/assertions. The rerun passes. The merged profile measures basetypes2837/3306 statements (85.81%) and graphcopy133/141 (94.33%), not a cross-package average. Profile: gobuild/tmp/flow-contract-consumers-resolved.cover; overlay: gobuild/tmp/parser-flow-fixture-overlay/overlay.json. Direct basetypes-only coverage remains78.6%; no threshold was lowered. Targeted frozen-diagnostic and clone race tests pass.

## 2026-12-17 - Shared catalog declaration gap attribution

File-level or callable fallback diagnostics are not evidence about fileless synthetic builtin/stdlib declarations shared by independent parse results. Attaching source losses to those declarations made their persisted gap codes depend on which file overwrote the same scoped node ID. The parser now keeps only explicitly attributable diagnostics on those declarations; ordinary source coverage and diagnostic locations are unchanged. The two-file minimal Go reproduction previously put value_definition_missing on builtin byte and now keeps it on the field read. In 119 fixed Enola incident-linked Go files, 104 emitted byte; 87 reproduced the misplaced gap before and zero afterward. The builtin and stdlib ownership tests also retain explicitly named diagnostic evidence.

## 2026-12-17 - Frozen candidate-exclusion snapshot ownership

Candidate exclusions now optionally store a private immutable ordered set. Construction validates and normalizes into owned scalar records, DecodeCandidateExclusions returns a detached copy and still accepts typed slices and JSON-shaped arrays, and MarshalJSON preserves the same array. Snapshot cloning shares only the private marker type, not arbitrary candidate slices or metadata maps. CodeIndex switches its append and merge producers with a matching task commit. Parser basetypes, graphcopy, targeted race and vet, CodeIndex Memory/SQLite/CallTarget and full-value-flow reopen, incremental, atomic publication and failure regressions passed. Parser package statement coverage was 78.7%; graphcopy 92.9%.

The full Enola three-per-mode control showed identical eight fact tables and 3 × 128 identical readonly queries. Sampled worker HeapAlloc median went from 4.044 to 3.598 GiB, but worker Job commit peak 4.835→4.807 GiB is within variation. See matching CodeIndex notes and the existing performance comparison. No claim of a peak reduction; no merge or push.

## 2026-12-21 - PHP implicit receiver and Rust `use ...::self` binding identities

PHP implicit receiver bindings already carry a canonical class identity, so the lexical resolver now uses that identity directly instead of resolving it again as a source-relative type. Rust `use` tree leaves named `self` denote the parent module import; they are recorded under that module's final path name in type/macro namespaces rather than as a value named `self`. `bindingSpec.localName` separates the local binding identity from the syntax token. Regression tests cover a namespaced PHP trait receiver and a Rust method receiver alongside `use core::error::{self, Request}`. The full Parser package run completed with 10,865 passing tests; the CodeIndex workspace still has separate failing indexer cases under investigation.

## 2026-12-21 - Nested call occurrence and HTTP receiver facts

Call-edge persistence now includes the parser's occurrence identity so nested same-position calls can remain distinct. TypeScript callable identities are excluded from opaque content dependencies, and unresolved invocation matching accepts a uniquely matching concrete target without weakening ambiguity checks. The Java OkHttp catalog now declares the exact `Request.Builder.url` return type as `Builder`; Java/Kotlin catalog regressions verify that URL construction does not itself acquire a response-body content model. Parser basetypes, external API, pipeline, tsemitter and TypeScript focused tests passed. Full workspace acceptance remains pending.

# Implementation Notes

## 精确区分嵌套调用

- 根因：调用事实曾按调用者、目标和源码位置合并；嵌套调用共用起始列时会被视为同一调用。已有 `CallSiteID` 的边又会提前跳过 occurrence 初始化，导致 `OccurrenceID` 缺失。
- 改动：调用事实键包含 `CallSiteID` 和 `OccurrenceID`；有源码 span 时据此生成 occurrence；receiver refinement 按 occurrence 匹配并去掉重复 receiver 值。
- 快照处理：仅删除新增 occurrence 字段不能恢复 Kotlin/Rust 历史摘要，因为 receiver refinement 也会改变重复值。保留这项生产行为并更新相应稳定摘要；历史投影仍移除新身份字段，避免把身份格式变化计入旧基线。
- 边界：缺少 occurrence 身份的旧事实仍走兼容路径，不能据此证明嵌套调用已精确区分。
- 验收：`pipeline` 的重复抽取与 namespace 迁移快照定向测试通过；完整 workspace 验收结果待本轮重跑。

## 2026-12-22 - Go 匿名所有者与索引结果静态类型

- Enola 的 `helpers.once.Do` 与 map 取值后的 `ft.once.Do` 没有明确接收者类型，导致同名目录候选包含 `net/http.Client.Do`。原有命名结构体 receiver 修复仍保留；单独增加候选语言/种类校验无法修复这两个同语言、同种类场景。
- 包级匿名 struct 现在发射绑定源码行列的 inline Type、原有字段及变量 TypedAs。所有身份仍由 NodeEmitter/ToNode 创建。第一次仅补匿名所有者使 `HelperTokens` 通过，但 `LinesOf` 仍失败；未采用 API 名字黑名单，继续补齐 map/slice 索引声明的静态元素类型。
- 元素类型复用既有 `goRangeResultType`，只接受明确词法声明或同文件唯一字段注解；外部同名 owner 和未知局部结果保持未知。TypedAs 不改变原值流 candidate、别名或缺口等级。没有以开启 FullValueFlow 绕过基础类型缺失。
- `languages/golang` 完整包回归通过，语句覆盖率 90.4%。新增匿名所有者与元素声明测试覆盖 map、slice、comma-ok、外部 owner 和未知结果。CodeIndex 的共享 fixture 验证 Memory/SQLite、增量及只读重开，并保留真实 HTTP 调用及未知依赖正例；配套 ParserContract 134、Go extractor 109。
- 本轮未运行全 workspace 或 race，没有调用模型。Go 包维持既有语言提取职责；新增两个小文件分别负责 inline 类型声明和索引声明类型，不新建平行提取器。

## 2026-12-22 - 索引元素类型的词法声明身份收口

- 后续复核用真实源码复现：包级 `Holder.items []string` 与局部同名 `Holder.items []int` 并存时，短名字段索引错误发射 string 的 TypedAs。先增加失败回归，未采用同名时一律丢弃的办法。
- 变量仍由既有 LexicalIndex 选择；所有者类型在变量声明位置解析，再按类型名字 token 的精确行列查找结构体 AST。复用现有字段解析，避免按使用位置重绑定类型。零值初始化原有的精确类型查找也迁移到同一实现，没有另建类型系统或增强候选值流证明。
- 回归覆盖局部同名类型、变量声明之后才出现的同名类型、使用位置的值遮蔽，以及原 map/slice/comma-ok/外部类型/未知结果。语言包完整模式通过，语句覆盖率 90.4%；相关 vet 通过。CodeIndex 的 Python/JavaScript 无返回类型声明场景使用各自真实解析器单独验证，本 Go 功能不宣称动态语言类型推断。


## 2026-12-22 - Rust Cargo target metadata

- Added immutable Cargo target name, identity, state, and library-target context to ParserContext and emitted node metadata. Rust crate identity is no longer inferred from the shared `src` path when Cargo proves separate library and binary targets.
- Local module hints use the owning target. Shared source with multiple possible owners remains ambiguous so CodeIndex can preserve incomplete crate visibility rather than widen it.
- Parser basetypes, tsemitter, and Rust language package tests passed (1,840 test events); module-wide and race acceptance remain outside this change.


## 2026-12-24 - Preserve source occurrence columns through value-flow facts

- Root cause: ordinary assignment/return collectors retained only lines, and materializers dropped known columns. The shared emitter also borrowed target declaration columns for execution, access, and data-flow edges. These positions could falsely identify different occurrences as one.
- All eleven native language collectors and Base/Full materializers now retain actual assignment/return expression coordinates. ReturnFact carries SourceCol; rebuilt facts retain file/column/occurrence identity and collect calls before their bindings. Unknown columns remain zero. Only Defines/Contains may use a matching target declaration anchor.
- Edge construction and invocation normalization moved intact into tsemitter/edge_emitter.go; PHP return/member expressions moved into the existing dataflow_expr.go. The touched production files now stay below 500 lines; package APIs and dependency direction are unchanged.
- Validation: complete-mode targeted tests across basetypes, tsemitter, pipeline and all eleven language packages passed (6,621 passing events). Native tests exercise Base/Full, Unicode byte columns, multiline statements, frozen nested-call completion, and unknown positions. Eleven historical fixture graphs were compared before/after: node records and edge counts agree; only source_col changes. Snapshot digests were updated after that comparison, retaining exact assertions.
- Coverage: languages 90.01%-91.65%, basetypes 80.75%, tsemitter 84.76%, pipeline 82.25%. Worktree fixture failures were resolved by copying tracked vulndemo files outside the repository, without junctions or production dependency edits. No full workspace, race, or model acceptance was run.
## 2026-12-26 Go asynchronous invocation occurrence consistency

- Root cause: Calls used the advanced call specification while Spawns separately guessed a target; the shared emitter did not attach call spans or occurrence identities to Spawns. Both relations now reuse one specification and retain distinct atomic kinds with identical target classification and occurrence facts. The separate spawn target resolver is removed.
- Immediately invoked literals explicitly declare their locally resolved target. Regression initially exposed Calls being upgraded by merging while Spawns remained unspecified; fixing the producer classification preserves parity without weakening assertions.
- Complete-mode targeted tests pass: languages/golang 90.3%, tsemitter 84.8%, basetypes 80.8%. Cases include imports, receivers, literals and same-line distinct calls. CodeIndex parser contract 139 / Go extractor 114 requires rebuilding old indexes.

## 2026-12-26 Native asynchronous execution facts across languages

- Approved scope: repair existing facts and native language syntax; do not add library/thread-pool scheduling models. Native await does not equal task launch, and native async declarations do not universally prove immediate body execution. Python/Rust create deferred objects; JS/TS/C# start eager async calls. Kotlin suspend is not a launch primitive. C/Java/PHP calls retain ordinary semantics unless an independently proven model supplies other facts. C++ co_await is explicit waiting, while coroutine initial suspension depends on its promise, so unawaited coroutine body entry remains unproven.
- Extract the sole CallResultAwaited implementation from endpoints into modelutils/callsyntax, which depends only on basetypes and tsitter. Both emitter and value-flow producers consume it, avoiding an emitter/endpoints import cycle and duplicate syntax rules. Parent traversal is bounded and never crosses another computation. The shared emitter stamps actual Calls even with value-flow stages disabled; exact occurrence matching carries proof into argument/result bindings without changing original relation kinds.
- One file-local syntax walk binds async declaration facts to exact callable extents; unmatched native constructs retain location diagnostics and partial status. Unsupported languages skip that walk. Await binding normalization returns immediately when no proven awaited call exists and builds maps only for awaited sites, not every call. No persistent/global cache, background scan or new dependency is introduced.
- Python previously guessed a spawn target from the first argument of every asyncio.* call, including non-schedulers and shadowed names. Removed those fabricated execution edges; retain original actual Calls and precise async_execution_unproven diagnostics for possible scheduler syntax. Proving imports, task identity, multiple tasks, aliases and framework scheduling remains outside this native-syntax scope.
- Regressions exposed Rust function_modifiers and C# lambda modifier leaves, which differ from direct async keyword children. Fix the actual native modifier shapes using exact syntax text for the C# leaf. Do not guess from function names, return types or async-looking library names. Async void and async lambdas are handled without requiring a return value. JS/TS async generators retain deferred creation rather than eager body execution. Existing inferred Rust framework launch facts retain their original edge and now expose an unproven-execution diagnostic.
- Complete-mode targeted acceptance covers native facts in all eleven extractors, nested callback ownership, actual await vs pending calls, C++ co_await and exact binding rejection. Final measured language package coverage: Python 90.2%, JS 90.1%, TS 90.0%, Rust 90.4%, C# 90.2%, C++ 90.2%; pipeline 82.3%, tsemitter 84.3%, basetypes 80.8%, new callsyntax 96.2%, Rust lexical utility 88.9%. This is scoped coverage, not the workspace language aggregation gate or large-project performance acceptance.
- A late complete regression exposed Rust async-block body calls attributed to the outer function. Materialize a separate deferred body through the existing callable index, lexical scope, capture and source-operation contracts. Analyze nested bodies in postorder while preserving sibling source order; consume their indexed return facts only at an explicit await of the exact inline occurrence, including parentheses. Creation alone does not forward body results. Return-fact indexing avoids rescanning the complete ledger for each body.
- The original full-only await-return regression then exposed a shared return-slot bug: postfix expressions and literal callables may share a start. Require full extent equality before treating a returned value as the literal object. Keep the original parameter-source assertion intact; fix its isolated literal fixture to carry real end coordinates and add rejection of a mismatched end. C++ declaration identities use the actual name token rather than the definition start, so stamp coroutine policy through its existing authoritative callable-body index and lambda producer instead of nearest-position reconciliation. Tests include co_await, co_yield, co_return, Base/Full async-block ownership, awaited capture returns and pending-object separation.
- Follow-up review adds real TypeScript grammar tests for await through erased as/satisfies/type-assertion syntax. Those wrappers preserve the same value; nested runtime calls still stop proof. The shared helper and complete pipeline package pass at 96.2% and 82.3% coverage respectively.

## 2026-12-28 Java declared receiver types and StringBuilder catalog

- Root cause: control-flow writes changed lexical value state to unknown and Java receiver extraction discarded the still-authoritative declared storage type. Preserve that type only through the existing exact storage-binding contract; dynamic, deferred, uninitialized and untyped shadow bindings remain excluded. Value state remains unknown. The initial regression reproduced loop and branch failures before the fix.
- Add the existing prelude/global declaration and zero-argument length(): int method for java.lang.StringBuilder. Catalog revision 23. Tests use LookupGlobal for prelude identities; LookupType addresses a separate type directory and was an incorrect initial assertion.
- Targeted Java package passes (91.7% coverage), stdlib passes (83.5%); vet passes. Tests cover writes, field/parameter handling, unknown shadowing, explicitly typed and implicit lambda boundaries, arity and exact package identity.
- Fresh native Commons CLI indexing of 26 Java files succeeds without JDK or Go SDK. Seven of ten targeted unresolved calls now resolve: five StringBuilder.length and two String calls after loop reassignment. Remaining three require implicit lambda contextual type projection (Map/Converter and Collection/Stream generic contexts); declarations contain clues but the current extractor does not perform those substitutions. Explicitly typed lambdas already work. Do not infer receiver types from method names or add SDK dependence.

## 2026-12-28 Java lambda context projection acceptance

- Parser records bounded expression/target syntax and exact lexical declaration positions, without cross-file decisions. Generic parameter and signature facts reuse existing metadata keys. CodeIndex owns declaration identity, catalog signatures, substitutions and ambiguity checks.
- The cohesive resolver/javacontext package owns Java type-expression parsing and deterministic projection through a small signature-provider interface. The calltarget adapter supplies scoped graph/catalog facts and uses existing resolution/publication. It does not parse source, execute SDKs, infer from member spellings, or prove callback execution/value flow.
- Work is isolated on feat/java-lambda-context-20261228 in paired module worktrees. Original module worktrees were clean at the committed baseline; no empty checkpoint commit was needed. Merge remains subject to user acceptance.

- Completed both bounded stages: Map/Converter functional parameter substitution and Collection/Stream receiver-return projection. Parser carries single-file expression syntax, generic-variable shadowing and exact lexical declaration positions as JSON metadata; CodeIndex resolves cross-file identity/signatures and reuses normal receiver resolution. Catalog 24, Java extractor 65, resolver 141 invalidate affected caches.
- Guards preserve ambiguity for same-arity overloads, missing external declarations, raw/unknown generic arguments and inherited functional interfaces. Method-generic return variables stay unknown unless already bound; this is not a Java compiler or proof of callback execution. Intermediate methods reuse callable access policy. File-level parameter caches retain each actual caller anchor for policy evaluation.
- Regression discoveries: materialized catalog types must not be selected as source declarations; a generic T must not bind a same-named class; malformed restored parameter lists must not become zero-arity signatures. These are covered by negative regressions. Invalid parenthesized lambda fixture forms were corrected to valid Java syntax rather than extending inference to invalid inputs.
- Scoped package tests pass: Java 91.7%, stdlib 83.5%, catalog configuration 91.5%, javacontext 98.6%, calltarget 80.8%, analysiscontract 92.0%. Fifteen public-query lambda cases plus existing String receiver/catalog boundary cases pass; targeted vet passes. No full/race or paid model tests were run.
- Fresh native Commons CLI acceptance covers 26 Java files with semantics disabled, PATH restricted to System32 and JAVA_HOME/GOROOT pointing to absent locations. SQLite quick_check passes. Total unresolved calls 489 -> 456. All three targeted implicit-lambda calls resolve: TypeHandler:233 String.substring/charAt and HelpFormatter:535 String.length. Reopened public find_callees returns these exact targets and Option.getSince; unrelated boundaries on the same lines remain unresolved.
- Native artifacts and full public-query captures: C:/Users/windows/AppData/Local/Temp/codeindex-import-boundary-t3xhq5d7/lambda-final-public-queries.json. Work remains isolated and unmerged; original module changes are not touched.

- Performance acceptance uses three alternating fresh baseline/current runs of the frozen 26-file source, matching trimpath and stripped native binaries, with SDKs absent. Baseline/current medians: wall 3.459/4.103 seconds (+18.6%), sampled process-tree RSS 138797056/140156928 bytes (+1.0%), executable 54906368/54981134 bytes (+74766 bytes). Individual candidate runs span 3.367-4.779 seconds; these small samples do not establish stable speed or zero overhead. All six databases pass quick_check; unresolved counts are consistently 489/456. Preserve earlier unmatched build/debug samples separately; do not use their size difference as code overhead. Matched measurements: lambda-matched-measurement.json in the native artifact folder.
## 2026-12-29 - System callable facts, catalogs and target contracts

- Root causes: Python discarded concrete builtin annotations; Rust treated containers and synchronization wrappers as their element types. Sparse catalogs then hid valid calls. Preserving Python facts exposed two independent builtin materialization paths that accepted imported homonyms; both now require appropriate import evidence. Rust retains the outer owner, checks its members first, and permits bounded dereference only for proven standard Box/Rc/Arc identities. Source/dependency homonyms and Option/Vec/Cell/RefCell/Mutex/RwLock do not inherit element members. The expression context reuses one source method index.
- Chosen architecture: retain the existing AST -> lexical facts -> system catalog -> resolver stages. Do not replace parsing with name matching or exclude all system calls. Extend existing YAML catalogs rather than add generators or runtime SDK dependencies. Add representative missing entries in thirteen language catalogs; JS/TS/PHP retain existing builtin ownership and are tested without duplicate standard-library records. Python exceptions keep distinct type and callable identities; Go builtin arities and common receiver signatures become explicit.
- `CallableAvailability` owns inclusive `since`, exclusive `before`, and target-OS constraints. Versions are numeric dotted values; required unknown facts reject confirmation. `ModuleContext.SystemEnvironment` supplies explicit evidence independently of the indexing host. Shared catalog loaders validate constraints, builtin metadata retains return slots/models, and system admission applies the same rule in parser-owned endpoints and builtin calls. Builtin/stdlib/external catalogs advance to 6/25/19; catalog fingerprints include the added contracts.
- Bounded content models cover Go TrimSpace, Java String.trim, and Python str.strip/removeprefix/removesuffix. They propagate receiver/input content to the actual result; they do not establish sanitization, callback execution, or behavior for unknown APIs. Python prefix/suffix models also require version >= 3.9. Existing conservative fallback remains applicable when identity, arity, environment, scope, or actual binding evidence is insufficient.
- Rejected approaches and discovered errors: blindly appending YAML after a trailing `globals` section misclassified Go symbols; insertions now target the actual `symbols` section. Unwrapping every generic wrapper would preserve incorrect historical Rust expectations; those invalid cases were replaced by explicit negative regressions while valid smart-pointer cases remain. Imported homonyms require guards in both shared builtin admission and resolver materialization. C++ receiver declarations follow header-package identity (`string`); C# keyword `string` and framework `String` are explicit catalog spellings. Caller fixture names are distinct from library methods so public symbol queries remain unambiguous.
- Validation: affected package suites, native CodeIndex public queries, SQLite reopen/target-change replacement, explicit map snapshotting, and content-flow regressions pass. Measured standalone statement coverage: Python 90.3%, Rust 90.4%, basetypes 81.1%, builtin 85.8%, stdlib 86.4%, system 89.0%, shared catalog configuration 91.9%, parserowned 87.2%, tsemitter 84.2%. Targeted race and vet checks pass; no full workspace/SDK acceptance was run.
- Existing acceptance limitation: pipeline `TestRepeatedExtractionPreservesNodeAndEdgeSnapshot/Main.java` and `TestJavaLexicalSnapshotContract` fail with the same exact digests in both the untouched original worktree and this branch. Their assertions were not rewritten. Coverage above is scoped measurement, not the multi-language aggregate coverage gate. This is representative catalog expansion and a common constraint mechanism, not an exhaustive inventory of every runtime release or system API.
- Package review: new production files remain in the existing type-contract, catalog, system-admission and Rust expression capabilities. No new package or dependency layer is introduced. Sources used to verify contracts: https://doc.rust-lang.org/std/vec/struct.Vec.html ; https://docs.python.org/3.10/library/stdtypes.html#str.removeprefix ; https://pkg.go.dev/strings ; https://docs.oracle.com/en/java/javase/11/docs/api/java.base/java/lang/String.html#strip() ; https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getcurrentprocessid .

## 2026-12-29 - Audit applicability correction (supersedes environment admission above)

- Root cause: the previous change confused deployment applicability with audit identity. Missing, old or mismatched target facts rejected known API calls and their finite content models. Remove all version/OS admission checks in shared system resolution, parser-owned materialization, candidate filtering and externalflow. Keep lexical shadowing, scoped identity, import provenance, exact arity and binding checks.
- Replace the boolean system.CallableAvailable API with CallableAvailability, returning detached catalog conditions. Allows is now an informational strict match only; unknown does not establish absence of risk. API availability is not a vulnerability affected-version contract, and a model of content transfer is not a sanitizer or execution proof. No automatic environment scanner or xcanvas dependency is introduced; existing project/module context and explicit facts remain evidence.
- Persist API conditions as immutable JSON text under MetaCallableAvailability on synthetic catalog nodes. Parser-owned final materialization, resolver target creation and external/builtin passes call the same annotator. Compact public node projections retain this condition without exposing all internal metadata. Static catalog conditions are independent of project assumptions; source-defined homonyms are excluded. No graph schema or second traversal is introduced.
- Rejected intermediate implementations: annotating inside NodeEmitter ran before synthetic file paths were cleared; the annotation now runs after parser-owned materialization. Annotating only calltarget missed external-call nodes created by earlier passes. The first public-query regression exposed compact projection dropping conditions; it now preserves a detached condition map. These failures were fixed without weakening the assertions.
- Catalog 26 adds Java String.indexOf (1-2 arguments, int result) from a real Commons CLI boundary. Add a finite String.strip receiver-to-return model with its existing since=11 condition retained. Python prefix/suffix and Java strip content propagation remains available with unknown deployment facts; wrong arity and unresolved identities remain excluded. Official signatures: https://docs.oracle.com/en/java/javase/11/docs/api/java.base/java/lang/String.html .
- Validation: complete targeted suites for system (89.2%), stdlib (86.4%), parserowned (87.5%), calltarget (80.7%), analysiscontract (94.0%), queryprojection (100%) and toolscontract (91.5%) pass. externalflow standalone is 60.5%; merging its complete unit profile with targeted indexer HTTP/system/model integration gives 1478/1755 statements (84.22%). Passes standalone is 59.9%; do not confuse standalone and integration scopes. Targeted race, vet and diff checks pass; no full workspace, live-model or full audit acceptance is claimed.
- Storage/public acceptance covers unknown/old/new versions, Windows/Linux/unknown OS, same-language projects declaring different version ranges, incremental reindex and SQLite reopen. System/alias/shadow indexer regressions pass. Existing root project/module ownership is reused; manifests are not interpreted as proof of actual deployment or used to suppress a candidate.
- Real-repository replay uses 26 frozen Commons CLI Java sources and a newly built native helper, with JDK/Go SDK unavailable and semantic providers disabled. Reopened public find_callees(findWrapPos): before the indexOf catalog fix, 2 nodes/3 edges/1 unresolved boundary; after, 3 nodes/4 edges/0 boundaries. Artifacts: C:/Users/windows/AppData/Local/Temp/system-audit-native-igzcz0eg. This checks the observed callable gap, not exhaustive API coverage or vulnerability conclusions.
- Cache contracts advance to parser 142, resolver 143, stdlib 26 and query v76. Existing persisted contract validation requires replacement of graphs built under the old gates. Existing Java historical pipeline snapshot failures remain recorded above; they were not changed by this correction. Package changes stay in existing cohesive capabilities; large orchestration files receive only removal of gates or shared annotation wiring.

- Additional coverage measurement: complete passes unit tests plus selected indexer/system/import/external/builtin/HTTP/shadow tests cover 1091/1649 passes statements (66.16%), below the 80% package gate; this remains an acceptance limitation, not a passing coverage claim. The externalflow merged measurement remains 84.22%. Native SQLite quick_check returns ok.
- Reproducible targeted scopes (after loading script/go-workspace-environment.ps1): go test the nine packages listed above with -cover -count=1; indexer -run 'TestSystem|Test.*Shadow|Test.*Homonym'; -race for system/parserowned/calltarget/externalflow/queryprojection availability/system/shadow cases, indexer SystemAuditAcrossProjectsAndIncremental and SystemEnvironmentRebuildAndReopen, and passes external/builtin cases; go vet the affected parser/catalog/resolver/indexer/query packages. Integration coverage uses -coverpkg for the respective resolver package and merges matching statement ranges with complete package unit profiles, never averaging percentages. All final runs omit -short.

## 2026-12-29 - Observed Java callable and finite substring content

- Replay of the frozen Commons CLI sources exposed Character.isWhitespace at HelpFormatter.java:985. Add its java.lang prelude type and exact one-argument boolean callable to the existing catalog; no spelling-based fallback, SDK dependency or language extractor change. Catalog 27 and its fingerprint invalidate older analysis identities.
- String.substring already had a one/two-argument callable declaration. Extend that declaration with a finite receiver-to-return-slot-zero content dependency. Index arguments select content; they are not returned content. The model proves neither sanitization nor successful execution for invalid indices. Unknown deployment facts do not suppress this dependency.
- Reuse the existing declaration/model tests and central system-call-governance Java fixture. Check vendor/unknown receiver homonyms, accepted arity and out-of-range arity, one/two-argument content effects, nonpropagation of selector arguments, unresolved identity and native Memory/SQLite persistence. stdlib 86.4%, system 89.1%, parserowned 87.5%; scoped race and vet pass. These are targeted package results, not a language-wide coverage gate.
- Official contract sources: https://docs.oracle.com/en/java/javase/11/docs/api/java.base/java/lang/Character.html#isWhitespace(char) and https://docs.oracle.com/en/java/javase/11/docs/api/java.base/java/lang/String.html#substring(int,int). Character classification can vary with Unicode/runtime versions; this change records callable identity, not an exhaustive behavior or affected-version table.

## 2026-12-29 - Preserve Java argument facts and observed character APIs

- Commons CLI Util.isEmpty has fixed String and Object[] overloads. Java already records declared parameter types and authoritative lexical bindings, but calls did not publish MetaArgTypes. Reuse javaExactArgumentType and the existing namespace lookup to emit directly known literal, construction and declared-storage types; unknown/null/inferred facts stay empty. This is single-file evidence, not parser-side cross-file overload selection.
- The first regression caught CanonicalTypeRef removing array markers. Retain the selected binding's raw declared type rather than reusing receiver normalization. Tests cover array parameters, nested lexical shadowing and null/unknown expressions. Existing generic/conversion semantics remain the resolver's responsibility.
- String literals retain java.lang.String identity so a project-defined String cannot enable overload elimination by spelling. The existing same-file field matcher performs its own established simple-name projection at the consumer boundary. Qualified/unqualified identities without import/type proof remain conservative; trailing-declarator and multidimensional arrays have explicit regressions.
- Catalog 28 adds observed Character.isJavaIdentifierPart and only Character.toChars(int), with char[] return, one-argument arity and since=1.5 applicability evidence. The latter transfers argument-one content to return slot zero. The three-argument buffer overload has different effects and is deliberately outside this exact declaration. Neither character classification nor encoding is sanitizer, successful-execution or vulnerability-proof metadata; Unicode/runtime-dependent behavior remains unknown.
- Official signatures and UTF-16 behavior: https://docs.oracle.com/javase/8/docs/api/java/lang/Character.html#toChars-int- and https://docs.oracle.com/javase/8/docs/api/java/lang/Character.html#isJavaIdentifierPart-char- . Central native fixtures cover absent/old/new runtime facts, source receiver homonyms, Memory/SQLite reopen and actual content provenance.
- Production changes stay in the existing Java fact emitter and catalog owners; the new argument-fact file has one responsibility and creates no package or dependency direction. Complete targeted Java tests pass at 91.7%, Java syntax 93.2%, stdlib 86.4%, system 89.1%. This is targeted package acceptance, not a full workspace run.
- After qualifying literal identity, rerun the complete Java package plus scoped Java/candidate/indexer race tests and vet; all pass. The final native Commons CLI replay retains the corrected targets with SDKs unavailable, and its SQLite quick_check returns ok. Existing persisted graphs require rebuilding under the updated analysis contract.

## 2026-12-29 - Standard-library signature groups

- Root cause: one catalog record per callable identity conflated overload signatures, arity envelopes and behavior. Keep existing canonical API identities; normalize explicit overloads through the existing strict single-signature validator. Reject duplicate input signatures, empty groups and mixed group/signature contracts. Builtin and external catalogs reject this new syntax until their consumers preserve alternatives; they must never silently discard it.
- The shared parser/langmeta/callshape capability owns argument evidence, signature selection and common-fact projection. Move the established Go/Java compatibility rules from the CodeIndex adapter rather than duplicate them. Dependency direction is CodeIndex -> parser/langmeta/callshape -> basetypes; catalogs and metaconfig use the same owner. No new storage schema, runtime detector or environment-based admission is introduced.
- Call admission checks individual signatures, never their descriptive arity envelope. Ambiguous alternatives expose only common return types, availability and models; differing effects retain opaque fallback. Publish immutable signature JSON on synthetic standard-library nodes and reuse a single metadata projection at public-query and audit-evidence boundaries. Signature alternatives remain independent of deployment assumptions.
- Catalog 29 covers Runtime.exec's six signatures, StringBuilder.append's thirteen signatures and toString, Go filepath.Clean/Join, and Python os.path.join's string/bytes alternatives including PathLike inputs. Receiver writes are partial and keep prior content; path normalization is not containment or sanitizer proof. Official sources are recorded beside the declarations.
- Native acceptance initially failed despite successful catalog tests: Java emitted array outputs but no actual receiver writes for discarded calls, while Python queried dotted receiver text as one lexical name. Extend the existing LocationValues.OpaqueCallEffects contract with receiver ports; freeze pre-call receiver inputs and emit weak post-call writes after argument processing. Python selects the authoritative lexical root and its exact import syntax, distinguishing unaliased dotted imports, aliases (including aliases equal to the root), root-package calls, shadowing, rebinding and unimported submodules. No method-name whitelist or resolver-fabricated mutation is added.
- Removing Python join's unconditional str return alone correctly failed strict return-slot validation. Keep independently validated str/bytes signatures with the identical transfer model instead; their common return type remains unknown. Variadic packing and type-dependent PathLike conversion are not resolved by this round. Other advanced signature-dependent async, type-parameter and cross-package return contracts remain unsupported group fields rather than silently flattened facts.
- The first receiver-emitter unit fixture reused one source span for two different outputs, so canonical node identity merged their metadata. Use distinct actual syntax spans; production identity validation is unchanged. Native path acceptance selects the parameter from owned model edges rather than assuming Java parameter ownership always has a MemberOf edge.
- Targeted package acceptance: basetypes 81.1%, callshape 100%, metaconfig 93.2%, stdlib 87.7%, system 88.6%, builtin 85.8%, externalapi 90.3%, tsemitter 84.5%, Java 91.7%, Python 90.3%. Commands initialize script/go-workspace-environment.ps1 and use go test on the named packages with -cover -count=1. Native Memory/SQLite regressions preserve signature declarations, unknown/invalid call boundaries and the actual parameter -> receiver mutation -> final return path. Scoped race and vet also pass; no workspace-wide acceptance is claimed.

## 2026-12-29 - Positional varargs, possible receiver aliases and observed Java APIs

- Root causes: Python passed fixed tuple/list expansions as one argument and omitted literal identities, so signature consumers could not distinguish join's str/bytes result. Java allocated an unrelated result for a compatible receiver-returning call and visited an outer call before its receiver, losing subsequent mutations and chain order. Reuse source-binding expansion and bounded LocationValues state rather than introduce a second AST expansion or graph traversal.
- PositionalCallArguments publishes exact ordered positions only for ordinary arguments and literal tuple/list expansions. Named, mapping, nested and unknown-length expansions stay unknown. Tree-sitter extras/comments are excluded by the shared syntax and arity owners. Python publishes only literal builtins.* facts; annotations, variables and user PathLike behavior are not runtime type proofs. Finite catalog alternatives reject known string/bytes contradictions while keeping compatible unknown signatures. Java/Go unsupported variadic packing remains conservative.
- BindPossibleObject creates a distinct opaque result identity and joins a possible compatible receiver alias through existing bounded state. These are candidate relationships, never proven object equality. Java evaluates inner receiver/arguments before outer effects; declared incompatible assignment types do not establish aliases. Native public flow queries cover returned/chained receivers, local aliases, partial append retaining old seed and suffix content, unrelated objects and reads before mutation. See languages/java/implementation-notes.md for the language boundary.
- Catalog 30 adds Paths.get(String,String...) and get(URI), with Path return and argument-to-result content models. Observed original gap: Commons CLI TypeHandlerTest.java:74 and :207 under vulndemo/others/lexical-real-projects/commons-cli. Live acceptance also exposed Runtime.getRuntime modeled as a free factory although extraction records a Runtime-owned static method. Migrate that one Java identity and its existing catalog assertion; keep its zero-argument Runtime return and do not model fresh allocation of the singleton. Wrong arity and source receiver homonyms remain excluded. Official contracts: https://docs.oracle.com/javase/8/docs/api/java/nio/file/Paths.html and https://docs.oracle.com/javase/8/docs/api/java/lang/Runtime.html#getRuntime-- . No path containment, sanitization or deployment admission is inferred.
- Snapshot attribution: the detached unchanged parser commit dfa73b31aeae62aae8b4b5078f7b951707f96475 reproduced both previously recorded Java golden failures with exactly the same actual digests. Update only Main.java extraction f1c28d30a12850daea060d2041f71a23a4e59d364de6f572b591c4caae41ed0f and Java lexical fdce2f40a73d0b2899dbd060a43521ffb7716ed8727fdfae844e2cd43d01d6cb. This repairs stale test expectations; it is not evidence that this round introduced those changes. A new possible-alias test initially expected a verified old read; bounded joined state correctly retains old and new values as candidates, and the corrected assertion checks both candidates without changing production.
- Full-mode targeted suites pass: Java 91.9%, Python 90.1%, callshape 97.6%, stdlib 87.7%, pipeline 83.3%, tsemitter 84.7%, shared arity 89.0%. Use the fixed workspace environment, then go test <these packages> -cover -count=1 -p 2. Native Java/Go/Python x Memory/SQLite reopen passes in CodeIndex. No full workspace or exhaustive SDK inventory is claimed. Package ownership stays in the existing fact, signature and bounded-location capabilities; no new package/dependency or storage schema is added.
- Final full-mode race passes Java, Python, callshape, pipeline, tsemitter and their CodeIndex calltarget/analysiscontract consumers; scoped vet also passes stdlib, shared arity and indexer. Modified handwritten parser sources remain below 500 lines. Existing multi-file language packages are cohesive extractor owners; the new files isolate positional literal facts and opaque result identity rather than adding a generic helper layer.

## 2026-12-29 - Variadic prefixes, distinct call results and observed path conversions

- Root causes: PositionalCallArguments discarded known positional prefixes before an unknown expansion. Go argument type hints ignored variadic_argument wrappers, while both value-flow modes also lost their slice sources. Java nested calls shared a $call_result local by start position and incorrectly stamped the factory owner as its returned receiver. Python inline expressions used the callee as the returned value and selected a same-column call without checking its complete span.
- Preserve only the proven Python prefix; retain unknown arity and later slots. Consume Go syntax expansion separately from its []T type. Shared callshape packing handles unbounded Java T[] and Go []T conventions, preserving unknown conversions and subtyping. Both Go flow modes unwrap expanded content with candidate provenance; no scalar element identity is invented.
- Java and Python inline results use complete start/end byte spans in synthetic local names and exact invocation identities for bindings. Java leaves unknown factory returns unstamped, instead of overriding explicit evidence in downstream code. Python full argument facts also retain site/occurrence identity. Existing full-only tests now assert the distinct returned value rather than the callable itself.
- Catalog 31 adds only observed Path.toAbsolutePath, Path.toUri and URI.toURL declarations and receiver-to-return dependencies, driven by Commons CLI TypeHandlerTest.java:207. filepath.Join gains its official []string parameter declaration. Sources and semantic limits are recorded in langmeta/stdlib/README.md; normalization/conversion is never sanitizer, execution, access or freshness proof.
- Failed approaches retained: changing only catalog declarations did not resolve inline chains. Distinct locals alone still hit missing receiver routing and Java's legacy site-only resolver. A new assertion demanding complete models for unknown expansions was incorrect: externalflow deliberately requires exact arity. Replace that proposed assertion with explicit public candidate-path and non-completion assertions, keeping the production gate intact. This additionally exposed and fixed the real Go expanded-source loss. Stale revision assertions were updated together with independent old-contract rejection tests. Shell quoting and a missing fixture environment caused separate command failures; complex commands now use external PowerShell scripts.
- Validation: Java 91.8%, Python 90.1%, Go 90.3%, callshape 96.8%, stdlib 87.7% and pipeline 83.3% complete package suites pass. Go expansion is checked in base, full and full-only modes. Native three-language Memory/SQLite and original Commons CLI replay, update/delete/recreate and reopen results are recorded in CodeIndex notes. No full workspace acceptance is claimed.
- Scope review: use existing parser, catalog and value-flow responsibilities; the only new production source is cohesive callshape/packing.go. Existing large language packages receive small fact-production fixes, without a second AST traversal, provider, graph walker or package hierarchy. Unknown-length content remains candidate; custom PathLike, dynamic aliases and unlisted APIs remain valid boundaries. Full shared-callshape race, targeted Go expansion race and scoped vet pass; native lifecycle race passes for both stores.

## 2026-12-29 - Observed URL representation contract

- Catalog 32 adds only the observed java.net.URL.toString(): java.lang.String, arity zero, since 1.0. Its receiver-to-return dependency is deliberately incomplete: the official method delegates to the replaceable protocol handler's toExternalForm. Do not infer complete content, a fresh object, access, containment or sanitization. Source: https://docs.oracle.com/javase/8/docs/api/java/net/URL.html#toString-- .
- The exact catalog regression failed before the declaration and passes afterward. Wrong arity and vendor ownership remain rejected. Complete stdlib package coverage is 87.7%; no extractor or parser contract revision is needed. Native Java tests cover five distinct conversions/models, input replacement, deletion/recreation, source homonyms and both storage backends/reopen. Cache identity advances through CatalogVersion and its fingerprint.

## 2026-12-29 - Preserve Java returned-value slots

- Java base materialization dropped ReturnFact.Position, and full-only returned expressions omitted return_position. Preserve the actual zero-based slot so existing cross-file consumers can distinguish a returned parameter from an ordinary assignment. Producer details, unsuccessful consumer-only attempt and base/full/full-only regressions are recorded in languages/java/implementation-notes.md.
- Complete Java tests pass at 91.8% statement coverage; scoped vet passes. Analysis identity advances to parser contract 147 / Java extractor 70 in CodeIndex. No catalog entry, runtime/platform filtering or sanitization behavior changes.

## 2026-12-29 - Exact Java receiver parameter identities and observed File APIs

- Packaged Java methods emitted canonical parameter nodes, but full-flow seedParams independently reconstructed IDs without package and qualified-name fields. Endpoint canonicalization did not repair IDs embedded in receiver metadata. Reuse the existing lexical declaration-to-node matcher through javaDeclarationGraphNode; do not guess an identity when the declaration is missing. No additional AST walker or cross-file parser responsibility is introduced.
- Regression covers repeated parameter names across methods, ordinary/variadic parameters and typed/inferred block-body lambdas in base/full extraction. Every receiver parameter ID must reference the actual emitted node with package app. An initial cast-expression lambda fixture did not exercise the intended receiver binding; use the existing supported assignment/block form instead of relaxing production matching. Native packaged File conversion paths now retain both exact targets and incomplete model provenance on Memory/SQLite throughout replacement/delete/recreate/reopen.
- Catalog 33 adds only the three File APIs observed in unchanged Commons CLI: getAbsoluteFile, toPath and toString. Exact signatures, official evidence, availability facts and intentionally incomplete receiver dependencies are documented in langmeta/stdlib/README.md. Wrong arity, vendor/source homonyms and full repository/reopen checks accompany the entries. Version/platform conditions do not gate audit admission.
- Complete Java 91.8%, stdlib 87.7% and pipeline 83.3% suites pass. The full pipeline initially found two stale Java snapshot hashes. An external Go overlay substituting HEAD versions of all changed Java/catalog production files produced exactly the same actual hashes as current sources: Main.java 6ebd4dc3bd5d25558cf5ecfedb00b37cad518e0c6ec3d3bd5a052143aff925e0 and lexical snapshot 0fb473619c4fc062f4ef68d2357b915646c654bc98814b1c4329455ab6735863. Update only those exact expectations; preserve all snapshot assertions. This establishes existing expectation drift rather than attributing it to the new parameter identity fix.
- Fixed workspace caches, CGO and full-mode commands follow root rules. Complete Java/stdlib race and affected-package vet pass; related native/dataflow validation and six live Java/Python engine sessions are recorded by their owning modules. Analysis cache identity advances to parser 148 and Java 71 in CodeIndex, plus CatalogVersion 33 and its fingerprint. No full workspace or exhaustive JDK coverage is claimed.

## 2026-12-30 - Stored receiver references and observed builder APIs

- Native cross-file regressions first reproduced missing mutations through returned fields and exact array elements, plus lost zero-iteration loop alternatives. Content writes did not preserve a separate stored reference, and Java discarded an occupied lexical slot when a loop made its value unknown. Reuse bounded valueflow.State.BindReference/References and the existing lexical storage selection; never derive reference identity from arbitrary scalar value flow.
- LocationValues publishes candidate reference alternatives at the actual read operation. Alternatives belong to that access, not a global union of independent allocations. Strong unknown/fresh writes clear stale stored references; conditional writes retain prior possibilities. Existing owner, location, value and path budgets remain in force and publish truncation. Java uses a single current reference version after unconditional reassignment, so a parameter rebound to a fresh object and then stored in a field cannot reconnect the original parameter.
- A final combination test exposed a second producer gap: method results stored directly in a field/array had ReturnsTo facts but no reference binding for the stored result value. Reuse bindJavaReference, already used for local call results, before recording that exact call-result target. The new positive field/array helper-result tests and fresh-result negative remain in the central fixture; they are not replaced by simpler direct-parameter tests. This final change advances the analysis identity again to parser 150 / Java 73, invalidating the intermediate live binary's parser 149 / Java 72 as well as the original baseline.
- Commons CLI's unchanged OptionValidatorTest.setup at lines 145-155 supplies actual previously unresolved indexOf/deleteCharAt calls. Catalog 34 adds exact one/two-argument StringBuilder.indexOf integer signatures and one-argument deleteCharAt returning the receiver, with official Java SE 8 declarations and since=1.5 evidence. Search results carry conservative derived dependencies; deletion is a partial receiver-content write and receiver return, never sanitization or a proof of successful execution.
- Failed approaches retained for attribution: strict catalog loading correctly rejected an effect extent placed in a port and availability placed on an overload group. An initial new test wrongly expected deletion-index candidate removal and modeled provenance on every path. Partial writes still retain opaque fallback and public queries may contain legitimate opaque/native alternatives; the corrected new oracle requires declared model provenance on a modeled path, preserves opaque index candidates, and rejects a declared deletion-model character dependency from the index. Existing assertions and fallback semantics were not weakened.
- Complete affected package tests measure Java 91.7%, tsemitter 85.2% and stdlib 87.7%; core full pipeline 83.3% passes without changing snapshots. Native public queries cover fields, exact arrays, conditional/loop alternatives, reassignment, helper call results, independent/fresh objects, wrong arities and source homonyms on Memory/SQLite through replacement/restoration/reopen. CodeIndex owns final traversal/race/native acceptance, and MGSAST records both preserved live rounds. General heap aliases, dynamic keys and unbounded control-flow combinations remain explicit conservative limits; version/platform do not exclude candidates.

## 2026-12-30 - Observed UTF-16 conversion contracts

- Unchanged Commons CLI OptionValidatorTest.setup and OptionValidator.validate retain known String/Character receiver identities but lack catalog entries for toCharArray and toString(char). Native regression first fails on the original calls. Add these two exact signatures and finite content dependencies to the existing catalog owner; no extractor, resolver algorithm, dependency, schema or public API changes are needed. Official Java SE 8 evidence, since=1.4 for Character and the intentionally absent String since claim are documented in langmeta/stdlib/README.md.
- Catalog 35 and its fingerprint invalidate catalog-34 graphs. String receiver content flows to char[] return slot zero; Character argument one flows to String return slot zero. Character conversion is not sanitization, a successful-execution guarantee or object-reference equivalence. Version/platform remain applicability evidence and never exclude audit candidates.
- An initial new negative assertion expected Java String-to-char incompatibility to reject the signature. Inspection of the shared callshape evaluator showed that unknown Java conversions deliberately retain candidates. Preserve that existing policy and correct the new oracle; do not add a local type rejection or change production matching for this sample. Wrong arity, vendor/source homonyms and independent returned content remain negative cases.
- Full relevant suites pass: stdlib 87.7%, Java 91.7%, pipeline 83.3%; native CodeIndex Memory/SQLite replacement/restoration/reopen tests preserve exact model provenance and reject false content paths. Related stdlib/analysis-identity/closure-adapter race and affected-package vet pass. CodeIndex records the full original-repository and JSON timing checks. Unmodeled String.format and arbitrary heap/dispatch behavior remain explicit boundaries; no workspace-wide acceptance is claimed.

## 2026-12-30 - Model observed Java String.format conservatively

- The unchanged Commons CLI OptionValidator.validate calls at lines 125/132 retained receiver and argument facts but had no catalog contract. Add both official String.format overloads with minimum arities 1/2, Object varargs, String return and since=1.5. Catalog 36 invalidates prior graph identities; no extractor, overload conversion policy or platform admission change.
- Reuse the existing all-arguments content port for possible input-to-return dependencies. Locale, unused surplus arguments, object conversion and Formattable remain conservative; do not claim complete_returns, fresh state, callback execution, sanitization or an exact formatting-language interpreter. Official signature and Formatter references are maintained in langmeta/stdlib/README.md.
- TestJavaFormatContracts covers exact declarations, empty varargs, packed arrays, unknown length, invalid zero arity and vendor identity. Full stdlib/callshape/analysiscontract suites pass at 87.7%/96.8%/94.0%; related race and vet pass. CodeIndex records the native failing-before/passing-after original calls, double-backend lifecycle and full TestStdlib acceptance. Java/Python extractor implementations did not change, so their full suites were not rerun.


## 2026-12-30 - Observed StringBuffer and Python conversion dependencies

- Original Commons CLI HelpFormatterTest.testPrintOptions retains typed StringBuffer.setLength/toString calls but lacked catalog entries. Failing-before native Memory/SQLite evidence is preserved outside Git. Add only the observed String/char append, int setLength (void) and zero-argument toString signatures; model partial receiver content, alias return and String snapshots without adding an extractor, resolver special case or dependency. Stdlib catalog 36→37 invalidates old graphs; official basis and deliberately finite coverage are in langmeta/stdlib/README.md.
- Python encode/decode already had signatures and return types. Their missing behavior models now retain receiver and explicit codec/error-handler influence without complete_returns; builtin catalog 6→7. Custom codecs, keyword/dynamic argument binding and successful execution remain unproved. No version/platform exclusion or sanitizer claim is introduced.
- Initial new catalog tests fail on absent Java entries and nil Python models. Full affected stdlib/builtin/callshape suites pass 596 checks at 87.7%/85.8%/96.8% statement coverage. No language extractor code changed. CodeIndex records the additional generic zero-argument materialization defect exposed by native tests; catalog-only success did not establish end-to-end use. Test fixtures are centrally owned by vulndemo.


## 2026-12-31 - Java static receiver expressions and declared field chains

- User selected one shared receiver/return/callable binding path rather than independent extensions of the legacy call-site resolver. JavaTypeExpression now retains a field selector and a declared static type or unoccupied java.lang prelude type. Actual lexical value occupancy remains authoritative: unknown/shadowed names never acquire a standard-library identity. Source-owned Runtime and an unknown Runtime parameter are explicit regressions.
- The former expression representation stopped at a field access or a static type identifier. Consequently FullValueFlow's exact access value could disable the legacy receiver-site path without providing the downstream resolver a usable type expression. Runtime.getRuntime().exec also lost the static receiver expression. This change records bounded syntax facts only; CodeIndex performs cross-file field/signature selection and generic substitution. The existing Java context representation is extended instead of adding a graph, schema, AST walker or catalog exception.
- Normal-mode Java package tests pass at 91.8% statement coverage; basetypes passes at 81.1%, and the complete Pipeline tests pass at 83.3%. The new static/field/shadowing tests run in base and full modes. No new race-sensitive parser state is introduced; cross-module invocation race is validated by CodeIndex.
- Independent-worktree full tests first exposed hardcoded fixture paths, not production parse failures. Build the Java/Pipeline test binaries with the fixed root Go environment and the isolated go.work, then run them from the original parser package directories to retain the real central fixtures. The Java lexical matrix derives its path from runtime.Caller, so it additionally honors the established MGSAST_TEST_VULNDEMO_ROOT override. No junction or production replacement is added. Initial failures remain distinct from final passing results.
- CodeIndex advances parser contract 150 -> 151 and Java extractor 73 -> 74 to reject stale persisted receiver expressions. Historical Commons CLI sample count 116 -> 119 was a file-count assertion, not a node/edge snapshot. The current immutable sample has 116 files and passes its source-count and SHA256 gate; the user confirmed the old evidence is unavailable, so the extra historical files cannot be identified or attributed. Do not alter the manifest or claim historical reconstruction.

## 2026-12-31 - Remaining workspace failures: call shape and receiver identity

- The authorized repair preserves structured event classification; no live-model calls or full/race rerun is included. Work is isolated from main.
- Go DecodeContent's output nodes exist, but Decode remains unresolved: shared callshape.Evaluate incorrectly treats catalog any and an actual struct pointer as contradictory. Admit Go any/empty-interface parameters while retaining concrete conflicts; existing and new table cases pass (96.8% statement coverage). An initial insertion landed outside the argument loop and failed compilation; it was corrected before acceptance.
- Java receiver metadata mixed a lexical object with an opaque content read, preventing exact OkHttp origin matching. Keep the frozen content sources for effects, but use lexical receiver identities for Calls and ReturnsTo. The regression requires a single actual receiver while retaining content-flow edges. Full Java tests pass at 91.8%.
- Four old fixture tests ignored MGSAST_TEST_VULNDEMO_ROOT in isolated worktrees. Consolidate fixture location with the existing lexical-matrix convention; do not copy fixture sources or create junctions.
- Final related normal-mode tests: Java 91.8%, callshape 96.8%; targeted vet passes. No language-extractor coverage threshold was lowered.

## 2026-12-31 - Preserve receiver content independently of object identity

- The next complete acceptance exposed a producer/consumer contract mismatch in the earlier receiver-identity repair: Calls needed a lexical object for exact origin proof, while external content effects had also consumed that field as the frozen pre-call content list. Removing opaque reads from identity therefore removed builder and partial-write dependencies. The user selected an explicit shared fact extension over reconstructing content in Resolver.
- Add MetaCallReceiverContentValues to the existing receiver contract. Java full mode publishes its already-frozen content sources separately; identity remains in MetaCallReceiverValues. Other language extractors keep their current facts: an absent content field selects direct receiver values, while an explicitly empty content field stays empty. Content cannot prove object identity. The shared decoder, pending DataflowFact projection, deep clones, fact snapshots and reference rewrites preserve this distinction through native and JSON representations.
- Refine both Calls and existing ReturnsTo at the exact owner/file/position/occurrence boundary. Structural method and base-flow function placeholders can differ, so the result must match either the selected call target or the actual CallFact target. Do not use a name-only match or duplicate a return edge. Result-materialization-only refinement was insufficient because full flow reuses completed base facts; that attempt was removed in favor of the existing endpoint refinement owner.
- Regression preserves one receiver, frozen content, result synchronization, nested-occurrence isolation, clone ownership, empty content and JSON round trips. Normal-mode complete package tests pass: basetypes 81.3%, Java 91.8%, endpoints 85.4%; Pipeline 83.3%. Scoped vet passes. The Pipeline runner first failed because legacy relative fixture reads ignored the override in an isolated tree; build the isolated test binary and run it from the original Pipeline directory. No fixture copy, junction, production path change or snapshot adjustment is used.
- CodeIndex owns matching consumer selection and analysis invalidation (Parser 153, Java 76, Resolver 156), plus native Memory/SQLite replacement/reopen and HTTP regression. No other language extractor, catalog content, dependency or public query API changes. No workspace-wide or race pass, live model improvement or historical snapshot reconstruction is claimed.

## 原生图身份编码

采用现有 SHA-256 实现，输入按身份版本、对象类别和字段组依次编码。组数、字段数和 UTF-8 字节长度使用无符号 varint。摘要前八字节按大端序编码为无填充的大写 Base36。节点沿用现有规范字段的选取、排列和缺省值归一化。身份比较直接检查规范字段，供后续短 ID 去重与持久化拒绝碰撞使用。

本阶段交付编码、解析、结构化节点身份和跨平台测试向量。现有 Node.InitNodeID 仍以旧契约生成生产节点，切换前需迁移反向解析消费者并接通 Parser 去重和存储碰撞检查。定向 basetypes 测试通过，语句覆盖率 81.5%，go vet 通过。

## 结构化节点身份与碰撞门禁

- `Node.IdentityTarget` 直接投影 Node 身份字段供上层读取。早期局部变量和参数去重比较结构化身份，遇到相同 ID 的不同事实时记录不可恢复的提取错误。统一最终整理在重写边、元数据和常量引用之前检查计算结果，碰撞时拒绝整个提取结果。PHP 的阶段内整理也报告同一错误。
- `edgevalidation.ValidateEndpointKinds` 复用同一端点语义规则，允许已持有节点事实的调用方直接传入端点类型。旧格式的验证入口暂供尚未切换的提取链路使用。
- 强制碰撞用例验证不改写旧端点、不同身份被拒绝、相同身份正常去重。正常模式 basetypes 82.8%、edgevalidation 80.7%、Pipeline 83.2%、PHP 90.4%，定向 vet 通过。生产 `Node.InitNodeID` 尚待未解析端点迁移后切换。

## 原生目标身份贯通提取与索引

- 已解析引用可只携带短 ID，按原值关联声明行。没有声明行而允许物化的事件和 Rust 标准库目标，显式携带结构化身份到索引定域阶段。原生目标经定域、去重和复制后可校验并物化，持久化边写入前清除临时事实。
- 各语言赋值、返回绑定和调用结果通过提取结果读取端点身份。Go 的未解析调用保留真实调用关系和调用方锚点，返回绑定的可信度以已声明的源端点为依据。生产默认编码的切换仍待其余消费者迁移。
- 定向普通模式测试覆盖纯短 ID 引用、合成目标冲突、边去重及 Go 本地和导入结果绑定。basetypes、tsemitter、graphcopy 和 Pipeline 覆盖率 82.8%–93.1%，本次 12 个语言及框架包为 90.0%–91.9%。定向 vet 通过。

## 节点与目标同时切换的解析预演

- 用仓库外的 Go overlay 预演默认生成短 ID。第一次预演在 Go 和 C# 的声明类型校验中失败，校验器仍从 ID 获取端点类型。声明类型发布和 Pipeline 最终校验改为读取已提取节点和边的结构化事实，未声明的短 ID 与关系方向错误仍会被拒绝。
- 二次预演发现 Go 配置读取先生成临时键 ID、Kotlin 成员归属在缺少列坐标时重算所属类型 ID。Go 改用配置来源和键名去重，边直接引用已经发布的配置节点。Kotlin 按 AST 声明位置关联已发布类或对象，伴生对象的成员继续归属外层类。闭包、参数和框架路由通过同一端点事实读取入口校验归属。
- 最终 overlay 同时启用节点和目标短 ID，12 个顶层定向用例通过，包含七个框架的路由子用例。正常模式 Go 90.4%、Kotlin 90.2%、Pipeline 83.3%、graphrelations 93.1%、edgevalidation 89.5%。declare 与 C# framework 的联合调用覆盖分别为 86.6%、89.2%，定向 vet 通过。
- 预演覆盖选定解析入口。全语言身份生产、下游图查询和三引擎主路径的默认切换仍待验收。

## C 与 C++ 声明和调用身份

- C 和 C++ 的参数归属、成员访问和数据流读取已提取的端点事实。C++ 用实际发布的函数 ID 建立签名关系，参数节点也复用声明身份。C 的变参声明和 Go 的闭包调用将实际参数数量记录在调用边上。C 的 ArgOf 同样保留实参数量，由共享 CallFact 在收集和恢复时传递。
- 双短 ID 预演的 C/C++ 能力矩阵、单文件边语义和 C 变参回归通过。正常模式 basetypes 82.7%、C 90.9%、C++ 90.2%、Go 90.4%、Pipeline 83.3%。历史提取快照和 C++ 未解析调用各模式均通过，定向 vet 通过。
- 尝试直接为 C/C++ 局部变量生成声明身份时，派生内存节点的限定名跟随临时标识变化，C++ FullValueFlow 还会为同一调用新增候选结果边。已撤回该部分试验，保留历史快照断言。默认切换前需要一起迁移局部绑定、派生内存身份和保守调用结果。

## 局部绑定与派生内存身份分离

- 分配、引用和访问节点使用声明字段构建可重复的限定名，作用域由派生节点本身表达。Go 的内联对象使用实际 AST 位置。C/C++ 局部变量直接生成已解析的声明身份，边和引用元数据使用实际节点 ID。
- C++ 基础及全量值流共用调用结果的元数据构造。基础模式保留原始结果。全量模式对实际接收结果的未知调用保留原始结果和一个明确的候选，分别核验被调目标、调用出现位置和归属。C 历史快照仅在测试投影中复原旧的临时端点标签，原始摘要和拓扑断言继续有效。
- 双短 ID 预演通过 C/C++ 单文件边语义、返回关系、C 变参和 C++ 未知调用用例。正常模式 basetypes 82.4%、tsemitter 85.6%、C 90.9%、C++ 90.1%、Go 90.4%、Pipeline 83.3%，定向 vet 通过。CodeIndex 的七项 C++ 索引回归通过。

## Go 本地类型引用与 Kotlin 局部绑定

- Go 本文件类型解析交付已匹配声明的完整类型事实，声明边可从短 ID 关联真实类型。Kotlin 参数在签名和数据流阶段共享声明身份，局部变量直接生成已解析身份。两套 Kotlin 历史摘要仅在测试投影中复原旧端点标签，原始摘要及调用位置断言继续有效。
- Go 与 Kotlin 的边语义和返回关系通过双短 ID 单文件预演，Kotlin 部分 AST 的参数去重及补发回归也通过。正常模式 Go 90.4%、Kotlin 90.2%、Pipeline 83.3%，定向 vet 通过。扩大预演时，C#、JavaScript、Rust、TypeScript 暴露临时绑定与声明登记冲突，Java、PHP、Python 暴露所属节点引用缺失。生产默认切换仍待这些用例复验。

## C#、Rust 声明与类型成员迁移

- C# 与 Rust 在函数签名和数据流阶段复用参数声明，局部变量直接生成已解析身份。Rust 方法、字段、枚举成员及泛型约束关联实际已发布节点，消除不完整的预计算标识。Rust 的保守结果边继续标记候选，实际结果边保留接收者证据。
- 普通模式 C# 90.2%、Rust 90.4%、Pipeline 83.3%，declare 与 Rust、C++ 联合覆盖 85.2%，定向 vet 通过。多语言普通模式边语义、返回关系和泛型矩阵通过。双短 ID 预演覆盖 C、C++、C#、Go、Kotlin、Rust 的相同矩阵子集以及 Rust 泛型接收者。CodeIndex 的 Rust 调用、路由、签名及重开回归通过。
- C# 和 Rust 历史样例中的常量赋值已逐条核对。生产边保留原有推断来源，省去临时目标标签。历史摘要仍由测试投影验证。

## JavaScript 与 TypeScript 声明及调用身份

- 签名和数据流共用参数声明，局部变量、泛型成员、字段访问及框架路由直接引用已发布节点。TypeScript 配置键和消息主题按原始业务身份去重。同一行的 Kafka 和 Redis 同名主题保留不同身份。
- 实参与返回绑定携带结构化的未解析调用目标。全量值流通过精确的词法声明和被调端点识别同文件函数，避免为已知调用生成未知调用候选。未知和运行时调用保留已有候选规则。
- JavaScript 历史赋值样例只在测试投影中恢复原临时目标标签。原始摘要、边拓扑和直接返回边的来源断言保持有效。
- 双短 ID 预演通过 JavaScript、TypeScript 的单文件边语义、返回关系、TypeScript 泛型和消息主题、共享参数身份以及 Express 路由。普通模式 JavaScript 90.2%、TypeScript 90.0%、JavaScript 路由 91.9%、jsts 95.5%、endpoints 86.8%、Pipeline 83.5%，定向 vet 通过。CodeIndex 七项索引回归通过，包含 Memory、SQLite 和路由注册一致性。
- 下一组预演复现 Java、PHP、Python 的归属边错误，涉及重算容器标识及从标识读取声明字段。默认编码仍待该组迁移及下游验证后切换。

## PHP 函数与数据流端点身份

- 参数归属失败有两个原因。参数边依赖长 ID 解码，函数也会在分配 ID 后补写参与身份生成的参数数量。函数、方法和闭包在构造节点时一次性确定签名，后续参数、闭包和局部变量关系复用声明身份。
- 结构化端点查询覆盖 PHPDoc、限定类型、闭包捕获、构造器别名、字段写入、调用结果和输出值。精确限定类型匹配后引用已发布节点并清除此前的未解析目标。
- 双短 ID 预演通过 PHP 单文件边语义及返回关系。普通模式 PHP 90.5%、Pipeline 83.5%，定向 vet 通过。CodeIndex 的限定调用和词法生命周期测试通过，覆盖 Memory 和 SQLite。

## Java 容器归属与数据流端点身份

- 类型、接口和枚举发布时登记语法位置及声明节点。方法、构造器、字段和枚举成员引用实际容器，省去重算容器 ID。捕获和值流共用局部声明生成，字段、存储参数和调用链读取结构化端点。
- 双短 ID 预演通过 Java 的边语义、返回关系、泛型约束和 Spring 路由。普通模式 Java 91.8%、declarations 90.1%、Pipeline 83.5%，定向 vet 通过。CodeIndex 五项定向索引回归通过，覆盖嵌套字段归属、继承字段、返回链、词法和 Spring 路由的后端一致性。

## Python 容器、参数与值流身份

- 方法按直接类语法位置关联已登记容器，同名类的声明分别保留。ORM 使用已经发布的类 ID。参数签名及值流共享真实参数位置，多行参数的读取复用声明节点。局部绑定和外层稳定捕获使用相同构造，路由、WebSocket、配置和消息边直接消费节点。
- 双短 ID 预演通过跨语言边语义、返回关系、泛型约束和框架路由矩阵。Python 多行参数回归在普通模式和预演模式均通过。普通模式 Python 90.1%，Pipeline 83.5%，定向 vet 通过。CodeIndex 六项回归通过，覆盖双后端事实、生成器捕获、同一行 Lambda、配置及消息契约。

## 共享常量、系统符号和位置事实

- 常量及系统调用直接读取边携带的结构化端点，物化后清除原未解析事实。内建函数的参数数量从已确认的符号事实传入。Go 局部和显式类型引用使用同一声明身份，SQL、Flag、ORM 和 WebSocket 的边引用已登记节点。JS/TS 位置流读取实际声明的名称和类型。
- 新增回归检查短 ID 的常量源、内建调用目标、参数数量和端点清理。该用例及多语言语义矩阵通过双短 ID 预演。普通模式 Go 90.3%、jsts 95.5%、endpoints 86.8%、parserowned 87.5%、Pipeline 83.5%，定向 vet 通过。
- 扩展到 CodeIndex 原生预演后，导入和 Java Spring 路由通过。部分其他索引入口在阶段 3 报告端点或归属错误，需在默认切换前修复。

## 原生短 ID 的 Go 值流与 Java 字段目标

- Go 全量值流通过提取结果确认来源身份，移除按旧标识分隔符筛选的逻辑。真实内存访问节点可继续连接赋值目标。
- Java 全量赋值通过提取结果取得目标端点。尚未解析的字段保留结构化身份，避免在索引阶段被误认为缺失的真实声明。
- Go 90.3%、Java 91.8%，相关包与定向 vet 通过。与 CodeIndex 修复联合预演时，Go 值流冷重开以及 Java 跨文件调用和返回链的 Memory/SQLite 对照通过。

## 原生节点 ID 默认生成

- 节点声明及未解析端点直接由结构化身份生成大写 Base36 ID。历史编码仍可由旧数据读取，测试快照按原摘要核验。
- C++ 构造调用通过精确的词法类型声明定位已发布节点，命名空间、结构体及类型别名的关系复用声明 ID。Kotlin 调用结果沿用已选目标的声明身份，调用点参数数量单独携带。系统符号的来源以目录校验和结构化证据为准。
- 定向语句覆盖率为 basetypes 82.4%、tsemitter 86.4%、C++ 90.1%、Kotlin 90.2%、Kotlin declarations 95.0%、Rust 90.4%、pipeline 83.5%。定向 go vet 通过。跨仓库联合验收继续在功能工作区执行。

## 原生调用点与派生值流身份

- Go 实参、嵌套调用结果和结构化调用共享 AST 实参数量。此前同一处未解析调用因参数数量一边缺失而生成两个 ID，导致索引后无法绑定实际返回值。
- 闭包调用核对结构化已解析目标和精确调用点，重定位时清除旧虚拟事实。覆盖已绑定、列未知和候选竞争，保留管线历史快照摘要。
- Go、端点工具、pipeline、basetypes、tsemitter 定向覆盖率依次为 90.4%、86.8%、83.5%、82.4%、86.4%。
