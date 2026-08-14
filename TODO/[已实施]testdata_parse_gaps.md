# Testdata Parse Gaps

## Scope

These issues were found by parsing all projects under `parser/testdata/basedemo`,
`parser/testdata/fulldemo`, and `parser/testdata/forest`.

All listed gaps have been fixed and are covered by the hard-coded testdata
assertions.

## Issue List

### 1. C++ field write edge is missing

Status: fixed.

- Fixture: `testdata/basedemo/cpp/func_call.cpp`
- Source construct: `cfg.port = port` in `set_port`.
- Expected result: `set_port -> port` with `EdgeWrites`.
- Observed result: the `port` field node exists, but no matching `writes` edge is emitted.

#### Proposed fix

1. Inspect the C++ assignment-expression handler for qualified field expressions.
2. Resolve the left-hand `cfg.port` receiver through the parameter type `AppConfig`.
3. Emit `EdgeWrites` to the existing `port` field node using the normal `ToNode` path.
4. Keep read and write classification separate for compound assignments and increment expressions.

#### Acceptance

- The fixture emits exactly one `writes` edge from `set_port` to `AppConfig.port`.
- Existing `get_host -> host` `reads` coverage remains unchanged.
- C++ dataflow tests cover direct field writes, qualified receiver writes, and an
  unrelated local assignment.

### 2. C++ interface method is not extracted

Status: fixed.

- Fixture: `testdata/basedemo/cpp/iface/vuln_runner.h`
- Source construct: pure virtual method `VulnRunner::run`.
- Expected result: a `method` node named `run`, associated with `VulnRunner`.
- Observed result: `VulnRunner` is extracted, but its method node is missing.

#### Proposed fix

1. Inspect the C++ query capture and method declaration handler for pure virtual
   function declarations.
2. Include declarations with a trailing `= 0` in method extraction.
3. Emit the method's parameter, return type, and `member_of` relation consistently
   with ordinary class methods.

#### Acceptance

- `VulnRunner::run` is extracted as a method node.
- Its `member_of` edge targets `VulnRunner`.
- Existing ordinary and overridden C++ method extraction tests remain passing.

### 3. Kotlin interface implementation target kind is inconsistent

Status: fixed.

- Fixture: `testdata/basedemo/kotlin/cmd_exec/InterfaceImpl.kt`
- Source construct: `class InterfaceImpl : VulnChild(), VulnRunner`.
- Expected result: an `implements` edge from `InterfaceImpl` to the
  `VulnRunner` interface.
- Observed result: the implementation relation is reported with a target kind
  that does not satisfy the test's interface-target contract.

#### Proposed fix

1. Trace Kotlin supertype classification for imported and unresolved symbols.
2. Preserve interface identity when the imported declaration is known to be an
   interface; do not downgrade it to a generic type target.
3. Ensure unresolved targets use `KindInterface` for `implements` edges and
   `KindType` for superclass `extends` edges.

#### Acceptance

- `InterfaceImpl implements VulnRunner` has `EdgeImplements` and a
  `KindInterface` target.
- `InterfaceImpl extends VulnChild` remains an `EdgeExtends` relation with a
  `KindType` target.
- Import resolution and cross-file Kotlin tests remain passing.

### 4. TypeScript interface implementation target kind is inconsistent

Status: fixed.

- Fixture: `testdata/basedemo/typescript/cmd_exec/interface_impl.ts`
- Source construct: `class InterfaceImpl extends VulnChild implements VulnRunner`.
- Expected result: an `implements` edge from `InterfaceImpl` to the
  `VulnRunner` interface.
- Observed result: the implementation relation is reported with a target kind
  that does not satisfy the test's interface-target contract.

#### Proposed fix

1. Inspect TypeScript heritage clause classification for unresolved interface
   targets.
2. Use imported declaration metadata when available to distinguish interfaces
   from classes.
3. Emit unresolved `ToNode` targets with `KindInterface` for `implements` and
   `KindType` for `extends`.

#### Acceptance

- `InterfaceImpl implements VulnRunner` has `EdgeImplements` and a
  `KindInterface` target.
- `InterfaceImpl extends VulnChild` remains an `EdgeExtends` relation with a
  `KindType` target.
- Existing TypeScript heritage and import tests remain passing.

### 5. Forest Vue fixture produces only a file node

Status: fixed.

- Fixture: `testdata/forest/vue/demo.vue`
- Source constructs: Vue component `App`, `data()`, and `handleClick()`.
- Expected result: component/type and function or method nodes for the script
  block.
- Observed result: only the `file` node is emitted; `App`, `data`, and
  `handleClick` are absent.

#### Proposed fix

1. Confirm whether the Vue grammar's `tags.scm` query exposes embedded script
   nodes or only the outer Vue document.
2. Add Vue-specific extraction for the `<script>` block, or extract the embedded
   JavaScript subtree with correct source offsets.
3. Preserve the `.vue` file path and line/column positions when emitting nodes.
4. Extract the component object and its `data` and `methods.handleClick`
   members without treating template text or style text as JavaScript.

#### Acceptance

- The fixture emits nodes for `App`, `data`, and `handleClick`.
- Node source positions point to the script block rather than the template or
  style block.
- The existing forest tests for Crystal, Dotenv, Elm, Go templates, Haskell,
  and Solidity remain passing.

## Verification Plan

After implementation, run:

```text
go test ./testdata-parser -run TestBasedemoProjects
go test ./testdata-parser -run TestFulldemoProjects
go test ./testdata-forest -run TestForestSemanticResults
go test ./languages/cpp ./languages/kotlin ./languages/typescript
```

The tests must retain hard-coded expected symbols and edge relationships. A
passing test must demonstrate the exact missing result has been restored, not
only that the file contains nodes or edges.
