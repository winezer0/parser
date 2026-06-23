"""
扫描 parser/languages/ 下的Go文件，将Meta硬编码字符串替换为 basetypes.Meta* 常量。

规则：
- 只替换 map 字面量中的 key: "meta_value" 形式
- 跳过测试文件
- 如果文件尚未 import basetypes，自动补全
"""
import re
import os
import glob

# 从 meta.go 读取所有 Meta 常量
META_FILE = r"C:\ISEC\Deving\parser\internal\parser\basetypes\meta.go"

# 构建 "string_value" → "MetaConstName" 映射
meta_value_to_const = {}
with open(META_FILE, encoding='utf-8') as f:
    for line in f:
        m = re.match(r'\s+Meta(\w+)\s+=\s+"([^"]+)"', line)
        if m:
            const_name = "Meta" + m.group(1)
            str_value = m.group(2)
            meta_value_to_const[str_value] = const_name

print(f"Loaded {len(meta_value_to_const)} meta constants")

# 要扫描的目录
target_dirs = [
    r"C:\ISEC\Deving\parser\internal\parser\languages",
]

# 收集所有 .go 文件（跳过 _test.go）
go_files = []
for d in target_dirs:
    for root, dirs, files in os.walk(d):
        for f in files:
            if f.endswith(".go") and not f.endswith("_test.go"):
                go_files.append(os.path.join(root, f))

print(f"Scanning {len(go_files)} Go files...")

# 按 string value 长度降序排序，避免短匹配（如 "type"）优先于长匹配
meta_values_sorted = sorted(meta_value_to_const.keys(), key=len, reverse=True)

total_fixes = 0

for filepath in go_files:
    with open(filepath, encoding='utf-8') as f:
        content = f.read()
    
    original = content
    fixes_in_file = 0

    # 查找 map key 模式: "string_lit":  或  "string_lit" :
    # 在 map 字面量中（在 { } 内）
    for val in meta_values_sorted:
        const_name = meta_value_to_const[val]
        # 匹配 map key: "val" 后面紧跟冒号（可能在 map 上下文中）
        # 使用 lookahead 确保后面是冒号
        pattern = r'"' + re.escape(val) + r'"(?=\s*:)'
        replacement = 'basetypes.' + const_name
        
        new_content, count = re.subn(pattern, replacement, content)
        if count > 0:
            content = new_content
            fixes_in_file += count
    
    if fixes_in_file > 0:
        total_fixes += fixes_in_file
        
        # 检查是否需要添加 basetypes 导入
        if 'basetypes.' in content and '"github.com/zzet/gortex/parser/basetypes"' not in content:
            # 在 import 块中添加
            import_pattern = r'(\t"github\.com/zzet/gortex/parser/[^"]+")'
            # 找到最后一个项目内导入
            matches = list(re.finditer(import_pattern, content))
            if matches:
                last_import = matches[-1]
                insertion = '\n\t"github.com/zzet/gortex/parser/basetypes"'
                # 检查是否已存在
                if insertion.strip() not in content:
                    content = content[:last_import.end()] + insertion + content[last_import.end():]
                    print(f"  -> Added basetypes import to {os.path.relpath(filepath, r'C:\ISEC\Deving\parser')}")
        
        with open(filepath, 'w', encoding='utf-8') as f:
            f.write(content)
        
        print(f"  Fixed {fixes_in_file} hardcoded meta string(s) in {os.path.relpath(filepath, r'C:\ISEC\Deving\parser')}")

print(f"\nTotal: {total_fixes} hardcoded meta strings replaced with constants")