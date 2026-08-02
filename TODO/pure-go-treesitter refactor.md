# gotreesitter v0.40 Query（搜索语法）完整情况总结

odvcencio/gotreesitter-docs:
https://github.com/odvcencio/gotreesitter-docs

先给核心结论：
**标准Tree-sitter Query语法主体全部实现，但 ≠ 100% 和C原版完全对齐；绝大多数日常业务查询可用，存在少量边界特性缺失、行为细微差异。**


## 一、已经完整支持的查询能力（95%常规场景）
### 1. 基础S表达式模式
- 节点匹配、子节点匹配、命名字段 `name: (identifier)`
- 捕获 `@capture`
- **量词 `? * +`**（可选、零或多、一或多）
```lisp
(function_declaration
  name: (identifier) @func_name
  parameters: (parameters)? @params)
```
✅ 完全支持

### 2. 主流内置 Predicate（断言）
```
#eq? / #not-eq?
#any-eq? / #any-not-eq?
#match? / #any-match?
#contains? / #any-contains?
#is? / #is-not?
#any-of?
#set! / #offset! / #strip! / #select-adjacent!
```
官方README标注：**主流高亮/标签查询全部可以正常编译运行**
> 仓库自测：156套高亮query、69套tags查询全部兼容通过。

### 3. API体系
`NewQuery` / `QueryCursor.Exec` / `NextMatch()` / 遍历Captures
节点范围、文本读取、多层嵌套查询、增量解析后再次执行查询，均可正常使用。

## 二、明确缺失/存在限制的特性（重点风险）
### 1. 不存在 `#lua-match?`
原版tree-sitter支持lua正则匹配；**gotreesitter没有实现**。
如果你现有query大量使用 `#lua-match?`，迁移必须改写为 `#match?`（Go正则）。

### 2. 没有自定义外部Predicate注册机制
C官方绑定允许注册自定义predicate；gotreesitter目前仅内置固定断言，无法扩展。

### 3. 复杂歧义场景匹配结果可能不一致
底层GLR解析路径选择、错误恢复策略和C原版不完全一致。
极端畸形代码、存在语法歧义的代码：
**同一套Query，有可能捕获结果和 go-tree-sitter(CGO) 不一样。**

> 普通规范业务代码几乎碰不到；代码格式化工具、模糊语法修复工具更容易触发差异。

### 4. Query高级API少量未补齐
原版C API中：
`DisableCapture()`、`DisablePattern()`、`is_pattern_rooted`、`is_pattern_non_local` 这类精细化控制接口**没有全部暴露**。
如果你只是执行查询、拿捕获节点，不受影响；如果需要动态修改Query对象，则受限。

### 5. Injection（语法注入）兼容性警告
如HTML内JS、Markdown代码块这类 `#injection` 查询：
基础注入可用，但**部分复杂注入组合场景尚未充分打磨**。
很多语法的 injection 依赖外部扫描器协同，小众语言容易踩坑。

## 三、区分两种使用场景判断能不能迁移
### ✅ 可以放心迁移（你的查询满足下面）
1. Query只使用：节点匹配、捕获、`#eq?` `#match?` `#contains?` 等通用断言；
2. **不使用 `#lua-match?`**；
3. 不依赖动态禁用捕获、自定义predicate；
4. 处理主流编程语言（Go/TS/JS/Python/C/Rust等），极少处理畸形/模糊代码；
5. 不需要大量复杂injection语法解析。

> 绝大多数静态代码扫描、函数/导入提取、简单语法高亮工具都属于这类。

### ⚠️ 需要谨慎、必须做双向对比测试
1. Query大量使用 `#lua-match?`；
2. 重度依赖markdown/html等带多层injection的文档语法；
3. 业务强要求：**解析捕获结果必须和C版tree-sitter100%一致**；
4. 需要处理大量语法错误、不规范代码。

## 四、实操建议
1. 迁移前：把你项目所有`.scm`查询文件收集出来，写自动化测试：
   同一份源码，同时跑 `go-tree-sitter` 和 `gotreesitter`，对比捕获节点范围、文本。
2. 检索所有query，全局搜索 `#lua-match?`，提前替换；
3. 锁定版本 `v0.40.0`，不要使用latest，防止后续0.x破坏性API变更；
4. 如果发现捕获结果不一致，优先构造最小复现demo提交issue给作者。

## 一句话总结
> **日常标准Tree-sitter搜索语法已经足够完善；但不是100%完整复刻C原版，存在少量冷门断言、高级API、边界行为差异，不能直接假设“零改动无缝迁移”。**

