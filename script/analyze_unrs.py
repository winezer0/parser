#!/usr/bin/env python3
"""Summarise unresolved parser endpoints from testdata-parser JSON results."""

from __future__ import annotations

import json
import re
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "testdata-parser-results"
KIND_RE = re.compile(r"^UNRS::\[([^\]]*)\]")


def endpoint_kind(endpoint: str) -> str:
    match = KIND_RE.match(endpoint)
    if not match:
        return ""
    return match.group(1)


def main() -> None:
    stats = Counter()
    from_edges = Counter()
    to_edges = Counter()
    endpoint_kinds = Counter()
    files = Counter()
    empty_samples = []
    for path in sorted(ROOT.glob("*.json")):
        data = json.loads(path.read_text(encoding="utf-8"))
        for file_result in data.get("files", []):
            file_name = file_result.get("file", "")
            for edge in file_result.get("edges", []):
                stats["edges"] += 1
                for side in ("from", "to"):
                    endpoint = edge.get(side, "")
                    if not endpoint.startswith("UNRS::"):
                        continue
                    stats[f"unrs_{side}"] += 1
                    kind = endpoint_kind(endpoint)
                    endpoint_kinds[kind] += 1
                    files[(path.name, file_name)] += 1
                    if side == "from":
                        from_edges[edge.get("kind", "")] += 1
                    else:
                        to_edges[edge.get("kind", "")] += 1
                    if kind == "" and len(empty_samples) < 20:
                        empty_samples.append((path.name, file_name, side, edge.get("kind"), endpoint))
    report = {
        "summary": dict(stats),
        "unrs_from_by_edge_kind": from_edges.most_common(),
        "unrs_to_by_edge_kind": to_edges.most_common(),
        "unrs_endpoint_kinds": endpoint_kinds.most_common(),
        "top_files": [(list(key), value) for key, value in files.most_common(20)],
        "empty_kind_samples": empty_samples,
    }
    print(json.dumps(report, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
