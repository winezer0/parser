"""
find_hardcoded_doubleslash.py — 扫描 Go 源文件中所有 `"::"` 硬编码的 ID 构造模式。

扫描范围: parser/languages/**/*.go (含 _test.go)
排除: .git, vendor, 参考代码
输出: 按文件分组，每条包含行号、代码上下文、分类标记

分类标记说明:
  [ID]     = 节点 ID / 边目标 ID 构造 — 需要修复为 ToNode{}
  [DEDUP]  = seen map 去重键 — 不是节点 ID，可改可不改
  [PARSE]  = 解析/提取逻辑（如 PHP ::class）— 非 ID 构造
  [DATA]   = 纯数据值（函数名、路径等）— 非 ID 构造  
  [FIXED]  = 已在 ToNode 结构化字段中（QualName 等）— 已修复
  [COMMENT]= 注释中的内容 — 忽略

用法:
  python script/find_hardcoded_doubleslash.py [--test]
    默认仅扫描非测试文件；--test 时仅扫描测试文件
"""

import os
import re
import sys

BASE_DIR = os.path.join(os.path.dirname(__file__), "..", "internal", "parser", "languages")

# Known OK patterns (keys in structured ToNode fields, parse syntax, etc.)
OK_PATTERNS = [
    # ToNode standard format
    '"NODE::',
    '"UNRS::',
    # Pre-fixed fields (QualName/Package values - these are STRUCTURED data, not ID construction)
    'QualName: "temporal::',
    'QualName: "route::',
    # Results from struct fields (ToNodeID output)
    '.ToNodeID()',
    # Rust/C++ path syntax parsing  
    '"crate::',
    '"super::',
    '"self::',
    # PHP ::class syntax stripping
    '"::class"',
    # Comments
    '// "',
    '//  ',
    # Test data strings (expected values)
    '"route::',
    '"unresolved::',
    '"table::',
    '"db::orm::',
    '"event::',
    '"annotation::',
    '"task::celery::',
    # Excel/CSV separator strings (not ID)
    '"::"',
]


def classify(line: str, code: str) -> str:
    """Classify a :: hit into a category."""
    stripped = code.strip()

    # Skip comments
    if stripped.startswith("//") or stripped.startswith("*"):
        return "COMMENT"

    # Seen map dedup keys (ownerID + "::ann::" + name) - not node IDs
    if '"::ann::"' in stripped or '"::ann::' in stripped:
        return "DEDUP"

    # Already fixed: inside ToNode struct field
    if 'QualName:' in stripped and '"temporal::' in stripped:
        return "FIXED"
    if 'QualName:' in stripped and '"route::' in stripped:
        return "FIXED"

    # Parse/attribute handling
    if '::class' in stripped and ('TrimSuffix' in stripped or 'TrimPrefix' in stripped):
        return "PARSE"

    # Data values (method names, etc.)
    if '"HttpServer::run"' in stripped:
        return "DATA"

    # The remaining are likely ID construction that NEEDS FIX
    return "ID"


def scan_file(filepath: str, only_test: bool) -> list:
    """Scan a single .go file for :: in string literals."""
    basename = os.path.basename(filepath)
    is_test = basename.endswith("_test.go")

    if only_test and not is_test:
        return []
    if not only_test and is_test:
        return []

    results = []
    with open(filepath, "r", encoding="utf-8", errors="replace") as f:
        try:
            lines = f.readlines()
        except Exception:
            return []

    for lineno, line in enumerate(lines, 1):
        # Skip pure comment lines quickly
        stripped = line.strip()
        if stripped.startswith("//"):
            continue

        # Find "..." containing ::
        for m in re.finditer(r'"[^"]*::[^"]*"', line):
            literal = m.group()

            # Skip OK patterns
            skip = False
            for ok in OK_PATTERNS:
                if ok in literal:
                    skip = True
                    break
            if skip:
                continue

            cat = classify(line, stripped)
            relpath = os.path.relpath(filepath, BASE_DIR)
            results.append((relpath, lineno, cat, line.rstrip()))

    return results


def main():
    only_test = "--test" in sys.argv

    all_results = []
    for root, dirs, files in os.walk(BASE_DIR):
        # Skip hidden dirs
        dirs[:] = [d for d in dirs if not d.startswith(".")]
        for f in files:
            if f.endswith(".go"):
                filepath = os.path.join(root, f)
                all_results.extend(scan_file(filepath, only_test))

    if not all_results:
        print("No '::' hardcoded ID patterns found in *.go files.")
        return

    # Sort: by category then by file
    cat_order = {"ID": 0, "DEDUP": 1, "PARSE": 2, "DATA": 3, "FIXED": 4, "COMMENT": 5}

    # Group by category
    by_cat: dict[str, list] = {}
    for path, line, cat, code in sorted(
        all_results, key=lambda x: (cat_order.get(x[2], 9), x[0], x[1])
    ):
        by_cat.setdefault(cat, []).append((path, line, code))

    total = len(all_results)
    for cat in ["ID", "DEDUP", "PARSE", "DATA", "FIXED", "COMMENT"]:
        items = by_cat.get(cat, [])
        if not items:
            continue
        label = {"ID": "*** NEEDS FIX ***", "DEDUP": "(dedup key, opt)", 
                 "PARSE": "(parse logic)", "DATA": "(data value)",
                 "FIXED": "(already fixed)", "COMMENT": "(comment)"}.get(cat, "")
        print(f"\n{'='*60}")
        print(f"  [{cat}] {label} ({len(items)} hits)")
        print(f"{'='*60}")
        for path, line, code in items:
            print(f"  {path}:{line}")
            print(f"    {code.strip()}")

    print(f"\n{'='*60}")
    print(f"  TOTAL: {total} hits")
    print(f"  NEEDS FIX (ID): {len(by_cat.get('ID', []))}")

    # Summary by file for ID category
    if "ID" in by_cat:
        from collections import Counter
        file_counts = Counter(path for path, _, _ in by_cat["ID"])
        print(f"\n  Files with ID issues:")
        for f, c in file_counts.most_common():
            print(f"    {f}: {c}")


if __name__ == "__main__":
    main()
