#!/usr/bin/env python3
"""Analyze generated testdata-parser JSON results for UNRS governance."""

from __future__ import annotations

import json
import pathlib
import re
from collections import Counter


RESULT_DIR = pathlib.Path(__file__).resolve().parents[1] / "testdata-parser-results"
UNIFIED_KIND_RE = re.compile(r"^(?:NODE|UNRS)::\[([^\]]*)\]")


def is_unrs(value: object) -> bool:
    return isinstance(value, str) and value.startswith("UNRS::")


def is_node(value: object) -> bool:
    return isinstance(value, str) and value.startswith("NODE::")


def endpoint_kind(value: object) -> str:
    if not isinstance(value, str):
        return ""
    match = UNIFIED_KIND_RE.match(value)
    return match.group(1) if match else ""


def edge_signature(edge: dict) -> tuple:
    meta = json.dumps(edge.get("meta"), sort_keys=True, ensure_ascii=False)
    return (
        edge.get("from", ""),
        edge.get("to", ""),
        edge.get("kind", ""),
        edge.get("source_file") or edge.get("sourceFile") or "",
        edge.get("line") or 0,
        edge.get("source") or "",
        edge.get("alias") or "",
        edge.get("arg_count") or edge.get("argCount") or "",
        meta,
    )


def edge_file(edge: dict, fallback: str) -> str:
    return edge.get("source_file") or edge.get("sourceFile") or edge.get("file") or fallback


def same_file_unrs_from_candidates(files: list[dict]) -> tuple[int, int]:
    real_candidates = 0
    import_only = 0
    for file_result in files:
        nodes_by_name: dict[str, list[dict]] = {}
        for node in file_result.get("nodes", []):
            nodes_by_name.setdefault(node.get("name", ""), []).append(node)
        for edge in file_result.get("edges", []):
            if not is_unrs(edge.get("from")):
                continue
            name = endpoint_name(edge.get("from"))
            matches = [n for n in nodes_by_name.get(name, []) if n.get("kind") != "import"]
            if matches:
                real_candidates += 1
                continue
            if nodes_by_name.get(name):
                import_only += 1
    return real_candidates, import_only


def endpoint_name(value: object) -> str:
    if not isinstance(value, str):
        return ""
    parts = value.split("::")
    if len(parts) < 3:
        return ""
    raw = parts[2]
    return raw[1:-1] if raw.startswith("[") and raw.endswith("]") else raw


def load_results() -> tuple[list[dict], list[dict], list[tuple[str, dict]]]:
    nodes: list[dict] = []
    edges: list[tuple[str, dict]] = []
    files: list[dict] = []
    for path in sorted(RESULT_DIR.glob("*.json")):
        with path.open(encoding="utf-8") as fh:
            data = json.load(fh)
        for file_result in data.get("files", []):
            files.append(file_result)
            nodes.extend(file_result.get("nodes", []))
            fallback = file_result.get("file") or path.name
            for edge in file_result.get("edges", []):
                edges.append((fallback, edge))
    return files, nodes, edges


def main() -> None:
    files, nodes, file_edges = load_results()
    edges = [edge for _, edge in file_edges]
    endpoints = [endpoint for edge in edges for endpoint in (edge.get("from"), edge.get("to"))]
    unrs_to = [edge for edge in edges if is_unrs(edge.get("to"))]
    unrs_from = [edge for edge in edges if is_unrs(edge.get("from"))]
    imports = [edge for edge in edges if edge.get("kind") == "imports"]
    signatures = Counter(edge_signature(edge) for edge in edges)

    print(f"Files: {len(files)}")
    print(f"Nodes: {len(nodes)}")
    print(f"Edges: {len(edges)}")
    print(f"UNRS To: {len(unrs_to)}")
    print(f"UNRS From: {len(unrs_from)}")
    print(f"Empty-kind endpoints: {sum(1 for x in endpoints if isinstance(x, str) and (x.startswith('UNRS::[]') or x.startswith('NODE::[]')))}")
    print(f"Non-unified endpoints: {sum(1 for x in endpoints if x and not (is_unrs(x) or is_node(x)))}")
    print(f"Nested UNRS: {sum(1 for x in endpoints if isinstance(x, str) and x.count('UNRS::') > 1)}")
    print(f"Duplicate edge groups: {sum(1 for count in signatures.values() if count > 1)}")
    print(f"Import missing Source: {sum(1 for edge in imports if not edge.get('source'))}")
    print(f"Resolver-marked edges: {sum(1 for edge in edges if isinstance(edge.get('meta'), dict) and edge['meta'].get('resolver_scope'))}")
    real_candidates, import_only = same_file_unrs_from_candidates(files)
    print(f"UNRS From same-file real node candidates: {real_candidates}")
    print(f"UNRS From same-file import-only name matches: {import_only}")
    print(f"Import Source distribution: {dict(Counter(edge.get('source', '') for edge in imports))}")
    print(f"UNRS endpoint kind distribution: {dict(Counter(endpoint_kind(x) for x in endpoints if is_unrs(x)))}")
    print(f"UNRS To by edge kind: {dict(Counter(edge.get('kind') for edge in unrs_to))}")
    print(f"UNRS From by edge kind: {dict(Counter(edge.get('kind') for edge in unrs_from))}")
    top_files: Counter[str] = Counter()
    for fallback, edge in file_edges:
        count = int(is_unrs(edge.get("from"))) + int(is_unrs(edge.get("to")))
        if count:
            top_files[edge_file(edge, fallback)] += count
    print(f"UNRS top files: {dict(top_files.most_common(15))}")


if __name__ == "__main__":
    main()
