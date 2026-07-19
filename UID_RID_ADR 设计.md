# ADR: ID / RID / UID lifecycle

> Status: proposed. This pass records the contract only; it does not add new struct fields.

## Terms

- `ID`: current serialized endpoint string used by existing APIs (`NODE::...` or `UNRS::...`). It is a compatibility/display field and may change when an unresolved endpoint is bound to a real node.
- `RID`: Raw ID. Immutable parser-captured reference identity for the original syntax occurrence. It answers: "what did the source code refer to at this edge endpoint before resolution?"
- `UID`: stable semantic node identity. It answers: "which real graph node/symbol does this endpoint represent after binding?"

## Node fields

- `Node.ID`: current backward-compatible node ID.
- `Node.UID`: future canonical node identity. It must be stable across enrichment; adding metadata, source classification, confidence, or resolver facts must not change it.
- `Node.RID`: only useful when a real node is created from a raw parser artifact. For ordinary declarations, `RID` may equal the initial declaration `UID` or stay empty.

## Edge fields

- `Edge.From` / `Edge.To`: current endpoint strings for backward compatibility.
- `Edge.FromRID` / `Edge.ToRID`: captured once immediately after parser edge creation, before any same-file convergence or resolver rewrite.
  - If the endpoint is already a real node, the RID is the original `NODE::...` endpoint.
  - If the endpoint is unresolved, the RID is the original `UNRS::...` endpoint.
  - It must never be recomputed after resolver binding.
- `Edge.FromUID` / `Edge.ToUID`: canonical semantic bindings.
  - Parser may fill these when it already points at a real parser node.
  - Resolver fills missing UID fields when it binds an unresolved endpoint.
  - Resolver must not mutate `RID`; it may update `To` for compatibility and fill `ToUID`.

## Example

Before resolver:

```text
To    = UNRS::[function]::[run]::[]::[-1]::[-1]::[Language:go]
ToRID = UNRS::[function]::[run]::[]::[-1]::[-1]::[Language:go]
ToUID = ""
```

After resolver binds to a real same-workspace method:

```text
To    = NODE::[method]::[Run]::[common/vuln_child.go]::[7]::[0]::[PkgName:common]::[TypeName:VulnChild]
ToRID = UNRS::[function]::[run]::[]::[-1]::[-1]::[Language:go]
ToUID = uid:go:common:VulnChild.Run
```

## Design rule

`RID` is occurrence identity; `UID` is symbol identity. They intentionally solve different problems and should not be collapsed into one hash.

`ToNode` should remain an endpoint encoder/parser helper. Do not put resolver lifecycle state into `ToNode`; lifecycle fields belong on `Node` and `Edge`.
