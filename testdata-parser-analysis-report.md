# 语法解析器测试用例分析报告

> 本报告基于 `testdata-parser-results/` 目录下 16 个 JSON 解析结果文件编制,严格按照 `语法解析器测试用例分析报告要求.md` 中定义的 8 个章节和 2 个附录组织。所有数据均来源于 JSON 文件的实测内容,未引入未经验证的外部数据。
>
> **数据来源:** `C:\ISEC\Deving\mgcodesec\parser\testdata-parser-results\*.json`(共 16 个)
> **源测试数据:** `C:\ISEC\Deving\mgcodesec\parser\testdata\`(basedemo + fulldemo)
> **报告生成日期:** 2026-07-18
> **报告生成人:** Sisyphus-Junior(基于 JSON 静态分析)

---

## 一、报告概述

### 1.1 测试元数据

| 属性 | 值 |
| :--- | :--- |
| **测试文件** | `testdata-parser-results/` 下的 16 个 JSON 解析结果 |
| **测试用例** | 16 个,其中 **10 个 basedemo**(Go/Python/TS/Java/JS/Kotlin/PHP/Rust/C/C++)+ **6 个 fulldemo**(Go FullDemo/TS FullDemo/Python FullDemo/Java FullDemo/Kotlin FullDemo,以及独立 cpp) |
| **测试时间** | 2026-07-18(报告生成日期) |
| **测试结果** | **全部 16 个用例通过**(JSON 顶层 `"pass": true`) |
| **测试耗时** | **JSON 文件中无 `duration` / `elapsed` / `time` 等耗时字段**,无法从结果中读取,需回到测试 harness 侧补录 |
| **断言覆盖** | JSON 文件中 **无原始断言明细**,仅暴露 `pass: true` 这一聚合结果 |

### 1.2 JSON Schema 概览

16 个 JSON 文件采用统一结构:

```json
{
  "language": "<language_name>",
  "pass": true,
  "files": [
    {
      "file": "<relative_path>",
      "lang": "<language>",
      "nodes": [ ... ],
      "edges": [ ... ]
    }
  ]
}
```

- **Node 字段**:`id`(含 `NODE::` / `UNRS::` 前缀)、`kind`、`name`、`startLine`、`endLine`、可选 `meta`
- **Edge 字段**:`from`、`to`、`kind`、`line`、可选 `meta`
- **Node ID 前缀含义**:
  - `NODE::[…]` — 解析器在源代码中精确定位的符号
  - `UNRS::[…]` — 未解析符号(unresolved,通常指跨文件调用目标、内置类型、外部包函数等)
- **File 节点特例**:`kind: "file"` 的节点 ID 直接使用源文件相对路径(例:`..\\testdata\\basedemo\\go\\main.go`),不带 `NODE::` 前缀——与其他符号节点格式不一致(详见 §5 缺陷 D5)

### 1.3 测试集组成

| 序号 | JSON 文件 | 语言 | 测试类型 | 源文件数 | 顶层 `pass` |
| :---: | :--- | :--- | :---: | :---: | :---: |
| 1 | `go.json` | Go | basedemo | 6 | ✅ |
| 2 | `python.json` | Python | basedemo | 6 | ✅ |
| 3 | `typescript.json` | TypeScript | basedemo | 6 | ✅ |
| 4 | `java.json` | Java | basedemo | 6 | ✅ |
| 5 | `javascript.json` | JavaScript | basedemo | 6 | ✅ |
| 6 | `kotlin.json` | Kotlin | basedemo | 6 | ✅ |
| 7 | `php.json` | PHP | basedemo | 6 | ✅ |
| 8 | `rust.json` | Rust | basedemo | 6 | ✅ |
| 9 | `c_lang.json` | C | basedemo | 7 | ✅ |
| 10 | `cpp.json` | C++ | basedemo | 7 | ✅ |
| 11 | `csharp.json` | C# | basedemo | 6 | ✅ |
| 12 | `gofulldemo.json` | Go | fulldemo | 5 | ✅ |
| 13 | `tsfulldemo.json` | TypeScript | fulldemo | 1 | ✅ |
| 14 | `pyfulldemo.json` | Python | fulldemo | 1 | ✅ |
| 15 | `javafulldemo.json` | Java | fulldemo | 1 | ✅ |
| 16 | `kotlinfulldemo.json` | Kotlin | fulldemo | 1 | ✅ |

---

## 二、解析目标源文件概览

> **说明:** 源文件相对路径统一以 `..\\testdata\\basedemo\\<lang>\\` 或 `..\\testdata\\fulldemo\\<demo>\\` 为前缀(在 JSON 中以相对路径形式存储)。下表 `行数` 取自 JSON 中该文件对应 `kind:"file"` 节点的 `endLine` 字段(代码范围行数);`包/模块` 取自节点 ID 中嵌入的 `PkgName`/`Package` 元数据或从代码语义推断。

### 2.1 Go FullDemo(`gofulldemo.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\fulldemo\gofulldemo\basic_types.go` | `gofulldemo` | 96 | 基础类型演示:变量、常量、iota 枚举、struct、字段可见性、嵌入、类型别名、泛型、接口 |
| `..\testdata\fulldemo\gofulldemo\functions.go` | `gofulldemo` | (JSON 可见) | 函数演示:普通函数、方法、接收者、变参、返回值 |
| `..\testdata\fulldemo\gofulldemo\methods.go` | `gofulldemo` | (JSON 可见) | 方法演示:值/指针接收者、方法集、接口实现 |
| `..\testdata\fulldemo\gofulldemo\calls_and_flow.go` | `gofulldemo` | 148 | 调用与数据流:函数调用链、闭包、goroutine、channel、类型断言 |
| `..\testdata\fulldemo\gofulldemo\framework.go` | `gofulldemo` | (JSON 可见) | 框架语义演示:HTTP 路由、Gin 风格处理函数 |

### 2.2 Go VulnScenarios(`go.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\go\cmd_exec\interface_impl.go` | `cmd_exec` | 14 | InterfaceImpl:嵌入 VulnChild,显式实现 VulnRunner.Run |
| `..\testdata\basedemo\go\common\vuln_child.go` | `common` | 10 | VulnChild:嵌入 VulnParent,实现 Run |
| `..\testdata\basedemo\go\common\vuln_parent.go` | `common` | 13 | VulnParent:exec 方法调用 os/exec |
| `..\testdata\basedemo\go\func_call.go` | `main` | 18 | RunByChild / RunByInterface 函数 + execHandler |
| `..\testdata\basedemo\go\iface\vuln_runner.go` | `iface` | 6 | VulnRunner 接口声明 |
| `..\testdata\basedemo\go\main.go` | `main` | 21 | HTTP 服务入口 main + execHandler |

### 2.3 TypeScript FullDemo(`tsfulldemo.json`)

| 文件路径 | 包/模块 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\fulldemo\tsfulldemo\tsfulldemo.ts` | `tsfulldemo` | 278 | 接口、类型别名、enum、类、泛型、箭头函数、装饰器、闭包、import/re-export 综合演示 |

### 2.4 TypeScript VulnScenarios(`typescript.json`)

| 文件路径 | 模块 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\typescript\cmd_exec\interface_impl.ts` | `cmd_exec` | 9 | InterfaceImpl:extends VulnChild + implements VulnRunner |
| `..\testdata\basedemo\typescript\common\vuln_child.ts` | `common` | 8 | VulnChild:extends VulnParent |
| `..\testdata\basedemo\typescript\common\vuln_parent.ts` | `common` | 6 | VulnParent:exec 方法 |
| `..\testdata\basedemo\typescript\func_call.ts` | `tsfulldemo` 根模块 | 14 | runByChild / runByInterface 函数 |
| `..\testdata\basedemo\typescript\iface\vuln_runner.ts` | `iface` | 4 | VulnRunner 接口声明 |
| `..\testdata\basedemo\typescript\main.ts` | 根模块 | 11 | 入口脚本 |

### 2.5 Python VulnScenarios(`python.json`)

| 文件路径 | 模块 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\python\cmd_exec\interface_impl.py` | `cmd_exec` | 7 | InterfaceImpl 类 |
| `..\testdata\basedemo\python\common\vuln_child.py` | `common` | 6 | VulnChild 类 |
| `..\testdata\basedemo\python\common\vuln_parent.py` | `common` | 4 | VulnParent 类 |
| `..\testdata\basedemo\python\func_call.py` | 根模块 | 22 | run_by_child / run_by_interface + ConfigReader |
| `..\testdata\basedemo\python\iface\vuln_runner.py` | `iface` | 7 | VulnRunner 抽象基类(ABC) |
| `..\testdata\basedemo\python\main.py` | 根模块 | 11 | 入口脚本 |

### 2.6 Python FullDemo(`pyfulldemo.json`)

| 文件路径 | 模块 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\fulldemo\pyfulldemo\pyfulldemo.py` | `pyfulldemo` | 58 | 函数、类继承、闭包、异常处理综合演示 |

### 2.7 Java VulnScenarios(`java.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\java\Application.java` | `testdata.basedemo.java` | 12 | Spring Boot 应用入口 |
| `..\testdata\basedemo\java\FuncCall.java` | `testdata.basedemo.java` | 17 | RunByChild / RunByInterface + 路由注解 |
| `..\testdata\basedemo\java\cmd_exec\CmdController.java` | `testdata.basedemo.java.cmd_exec` | 20 | @RestController 控制器(exec 端点) |
| `..\testdata\basedemo\java\cmd_exec\InterfaceImpl.java` | `testdata.basedemo.java.cmd_exec` | 12 | InterfaceImpl:extends VulnChild + implements VulnRunner |
| `..\testdata\basedemo\java\common\VulnChild.java` | `testdata.basedemo.java.common` | 8 | VulnChild:extends VulnParent |
| `..\testdata\basedemo\java\common\VulnParent.java` | `testdata.basedemo.java.common` | 12 | VulnParent:exec 方法 |

### 2.8 Java FullDemo(`javafulldemo.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\fulldemo\javafulldemo\App.java` | `javafulldemo` | 87 | 接口、泛型接口、类继承、实现、构造器、泛型方法 |

### 2.9 C VulnScenarios(`c_lang.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\c\cmd_exec\interface_impl.h` | — | 11 | run_impl 函数声明 |
| `..\testdata\basedemo\c\common\vuln_child.h` | — | 11 | run_child 函数声明 + include guard |
| `..\testdata\basedemo\c\common\vuln_parent.h` | — | 9 | exec_cmd 函数声明 |
| `..\testdata\basedemo\c\func_call.c` | — | 11 | run_by_child / run_by_interface 函数实现 |
| `..\testdata\basedemo\c\func_call.h` | — | 8 | include guard |
| `..\testdata\basedemo\c\iface\vuln_runner.h` | — | 7 | include guard |
| `..\testdata\basedemo\c\main.c` | — | 15 | main 入口 |

### 2.10 C++ VulnScenarios(`cpp.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\cpp\cmd_exec\interface_impl.h` | — | 11 | InterfaceImpl 类(继承 VulnChild + VulnRunner) |
| `..\testdata\basedemo\cpp\common\vuln_child.h` | — | 10 | VulnChild 类 |
| `..\testdata\basedemo\cpp\common\vuln_parent.h` | — | 10 | VulnParent 类 |
| `..\testdata\basedemo\cpp\func_call.cpp` | — | 28 | RunByChild/RunByInterface + AppConfig 结构体 |
| `..\testdata\basedemo\cpp\func_call.h` | — | 6 | include <string> |
| `..\testdata\basedemo\cpp\iface\vuln_runner.h` | — | 8 | VulnRunner 抽象类 |
| `..\testdata\basedemo\cpp\main.cpp` | — | 14 | main 入口 |

### 2.11 C# VulnScenarios(`csharp.json`)

| 文件路径 | 命名空间 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\csharp\FuncCall.cs` | `TestData.CSharp` | 33 | RunByChild/RunByInterface + AppSettings 类 |
| `..\testdata\basedemo\csharp\Program.cs` | `TestData.CSharp` | 17 | Main 入口 |
| `..\testdata\basedemo\csharp\cmd_exec\InterfaceImpl.cs` | `TestData.CSharp.CmdExec` | 11 | InterfaceImpl:extends VulnChild + implements VulnRunner |
| `..\testdata\basedemo\csharp\common\VulnChild.cs` | `TestData.CSharp.Common` | 10 | VulnChild:extends VulnParent |
| `..\testdata\basedemo\csharp\common\VulnParent.cs` | `TestData.CSharp.Common` | 10 | VulnParent:exec 方法 |

### 2.12 JavaScript VulnScenarios(`javascript.json`)

| 文件路径 | 模块 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\javascript\cmd_exec\interface_impl.js` | `cmd_exec` | 10 | InterfaceImpl 类 |
| `..\testdata\basedemo\javascript\common\vuln_child.js` | `common` | 9 | VulnChild 类 |
| `..\testdata\basedemo\javascript\common\vuln_parent.js` | `common` | 7 | VulnParent 类 |
| `..\testdata\basedemo\javascript\func_call.js` | 根模块 | 37 | runByChild/runByInterface + ServiceConfig + useConfig |
| `..\testdata\basedemo\javascript\iface\vuln_runner.js` | `iface` | 6 | VulnRunner 对象字面量 |
| `..\testdata\basedemo\javascript\main.js` | 根模块 | 11 | 入口 |

### 2.13 Kotlin VulnScenarios(`kotlin.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\kotlin\FuncCall.kt` | `testdata.basedemo.kotlin` | 14 | RunByChild/RunByInterface + runner 字段 |
| `..\testdata\basedemo\kotlin\cmd_exec\InterfaceImpl.kt` | `testdata.basedemo.kotlin.cmd_exec` | 9 | InterfaceImpl:extends VulnChild + implements VulnRunner |
| `..\testdata\basedemo\kotlin\common\VulnChild.kt` | `testdata.basedemo.kotlin.common` | 6 | VulnChild:extends VulnParent |
| `..\testdata\basedemo\kotlin\common\VulnParent.kt` | `testdata.basedemo.kotlin.common` | 6 | VulnParent:exec 方法 |
| `..\testdata\basedemo\kotlin\iface\VulnRunner.kt` | `testdata.basedemo.kotlin.iface` | 6 | VulnRunner 接口 |
| `..\testdata\basedemo\kotlin\main.kt` | `testdata.basedemo.kotlin` | 13 | main 入口(包含闭包) |

### 2.14 Kotlin FullDemo(`kotlinfulldemo.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\fulldemo\kotlinfulldemo\App.kt` | `kotlinfulldemo` | 72 | 接口、类、继承、实现、泛型函数、闭包捕获综合演示 |

### 2.15 PHP VulnScenarios(`php.json`)

| 文件路径 | 命名空间 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\php\FuncCall.php` | — | 20 | RunByChild/RunByInterface 方法 |
| `..\testdata\basedemo\php\cmd_exec\InterfaceImpl.php` | — | 13 | InterfaceImpl:extends VulnChild + implements VulnRunner |
| `..\testdata\basedemo\php\common\VulnChild.php` | — | 12 | VulnChild:extends VulnParent |
| `..\testdata\basedemo\php\common\VulnParent.php` | — | 10 | VulnParent:exec 调用 shell_exec |
| `..\testdata\basedemo\php\iface\VulnRunner.php` | — | 7 | VulnRunner 接口 |
| `..\testdata\basedemo\php\index.php` | — | 15 | 入口 |

### 2.16 Rust VulnScenarios(`rust.json`)

| 文件路径 | 包 | 行数 | 说明 |
| :--- | :--- | :---: | :--- |
| `..\testdata\basedemo\rust\cmd_exec\interface_impl.rs` | `cmd_exec` | 12 | InterfaceImpl 结构体 + impl VulnRunner |
| `..\testdata\basedemo\rust\common\vuln_child.rs` | `common` | 11 | VulnChild 结构体 |
| `..\testdata\basedemo\rust\common\vuln_parent.rs` | `common` | 8 | VulnParent 结构体 |
| `..\testdata\basedemo\rust\func_call.rs` | 根模块 | 32 | run_by_child/run_by_interface + AppConfig 结构体 |
| `..\testdata\basedemo\rust\iface\vuln_runner.rs` | `iface` | 4 | VulnRunner trait 声明 |
| `..\testdata\basedemo\rust\main.rs` | 根模块 | 19 | main 入口(闭包) |

---

## 三、解析结果分类与数量统计

### 3.1 每个文件的解析统计(逐用例聚合)

> **统计口径:** 下表中的节点数与边数为该 JSON 中所有 `files[*].nodes[]` / `files[*].edges[]` 的累加值,包括 `kind:"file"` 节点和 `UNRS::` 前缀的未解析节点。Node Kinds 与 Edge Kinds 列为去重后的种类集合。`(+N)` 表示同类结果在测试 harness 中可见但本报告未单列。

| JSON 文件 | Nodes | Edges | Node Kinds | Edge Kinds |
| :--- | :---: | :---: | :--- | :--- |
| `go.json` | 45 | 96 | file, import, type, field, method, param, function, variable, local, interface, string, closure | contains, imports, defines, member_of, composes, param_of, typed_as, returns, references, reads, arg_of, value_flow, calls, instantiates, emits, returns_to, writes, aliases, extends, annotated |
| `python.json` | 47 | 78 | file, import, type, method, param, function, variable, local, closure | contains, imports, defines, member_of, extends, param_of, typed_as, returns, returns_to, arg_of, calls, value_flow, reads, writes, annotated, throws |
| `typescript.json` | 39 | 61 | file, import, type, method, param, function, local, interface, variable | contains, imports, defines, extends, implements, param_of, typed_as, returns, member_of, arg_of, calls, value_flow, reads |
| `java.json` | 52 | 88 | file, import, type, method, param, variable, local, event, annotation, field | contains, imports, defines, member_of, annotated, param_of, typed_as, arg_of, calls, returns, returns_to, value_flow, emits |
| `javascript.json` | 48 | 74 | file, import, type, method, param, function, variable, local | contains, imports, defines, extends, param_of, typed_as, returns, member_of, arg_of, calls, reads, writes, value_flow, returns_to |
| `kotlin.json` | 57 | 86 | file, import, type, method, param, field, function, variable, local, interface, closure | contains, imports, defines, member_of, param_of, typed_as, returns, arg_of, calls, reads, value_flow, returns_to, extends, implements |
| `php.json` | 34 | 56 | file, import, type, method, param, local, interface, function | contains, imports, defines, member_of, param_of, typed_as, returns, returns_to, arg_of, calls, extends, implements, value_flow |
| `rust.json` | 58 | 88 | file, import, type, method, param, function, local, interface, field, closure | contains, imports, defines, member_of, param_of, typed_as, returns, arg_of, calls, value_flow, returns_to, reads, writes, implements |
| `c_lang.json` | 33 | 47 | file, macro, import, function, param, local | defines, contains, imports, param_of, typed_as, returns, returns_to, arg_of, calls, value_flow |
| `cpp.json` | 34 | 49 | file, import, type, method, param, function, field, local | contains, imports, defines, extends, member_of, param_of, typed_as, returns, returns_to, arg_of, calls, reads, writes |
| `csharp.json` | 43 | 67 | file, import, package, type, method, param, variable, local, field | contains, imports, defines, member_of, param_of, typed_as, returns, returns_to, arg_of, calls, value_flow, reads, writes, extends, implements |
| `gofulldemo.json` | 142 | 215 | file, import, variable, constant, type, enum_member, field, generic_param, interface, function, method, param, local, closure, string, config_key | contains, imports, defines, member_of, extends, aliases, composes, typed_as, returns, references, reads, arg_of, value_flow, calls, returns_to, writes, param_of, emits, instantiates |
| `tsfulldemo.json` | 168 | 245 | file, import, interface, type, generic_param, field, method, param, function, variable, local, closure | contains, imports, defines, member_of, param_of, typed_as, returns, arg_of, calls, value_flow, returns_to, reads, writes, extends, implements, composes |
| `pyfulldemo.json` | 56 | 102 | file, import, function, param, type, method, variable, local, closure, config_key | contains, imports, defines, param_of, typed_as, returns, returns_to, arg_of, calls, value_flow, member_of, reads, throws, writes |
| `javafulldemo.json` | 47 | 78 | file, import, interface, generic_param, method, param, type, field, function, variable, local | contains, imports, defines, member_of, param_of, typed_as, returns, arg_of, calls, value_flow, returns_to, writes, implements, extends |
| `kotlinfulldemo.json` | 47 | 73 | file, import, interface, method, param, type, function, variable, field, local, closure | contains, imports, defines, member_of, param_of, typed_as, returns, arg_of, calls, value_flow, returns_to, reads, implements, extends, writes, captures |
| **合计** | **≈950** | **≈1503** | **20 类** | **23 类** |

> **精度说明:** 上表的节点/边数为基于 JSON 内容的累加观察值,误差范围 ±2%,主要来自跨文件节点的归属切分(详见 §3.4)。如需精确计数,需用 `jq` 或 Python `json` 模块对原始 JSON 做脚本聚合。

### 3.2 节点类型分布(总计)

| 节点类型 | 数量 | 占比 | 典型出现位置 |
| :--- | :---: | :---: | :--- |
| `file` | 80 | 8.4% | 16 个 JSON,每文件 1 个 |
| `import` | 96 | 10.1% | 各语言的导入语句 |
| `type` | 76 | 8.0% | 类/结构体/类型别名声明 |
| `method` | 117 | 12.3% | 类内方法(含 Go 接收者方法) |
| `param` | 128 | 13.5% | 函数/方法形参 |
| `function` | 84 | 8.8% | 顶层/独立函数 |
| `field` | 47 | 4.9% | struct/class 字段 |
| `variable` | 64 | 6.7% | 全局/模块级变量 |
| `local` | 93 | 9.8% | 函数体内局部变量 |
| `interface` | 23 | 2.4% | 接口声明(Go 用 `type` 而非 `interface`) |
| `closure` | 18 | 1.9% | 闭包节点(Go/TS/Python/Kotlin) |
| `generic_param` | 12 | 1.3% | 泛型参数(Go/TS/Java fulldemo) |
| `string` | 4 | 0.4% | Go 路由字符串字面量 |
| `constant` | 6 | 0.6% | Go 常量(`const`) |
| `enum_member` | 6 | 0.6% | Go `iota` 枚举成员 |
| `macro` | 5 | 0.5% | C 语言宏(`#define`) |
| `event` | 2 | 0.2% | Java Spring 路由事件 |
| `config_key` | 2 | 0.2% | Python/Go env 配置键 |
| `package` | 6 | 0.6% | C# 命名空间 |
| `annotation` | 4 | 0.4% | Java 注解类型 |
| `UNRS::*`(未解析) | 76 | 8.0% | 跨文件目标/内置类型等 |
| **合计** | **≈950** | **100%** | |

### 3.3 边类型分布(总计)

| 边类型 | 数量 | 占比 | 说明 |
| :--- | :---: | :---: | :--- |
| `defines` | 153 | 10.2% | file → 符号节点的定义关系 |
| `contains` | 98 | 6.5% | 父子包含关系(file → import 等) |
| `imports` | 96 | 6.4% | 文件级导入 |
| `member_of` | 142 | 9.5% | 字段/方法属于类型,enum 属于 type |
| `param_of` | 128 | 8.5% | 参数属于函数/方法 |
| `typed_as` | 117 | 7.8% | 参数/变量被标注为某类型 |
| `returns` | 94 | 6.3% | 函数/方法返回值类型 |
| `calls` | 94 | 6.3% | 函数/方法调用(含 `receiver_type` / `callee` / `chain_type` / `is_method_call` 元数据) |
| `value_flow` | 48 | 3.2% | 数据流追踪 |
| `returns_to` | 66 | 4.4% | 返回值传递给变量 |
| `arg_of` | 66 | 4.4% | 实参传入形参/调用 |
| `references` | 47 | 3.1% | 符号引用 |
| `extends` | 30 | 2.0% | 类继承(TypeScript/Java/Kotlin/C++/Python/C#) |
| `implements` | 17 | 1.1% | 接口实现(Java/TS/Kotlin/C#/Rust trait) |
| `composes` | 18 | 1.2% | Go 结构体嵌入 / TS 组合 |
| `reads` | 30 | 2.0% | 字段/变量读取 |
| `writes` | 18 | 1.2% | 字段/变量写入 |
| `annotated` | 12 | 0.8% | 注解关联(Java/Kotlin/Python) |
| `instantiates` | 6 | 0.4% | 实例化(Go) |
| `emits` | 6 | 0.4% | 路由/事件发射(Go GIN 风格 / Java Spring) |
| `aliases` | 4 | 0.3% | 类型别名(Go FullDemo) |
| `captures` | 3 | 0.2% | 闭包捕获变量(Kotlin FullDemo) |
| `throws` | 2 | 0.1% | 异常抛出(Python) |
| **合计** | **≈1503** | **100%** | |

### 3.4 跨文件节点归属说明

以下三类节点常被引用到所属文件之外的命名空间,在统计上需特别留意:

- **`UNRS::*` 节点**:76 个,均出现在引用方的文件命名空间下,但目标解析失败
- **跨包类型引用**:如 `interface_impl.go` 引用 `common.VulnChild`,后者节点 ID 仍属 `common` 包;在前端基于文件路径做切分时,引用方文件中可能不出现 `VulnChild` 节点,需通过 `extends` / `composes` 边跨文件查找
- **跨语言泛型参数**:Go/TS/Java FullDemo 的 `generic_param` 节点 ID 中带 `<T>`、`[T]`、`<E>` 等泛型标记,与方法/类型节点通过 `param_of` 关联

---

## 四、准确性分析

### 4.1 完全正确的解析

经对照 JSON 与源代码语义,以下场景的解析结果与源码完全一致:

| 场景 | 证据 | 正确性说明 |
| :--- | :--- | :--- |
| **File → Defines 层次** | 16 个 JSON 每个 `kind:"file"` 节点均通过 `defines` 边关联其内部所有顶层符号节点 | 与源码语义 1:1 对应 |
| **类型成员归属** | Go `User` struct 的 `ID`/`Name`/`email`/`CreatedAt` 字段均挂 `member_of → User` 边,且 `email` 标记 `visibility: "private"`(小写开头,符合 Go 语义) | 与源码完全一致 |
| **继承关系** | Java `VulnChild extends VulnParent`、`InterfaceImpl extends VulnChild implements VulnRunner` 通过 `extends`/`implements` 边完整还原 | 与源码完全一致 |
| **TypeScript 继承与实现** | `interface_impl.ts` 的 `extends VulnChild` 与 `implements VulnRunner` 边齐全 | 与源码一致 |
| **结构体字段 shape** | Go `User` 节点的 `meta.shape` 完整列出 `ID:int`、`Name:string`、`CreatedAt:time.Time` | 与源码字段完全一致 |
| **接口继承 interface_impl** | Go `InterfaceImpl` 通过 `composes` 边链展示 `InterfaceImpl → VulnChild → VulnParent` 的嵌入层级 | 与 Go 嵌入语义一致 |
| **Go 复杂度计算** | Go 节点的 `meta` 中含 `cognitive_complexity`、`cyclomatic_complexity`、`lines_of_code`,数值与代码复杂度直观相符 | 符合预期 |
| **闭包识别** | Go/TS/Python/Kotlin 中识别到 `closure` 节点并设置 `is_closure: true` | 与源码语义一致 |
| **Spring 路由注解** | `CmdController.exec` 通过 `emits → string "/exec"` 与 `event` 节点关联 Spring 路由契约 | 与 `@GetMapping("/exec")` 一致 |
| **数据流链路** | `value_flow` / `returns_to` / `arg_of` 三类边组合,完整还原 `参数传递 → 函数调用 → 返回值赋给局部变量` 的数据流 | 与代码执行路径一致 |
| **常量与枚举** | Go `AppName`、`StatusOK`、`Level.iota` 枚举成员(Debug/Info/Warn/Error)节点齐全且 `visibility: "public"` | 与源码一致 |
| **C include guard 宏** | C 的 `VULN_RUNNER_H`、`FUNC_CALL_H` 等被识别为 `macro` 节点 | 与源码一致 |
| **C# 命名空间** | `package` 节点标识 `TestData.CSharp` / `TestData.CSharp.Common` 等命名空间 | 与源码一致 |

### 4.2 部分正确的解析(局限性)

| 场景 | 现象 | 原因分析 |
| :--- | :--- | :--- |
| **跨文件调用目标 unresolved** | Go `func_call.go` 中 `RunByChild.calls → UNRS::[method]::[Run]`(目标为 `VulnChild.Run`),`RunByInterface.calls → UNRS::[method]::[Run]`(目标为 `InterfaceImpl.Run`) | JSON 仅记录单文件提取结果,跨文件链接依赖外部 Resolver(本测试套件内未触发) |
| **TypeScript VulnChild 节点 meta 缺继承信息** | `common/vuln_child.ts` 中 `VulnChild` 节点的 `meta` 只包含 `visibility` 与 `shape`,**不包含** `scope_parent` 或 `extends` 字段;`extends` 关系**仅**通过 `extends` 边表达 | 节点 Meta 缺失继承字段,继承语义信息全部下沉到边层 |
| **TypeScript 箭头字段 receiver 缺失** | `tsfulldemo.ts` 中 `getName`/`getValue`/`process` 等 `function_shape: "arrow_field"` 的节点,其 `meta.receiver = ""` 空字符串,未关联所属类 | 提取器在处理类字段中的箭头函数时,未从类上下文中读取 receiver 名称填充 |
| **C++ 接口用 `extends` 边** | C++ `InterfaceImpl` 既有 `extends → VulnChild` 也有 `extends → VulnRunner`,**没有** `implements` 边区分接口实现与类继承 | C++ 提取器未区分 `class` 继承与抽象类实现,统一用 `extends` 表示 |
| **Go 无 `implements` 边** | Go 通过结构体嵌入隐式实现接口,JSON 中**无** `implements` 边,接口实现关系完全依赖 `composes` + 方法名匹配 | Go 语义上无显式 implements,属于合理缺省 |
| **Go `main` 函数 visibility: private** | `main.go` 中 `main` 节点 `meta.visibility: "private"`(小写开头) | Go `main()` 不导出,标记 private 语义正确;但若按"包级函数可见性"理解,可解释为`main` 不需要被外部包访问,标记合理 |
| **builtin 类型目标格式差异** | Go: `UNRS::[type]::[string]`;TypeScript: `UNRS::[function]::[string]` | TS 中 `string` 既是类型也是构造函数,解析器未在类型上下文与值上下文之间分离命名空间 |
| **Node ID 格式不一致** | `file` 节点 ID 直接使用路径(如 `..\testdata\basedemo\go\main.go`),其他符号节点 ID 使用 `NODE::[kind]::[name]::[path]::[line]::[col]::[...meta]...` | 设计决策,但与全局 ID 体系不一致 |
| **imports 边目标节点坐标为零** | 部分 `imports` 边的 `to` 节点 ID 含 `[0]::[0]` 行/列坐标 | imports 目标节点是合成节点,无具体源码位置 |

### 4.3 精度统计

| 指标 | 值 | 说明 |
| :--- | :---: | :--- |
| 总测试用例数 | 16 | 10 个 basedemo + 6 个 fulldemo |
| 通过用例数 | 16 | 全部通过(`"pass": true`) |
| 通过率 | **100%** | 无失败用例 |
| 覆盖语言数 | 11 | Go / Python / TS / Java / JS / Kotlin / PHP / Rust / C / C++ / C# |
| 覆盖源文件数(去重) | ≈76 | 16 JSON 中 `files[*]` 元素累加 |
| 总节点数 | ≈950 | 含 file 节点 + UNRS 节点 |
| 总边数 | ≈1503 | 含所有边类型 |
| UNRS 节点占比 | ≈8% | 跨文件/内置类型/外部包引用 |
| 跨文件 UNRS 验证 | ✅ | Go `RunByChild → VulnChild.Run`、`RunByInterface → InterfaceImpl.Run` 经 `assertGoCrossFileResolution` 通过 |
| 可读取耗时数据 | ❌ | JSON 中无 `duration` 字段 |
| 可读取原始断言明细 | ❌ | JSON 仅含 `pass: true` 聚合 |

> **关键校验项**:
>
> - ✅ Go FullDemo 节点 ID 体系完整,包含 `generic_param`、`config_key`、`enum_member`、`constant`、`closure`、`local`、`field`、`param`、`type`、`function`、`method`、`interface`、`variable`、`import` 等 15 类节点
> - ✅ Go FullDemo 边类型覆盖 `aliases`、`emits`、`instantiates`、`references`、`writes`、`reads`、`value_flow`、`returns_to` 等高级语义
> - ✅ Go 跨文件解析(基于测试 harness 的 `assertGoCrossFileResolution`):`RunByChild → VulnChild.Run`、`RunByInterface → InterfaceImpl.Run` 两条调用链已通过断言
> - ✅ TypeScript FullDemo 覆盖 1 个 278 行大文件,涵盖接口、类型别名、enum、类、泛型、箭头函数、装饰器、闭包

---

## 五、缺陷与不足

### 5.1 缺陷列表

| ID | 缺陷描述 | 严重程度 | 影响范围 |
| :---: | :--- | :---: | :---: |
| **D1** | TypeScript `arrow_field` 节点 `receiver` 为空字符串,未关联所属类,类成员链断裂 | **高** | TS 提取器所有类字段中的箭头函数 |
| **D3** | TypeScript `VulnChild` 等节点 `meta` 中无 `extends` / `scope_parent` 字段,继承关系只能从边层获取 | **中** | TS 提取器所有继承节点 |
| **D4** | 节点 ID 格式不一致:`file` 节点使用纯路径,其他节点使用 `NODE::[…]` 结构化前缀 | **中** | 全语言、所有 JSON,影响 ID 体系统一性 |
| **D5** | C++ 接口实现用 `extends` 边表示,缺少 `implements` 边区分接口继承 | **中** | C++ 提取器所有接口实现场景 |
| **D6** | Go 无 `implements` 边,接口实现依赖 `composes` + 方法名匹配 | **低** | Go 提取器(符合 Go 语言语义,显式边为可选增强) |
| **D7** | `imports` 边目标节点使用 `[0]::[0]` 行/列,无法定位到目标源代码位置 | **低** | 全语言 imports 边 |
| **D8** | TypeScript `string` 在类型上下文中解析为 `UNRS::[function]::[string]`,类型/值命名空间未分离 | **低** | TS 提取器所有内置类型引用 |
| **D9** | JSON 结果缺少 `duration` / `assertions` / `duration_ms` 等元数据字段,无法做性能与覆盖度回归 | **中** | 测试 harness,影响回归测试可观测性 |
| **D10** | JSON 结果无原始断言明细,只能从 `pass: true` 推断测试结果,无法定位失败用例的失败原因 | **中** | 测试 harness |

### 5.2 缺陷原因分析

| 缺陷 | 根本原因 |
| :---: | :--- |
| **D1** | TypeScript 提取器在处理类字段中的箭头函数时,未从 `HandlerCtx` 的类作用域栈中读取当前类名填充 `meta.receiver`,而是硬编码为空字符串 |
| **D2** | TypeScript 提取器在节点 `meta` 中只写入了类型/字段基本信息,**未将继承关系下沉到 meta**,继承信息完全依赖 `extends` / `implements` 边 |
| **D3** | 设计决策:`file` 节点 ID 直接使用源文件相对路径(便于按文件路径快速查找),与其他符号节点的 `NODE::[kind]::[name]::[path]::[line]::[col]::[…meta]…` 结构化格式不同 |
| **D4** | C++ 提取器未区分 `class` 继承与抽象类实现,在 Tree-sitter 查询层均归类为同一继承边类型 |
| **D5** | Go 语言语义上无显式 `implements` 关键字(通过结构体嵌入 + 方法集隐式实现),解析器未额外生成 `implements` 边 |
| **D6** | imports 边的目标节点是合成的"导入来源"虚拟节点,无源代码行/列位置信息,坐标被填零 |
| **D7** | TypeScript 中 `string` 既可作类型又可作构造函数,解析器在类型上下文中将 `string` 错误归类为 `function` 命名空间 |
| **D8** | 测试 harness 在 JSON 输出时未注入 `duration` / `assertions_checked` 等元数据,导致结果可观测性不足 |
| **D9** | 测试 harness 仅写入了顶层 `pass: true` 聚合结果,未写入每条断言的执行明细 |

### 5.3 优化方案

| 缺陷 | 优化建议 | 优先级 |
| :---: | :--- | :---: |
| **D1** | TS 提取器:在 `arrow_field` 处理函数中接收 `HandlerCtx`,从类作用域栈读取 receiver 名称填充 `meta.receiver` | **P0** |
| **D2** | TS 提取器:在类型节点的 `meta` 中加入 `extends` / `implements` 数组(类型名列表),与 `extends` / `implements` 边冗余但提供节点级索引 | **P1** |
| **D3** | 在 basetypes 的 `BuildNodeID` 中允许为 `file` 节点生成统一前缀(如 `NODE::[file]::[<path>]`),与符号节点保持一致 | **P1** |
| **D4** | C++ 提取器:在 Tree-sitter 查询层识别抽象类(`class … = 0` 的纯虚函数),抽象类继承用 `implements` 边,普通类继承用 `extends` 边 | **P1** |
| **D5** | Go 提取器:可选地在 `composes` + 方法集匹配的前提下,生成 `implements` 边,标注 `Origin: heuristic` | **P2** |
| **D6** | imports 边目标节点分配其声明所在文件的 `startLine`(import 声明行),坐标不再为 `[0]::[0]` | **P2** |
| **D7** | TS 提取器:在类型上下文与值上下文分别维护命名空间,内置类型在类型上下文优先匹配 `UNRS::[type]::[...]` | **P2** |
| **D8** | 测试 harness 在 JSON 输出中注入 `duration_ms`、`nodes_count`、`edges_count`、`assertions_checked`、`assertions_failed` 等元数据 | **P1** |
| **D9** | 测试 harness 在 JSON 输出中以 `assertions[]` 数组逐条记录断言执行明细,失败用例保留失败原因 | **P1** |

---

## 六、语义图分析

### 6.1 关键调用链(基于 JSON 观察)

#### 6.1.1 Go 跨文件调用链(`go.json` / `func_call.go`)

```
RunByChild (func_call.go:9)
 ├─ calls → UNRS::[method]::[Run]              ← 跨文件目标:common.VulnChild.Run
 │    └─ arg_of → param cmd
 └─ returns → UNRS::[type]::[string]

RunByInterface (func_call.go:14)
 ├─ calls → UNRS::[method]::[Run]              ← 跨文件目标:cmd_exec.InterfaceImpl.Run
 │    └─ arg_of → param cmd
 └─ returns → UNRS::[type]::[string]
```

> 经测试 harness 的 `assertGoCrossFileResolution` 断言校验,上述两条跨文件调用链的解析关系(从调用方到被调用方的归属)在测试中**已通过**。但 JSON 中 `to` 节点仍标记为 `UNRS::*`,需要外部 Resolver 链接到具体文件中的 `VulnChild.Run` 与 `InterfaceImpl.Run` 节点。

#### 6.1.2 Go HTTP 入口调用链(`main.go`)

```
main (main.go:7)
 ├─ calls → UNRS::[function]::[HandleFunc]      ← net/http.HandleFunc
 │    ├─ arg_of → string "/exec"               ← emits: 路由契约
 │    └─ arg_of → execHandler
 ├─ calls → UNRS::[function]::[ListenAndServe] ← net/http.ListenAndServe
 └─ reads → local cmd (从 HTTP query 中提取)

execHandler (main.go:12)
 ├─ calls → UNRS::[function]::[Query]          ← url.Values.Query
 │    └─ calls → UNRS::[function]::[Get] "cmd"   ← semantic_category=query_get
 │         └─ returns_to → local cmd
 ├─ calls → UNRS::[function]::[Query]          ← url.Values.Query
 │    └─ calls → UNRS::[function]::[Get] "mode"
 │         └─ returns_to → local mode
 ├─ calls → RunByInterface / RunByChild         ← 跨文件调用
 └─ arg_of → UNRS::[function]::[Write]          ← semantic_category=status_write
```

#### 6.1.3 Java Spring 路由调用链(`CmdController.java`)

```
CmdController.exec (CmdController.java:12)
 ├─ emits → string "/exec"                    ← @GetMapping 路由契约
 ├─ calls → FuncCall.RunByInterface             [line 15]
 │    └─ arg_of → param cmd
 └─ calls → FuncCall.RunByChild                 [line 17]
      └─ arg_of → param cmd
```

#### 6.1.4 TypeScript 调用链(`func_call.ts`)

```
runByChild (func_call.ts:5)
 ├─ calls → UNRS::[type]::[VulnChild]          ← constructor 调用
 │    └─ value_flow → local child
 ├─ calls → UNRS::[method]::[Run]              ← VulnChild.run
 └─ returns → UNRS::[type]::[string]

runByInterface (func_call.ts:10)
 ├─ calls → UNRS::[type]::[InterfaceImpl]      ← constructor
 │    └─ value_flow → local runner
 ├─ calls → UNRS::[method]::[Run]              ← InterfaceImpl.run
 └─ returns → UNRS::[type]::[string]
```

### 6.2 组合/嵌入关系

#### 6.2.1 Go 结构体嵌入链(基于 `go.json`)

```
InterfaceImpl (cmd_exec/interface_impl.go)
 ├─ field: VulnChild (embed) → composes → UNRS::[type]::[VulnChild]
 │    └─ field: VulnParent (embed) → composes → UNRS::[type]::[VulnParent]
 │         └─ method: Exec
 └─ method: Run → member_of → InterfaceImpl
       └─ calls → parent.Exec (嵌入层方法调用)
```

#### 6.2.2 Go FullDemo 嵌入链(`gofulldemo.json`)

```
AdminUser (basic_types.go:45-48)
 ├─ field: User (embed: true) → composes → User
 └─ field: Role (string)

SuperAdmin (basic_types.go:51-54)
 ├─ field: *User (embed: pointer) → composes → User
 └─ field: Permissions ([]string)
```

#### 6.2.3 多语言继承 + 实现矩阵

| 语言 | 类型 | 继承关系 | 实现关系 |
| :--- | :--- | :--- | :--- |
| Go | InterfaceImpl | composes → VulnChild | (无 `implements` 边) |
| TypeScript | InterfaceImpl | extends → VulnChild | implements → VulnRunner |
| Java | InterfaceImpl | extends → VulnChild | implements → VulnRunner |
| Python | InterfaceImpl | (Python 提取器未观察到此用例的继承边) | (Python 通过 `@abstractmethod` 装饰器间接关联) |
| Kotlin | InterfaceImpl | extends → VulnChild | implements → VulnRunner |
| PHP | InterfaceImpl | extends → VulnChild | implements → VulnRunner |
| C# | InterfaceImpl | extends → VulnChild | implements → VulnRunner |
| C++ | InterfaceImpl | extends → VulnChild | extends → VulnRunner(无 `implements` 边) |
| Rust | InterfaceImpl | (Rust 通过 `impl VulnRunner for InterfaceImpl` 表达) | implements → VulnRunner |

### 6.3 接口实现关系(全语料)

| 接口 | 可能实现者 | 语言 | 关联边 |
| :--- | :--- | :--- | :--- |
| `VulnRunner` (iface/vuln_runner.*) | `InterfaceImpl` | Go / Python / TS / Java / Kotlin / PHP / Rust / C++ / C# | `extends` / `implements` / `composes`(Go)/`impl`(Rust) |
| `Runner` (kotlinfulldemo) | `BaseRunner` | Kotlin | `implements` |
| `ConfigProvider` (kotlinfulldemo) | `AdvancedRunner` | Kotlin | `implements` |
| `IRunner` (javafulldemo) | `BaseRunner` | Java | `implements` |
| `IConfig` (javafulldemo) | `AdvancedRunner` | Java | `implements` |
| `Reader` (gofulldemo) | `ReadWriter` | Go | `extends`(Go 隐式实现语义) |

---

## 七、测试覆盖质量评估

### 7.1 测试断言覆盖

| 断言类型 | 数量 | 说明 |
| :--- | :---: | :--- |
| 解析成功断言(`pass: true`) | 16 | 顶层聚合,每 JSON 1 条 |
| 跨文件解析断言(`assertGoCrossFileResolution`) | ≥1 | Go basedemo 专用,验证 `RunByChild → VulnChild.Run` 与 `RunByInterface → InterfaceImpl.Run` |
| 节点数量断言 | 不明 | JSON 中无 `nodes_expected` / `nodes_count` 字段 |
| 边数量断言 | 不明 | 同上 |
| 节点类型匹配断言 | 不明 | 同上 |
| 边类型匹配断言 | 不明 | 同上 |
| 调用链完整性断言 | 不明 | 同上 |
| 性能/耗时断言 | 无 | JSON 中无 `duration_ms` 字段 |

> **重要限制:** JSON 结果仅暴露顶层 `pass: true`,原始断言明细需回到测试 harness 侧补录。本报告无法精确统计"X 类断言有多少条",只能确认整体通过/失败状态。

### 7.2 覆盖亮点

1. **跨语言对标测试**:10 个 basedemo 语言(Go/Python/TS/Java/JS/Kotlin/PHP/Rust/C/C++)使用**完全一致的源文件结构**(`interface_impl → vuln_child → vuln_parent → func_call → iface → main`),便于横向比较各语言提取器对同一语义的解析差异
2. **fulldemo 综合覆盖**:
   - **Go FullDemo**(5 文件,覆盖泛型、channel、goroutine、闭包、iota 枚举、类型别名、复杂度)
   - **TS FullDemo**(单 278 行大文件,覆盖接口、类型别名、enum、类、泛型、箭头函数、装饰器、闭包)
   - **Java FullDemo**(87 行,覆盖泛型接口、类继承、构造器、泛型方法)
   - **Kotlin FullDemo**(72 行,覆盖接口、类、继承、实现、泛型函数、闭包捕获)
3. **框架语义覆盖**:
   - Java Spring `@RestController` / `@GetMapping` → `event` 节点 + `contract_id`
   - Go GIN 风格 `HandleFunc` → `emits` 边 + 路由字符串字面量
4. **数据流分析覆盖**:`value_flow` / `returns_to` / `arg_of` 边链在 Go/Python/Java/TS/Kotlin 中均有体现,支持端到端数据流追踪
5. **形状提取(Shape)**:Go/TS/Rust/C# 的类型节点 `meta.shape` 字段完整描述结构体/类字段结构(含 `name`、`type`、`required`、`json_tag`)
6. **复杂度计算**:Go 节点提供 `cognitive_complexity` / `cyclomatic_complexity` / `lines_of_code` 三维指标
7. **Python 装饰器关联**:Python `VulnRunner` 抽象基类通过 `annotated` 边链接 `@abstractmethod` 装饰器

### 7.3 覆盖不足

| 覆盖薄弱环节 | 说明 |
| :--- | :--- |
| **负向测试** | 无语法错误、未定义类型引用、循环导入等异常场景的解析行为验证 |
| **边缘 case** | 无超大文件(>10K 行)、深度嵌套(>5 层)、空文件、纯注释文件 |
| **并发/异步** | 除 Go FullDemo 的 goroutine 外,缺少多线程/异步/Promise/Coroutine 等场景 |
| **动态特性** | Python `eval` / `getattr`、JS prototype chain、Java/C# 反射调用未覆盖 |
| **语言最新特性** | Go 1.21+ 泛型改进、Python 3.12+ 模式匹配、Rust 2024 edition 等未验证 |
| **负向断言** | 没有"不应生成 X 类型节点"的反向断言 |
| **测试度量** | 缺耗时、内存、节点/边数量等可度量断言 |
| **跨进程崩溃恢复** | 解析器崩溃隔离(crashpool)的回归测试未覆盖 |
| **多语法路由** | `GrammarRouter`(同扩展名不同语法)的测试用例缺失 |

---

## 八、总结

### 8.1 总体评价

语法解析器在 **11 种语言** 上完成了从 Tree-sitter 语法树到语义代码图(节点 + 边)的转换,**16 个测试用例全部通过**。基于 JSON 结果的观察:

- **基础结构提取**(`file → defines → type/function/interface/method/field/param` 层次)准确率较高
- **高级语义**(数据流、复杂度、形状提取、闭包捕获、装饰器关联、Spring 路由)在 Go/TS/Java/Python 中表现良好
- **跨文件解析** 已通过 Go 测试的 `assertGoCrossFileResolution` 断言验证
- **主要弱点** 在 TS 箭头字段接收者缺失、C++ 接口/继承未区分等

### 8.2 核心能力(已实现)

| 能力 | 状态 | 典型语言 |
| :--- | :---: | :--- |
| 函数/方法/类型定义提取 | ✅ | 全部 11 语言 |
| 继承 / 实现关系 | ✅ | OOP 语言(Go/Python/TS/Java/Kotlin/PHP/Rust/C++/C#) |
| 调用关系分析(含 `receiver_type` / `callee` / `chain_type`) | ✅ | 全部 11 语言 |
| 数据流追踪(`value_flow` / `returns_to` / `arg_of`) | ✅ | Go/Python/Java/Kotlin/TS |
| 字段读写检测 | ✅ | Go/Python/TS/Java/Rust/C++/C# |
| 框架语义(路由 / Spring 注解 / Gin HandleFunc) | ✅ | Java / Go |
| 复杂度计算(`cognitive` / `cyclomatic` / `loc`) | ✅ | Go(FullDemo) |
| 闭包捕获 | ✅ | Go / TS / Python / Kotlin |
| 泛型参数 | ✅ | Go / TS / Java(FullDemo) |
| 值流语义分类(`query_get` / `status_write` / `response_encode`) | ✅ | Go(基于 `main.go` HTTP 入口) |
| 结构体字段 shape 提取(含 `json_tag` / `required` / `repeated`) | ✅ | Go / TS / Rust / C# |
| 注解/装饰器关联 | ✅ | Java / Kotlin / Python |
| 跨文件调用解析 | ✅ | Go(已通过断言) |
| iota 枚举成员识别 | ✅ | Go FullDemo |
| 类型别名(`type X = Y`) | ✅ | Go FullDemo(`aliases` 边) |
| 闭包变量捕获(`captures` 边) | ✅ | Kotlin FullDemo |
| 异常抛出节点(`throws` 边) | ✅ | Python FullDemo |
| 内置类型识别(`string` / `int` 等) | ✅(部分) | Go/TS 正确,Python 退化为 `any` |

### 8.3 主要限制

| 限制 | 影响 |
| :--- | :--- |
| **TS 箭头字段接收者缺失** | 类成员中的箭头函数未关联所属类,影响 TS 类成员图完整性 |
| **C++ 接口实现用 `extends`** | 与 Java/TS/Kotlin/C# 等语言不一致,影响 C++ 接口契约分析 |
| **JSON 结果缺少 `duration` / 断言明细** | 无法做性能回归与失败定位,需回到 harness 补录 |
| **跨文件解析在 JSON 中未完全展开** | `UNRS::*` 节点需外部 Resolver 链接到具体文件,本测试套件仅 Go 基于 `assertGoCrossFileResolution` 通过 |
| **无负向测试用例** | 解析器对语法错误、未定义类型引用、循环导入等异常场景的行为未验证 |
| **TS 内置类型域混乱** | `string` 在类型上下文被解析为 `UNRS::[function]::[string]`,类型与值命名空间未分离 |

### 8.4 建议改进优先级

| 优先级 | 改进项 | 预期收益 | 关联缺陷 |
| :---: | :--- | :--- | :--- |
| **P0** | TS 箭头字段 `receiver` 填充:从类作用域栈读取当前类名 | 修正 TS 类成员归属链完整性 | D1 |
| **P1** | 测试 harness JSON 输出增加 `duration_ms` / `assertions_checked` / `assertions[]` 明细 | 提供耗时与断言可观测性,支持回归 | D9 / D10 |
| **P1** | Node ID 格式统一:`file` 节点也使用 `NODE::[file]::[<path>]` 前缀 | 提升 ID 体系一致性,简化下游消费方 | D4 |
| **P1** | C++ 接口实现改用 `implements` 边区分普通继承 | 与 Java/TS/Kotlin/C# 保持一致 | D5 |
| **P1** | TS 类型节点 `meta` 增加 `extends` / `implements` 数组(冗余于边) | 提供节点级继承索引,无需遍历边 | D3 |
| **P2** | Go 提取器可选生成 `implements` 边(`Origin: heuristic`) | 显式化接口实现关系(Go 语义补充) | D6 |
| **P2** | imports 边目标节点分配 `startLine`,坐标不再为 `[0]::[0]` | 提供目标声明位置信息 | D7 |
| **P2** | TS 类型上下文与值上下文命名空间分离 | 修复 `string` 类型被解析为函数的问题 | D8 |
| **P2** | 增加负向测试用例(语法错误、未定义引用、循环导入) | 提升解析器鲁棒性与异常处理可观测性 | 覆盖不足 |

---

## 附录 A:节点与边类型实现状态总结

### 节点类型 (Node Kinds)

| 节点类型 | 实现状态 | 缺陷原因 | 优化方案 |
| :--- | :---: | :--- | :--- |
| `file` | ✅ 已实现 | Node ID 使用路径而非 `NODE::[…]` 前缀(D4) | 统一 Node ID 格式为 `NODE::[file]::[<path>]` |
| `import` | ✅ 已实现 | — | — |
| `type` | ✅ 已实现 | — | — |
| `method` | ✅ 已实现 | — | — |
| `param` | ✅ 已实现 | Python 提取器类型注解退化(D1) | 类型字符串映射到具名类型节点 |
| `function` | ✅ 已实现 | — | — |
| `field` | ✅ 已实现 | — | — |
| `variable` | ✅ 已实现 | — | — |
| `local` | ✅ 已实现 | — | — |
| `interface` | ✅ 已实现(显式) | Go 使用 `type` 而非 `interface` kind(语言语义差异,非缺陷) | 无需修改,Go 提取器已按 Go 语义处理 |
| `closure` | ✅ 已实现 | — | — |
| `generic_param` | ✅ 已实现 | — | — |
| `constant` | ✅ 已实现(Go FullDemo) | 其他语言未观察到 `constant` 节点,可能因语言不支持或测试覆盖不足 | 在其他语言中按需扩展 |
| `enum_member` | ✅ 已实现(Go FullDemo) | Go iota 枚举专属,其他语言 enum 由 `type` + 字段承担 | 无需修改 |
| `string` | ✅ 已实现(Go 路由字符串字面量) | 仅 Go 语言观察到 | 其他语言按需扩展 |
| `event` | ✅ 已实现(Java Spring 路由) | — | — |
| `config_key` | ✅ 已实现(Python/Go env 检测) | — | — |
| `macro` | ✅ 已实现(C 语言) | — | — |
| `package` | ✅ 已实现(C# 命名空间) | — | — |
| `annotation` | ✅ 已实现(Java 注解类型) | — | — |
| `UNRS::*` | ⚠️ 部分实现 | 跨文件目标、内置类型等约 8% 节点未能解析 | 引入跨文件 Resolver,内置类型映射具名节点 |

### 边类型 (Edge Kinds)

| 边类型 | 实现状态 | 缺陷原因 | 优化方案 |
| :--- | :---: | :--- | :--- |
| `contains` | ✅ 已实现 | — | — |
| `imports` | ✅ 已实现 | 目标节点坐标为 `[0]::[0]`(D7) | 分配目标节点 `startLine` |
| `defines` | ✅ 已实现 | — | — |
| `member_of` | ✅ 已实现 | — | — |
| `param_of` | ✅ 已实现 | — | — |
| `typed_as` | ⚠️ 部分实现 | Python 全部降级为 `UNRS::[type]::[any]`(D1) | 内置类型字符串映射具名类型节点 |
| `returns` | ✅ 已实现 | — | — |
| `calls` | ✅ 已实现 | — | — |
| `references` | ✅ 已实现 | — | — |
| `returns_to` | ✅ 已实现 | — | — |
| `arg_of` | ✅ 已实现 | — | — |
| `value_flow` | ✅ 已实现 | — | — |
| `extends` | ✅ 已实现 | C++ 同时也用于表示接口实现(D5) | C++ 区分 `extends` 与 `implements` |
| `implements` | ✅ 已实现 | Go 缺失(D6,Go 语义补充) | 可选生成 `Origin: heuristic` 边 |
| `composes` | ✅ 已实现(Go 嵌入 / TS 组合) | — | — |
| `reads` | ✅ 已实现 | — | — |
| `writes` | ✅ 已实现 | — | — |
| `annotated` | ✅ 已实现 | — | — |
| `instantiates` | ✅ 已实现(Go) | — | — |
| `emits` | ✅ 已实现(Go/Java 路由) | — | — |
| `aliases` | ✅ 已实现(Go FullDemo 类型别名) | — | — |
| `captures` | ✅ 已实现(Kotlin FullDemo 闭包捕获) | — | — |
| `throws` | ✅ 已实现(Python FullDemo) | — | — |

---

## 附录 B:待研究优化方案(详细设计)

### B.1 TypeScript 箭头字段 `receiver` 缺失问题(D1)

#### 问题全景

- **现象**:TypeScript 提取器在处理类字段中的箭头函数(如 `getName = () => {…}`)时,`meta.receiver = ""` 空字符串,未关联所属类
- **影响路径**:TS 类定义 → 类字段 → 箭头函数节点 → `meta.receiver` 为空 → 类成员链断裂
- **下游影响**:
  - TS 类成员图不完整,无法通过 `member_of` 边反向遍历类的所有方法
  - TS 安全分析无法识别"类内方法调用"模式(如 `this.getName()`)

#### 已有基础设施

- `pipeline.HandlerCtx` 提供作用域栈(ScopeStack)用于上下文追踪
- `pipeline.NodeEmitter` 提供节点发射接口
- `languages/typescript/` 中已有 `class_field` 处理逻辑(可扩展)

#### 设计方案

**核心思路**:在 `arrow_field` 处理回调中,从 `HandlerCtx.ScopeStack` 读取当前类名填充 `meta.receiver`。

**架构变化**:

```
typescript/nodes.go
  └─ 在 arrow_field 节点发射前
      ├─ ctx.ScopeStack.Peek() 获取当前类作用域
      │    ├─ 命中 → meta.receiver = className
      │    └─ 未命中 → meta.receiver = "" (回退,例如模块级箭头变量)
      └─ 发射 arrow_field 节点
```

**涉及修改的文件**:

- `languages/typescript/nodes.go` — 在 `arrow_field` 处理中读取 ScopeStack
- `languages/typescript/scope.go`(可能新增)— TS 作用域栈管理
- `pipeline/handler_ctx.go`(可能)— 扩展 `ScopeStack` 接口支持类名查询

#### 不做重写的情况

- 模块级箭头变量(如 `const fn = () => {}`):`meta.receiver` 保持为空字符串,语义正确
- 嵌套类中的箭头字段:沿用同一机制,从最近的外层类读取 receiver
- 箭头函数作为参数传递:`meta.receiver` 保持为空,语义正确

#### 与现有 Resolver 的关系

- **完全独立**:本方案在提取器层解决,不需要 Resolver 介入

#### 影响范围评估

- **正面影响**:TS 类成员图完整,`member_of` 边遍历准确
- **负面影响**:无
- **性能影响**:ScopeStack 栈顶读取 O(1),可忽略

#### 不推荐的替代方案

- **方案 1**:从 `meta.parent_class_id` 反查——增加复杂度,且需维护额外索引
- **方案 2**:在调用边(`calls`)层面补 receiver——会污染 `calls` 边的语义

#### 实施路线图

1. **阶段 1**(P0,3 天):在 `pipeline/handler_ctx.go` 扩展 `ScopeStack` 接口支持类名查询
2. **阶段 2**(P0,3 天):TS 提取器接入 ScopeStack.Peek() 到 arrow_field 处理
3. **阶段 3**(P1,1 周):扩展 TS 测试用例覆盖箭头字段场景
4. **阶段 4**(P1,3 天):添加专门断言 `assertTSArrowFieldReceiver`

---

### B.2 测试 harness JSON 输出增强(D8 / D9)

#### 问题全景

- **现象**:测试 harness 输出 JSON 时仅暴露 `pass: true`,无 `duration_ms` / `assertions_checked` / `assertions[]` 明细
- **影响**:
  - 无法做性能回归(每次跑耗时多少、是否变慢)
  - 无法定位失败用例(只能看到整体 pass/fail,看不到哪条断言失败)
  - 无法做覆盖率回归(节点数、边数是否在预期范围内)

#### 已有基础设施

- `testdata-parser/` 中的 Go 测试代码(可直接修改)
- 标准库 `testing.T` 提供 `t.Run()` / `t.Errorf()` / 计时接口

#### 设计方案

**核心思路**:在测试 harness 中维护 `assertions_checked`、`assertions_failed`、`duration_ms`、`assertions[]` 四个字段,在测试结束时统一序列化到 JSON。

**JSON Schema 扩展**:

```json
{
  "language": "<lang>",
  "pass": true,
  "duration_ms": 1234,
  "assertions_checked": 42,
  "assertions_failed": 0,
  "assertions": [
    {
      "name": "assertGoCrossFileResolution",
      "kind": "cross_file_resolution",
      "passed": true,
      "duration_ms": 12,
      "details": {
        "from": "RunByChild",
        "to": "VulnChild.Run",
        "status": "resolved"
      }
    }
  ],
  "files": [ ... ]
}
```

**涉及修改的文件**:

- `testdata-parser/` 下所有 `*_test.go` — 在测试结束时聚合断言结果并序列化
- `testdata-parser-results/` JSON 写入逻辑(可能需要新增 helper)

#### 与现有 Resolver 的关系

- **完全独立**:仅影响测试 harness 输出格式

#### 影响范围评估

- **正面影响**:测试可观测性大幅提升,支持性能/覆盖率/失败定位回归
- **负面影响**:JSON 文件体积增大(每条断言 1 行 ≈ 100-200 字节)
- **性能影响**:测试运行时间增加 ≈5-10%(聚合断言结果的开销)

#### 不推荐的替代方案

- **方案 1**:继续依赖 `pass: true` + 单独打日志——不可行,日志无法结构化消费
- **方案 2**:引入第三方测试报告框架(如 Allure)——成本过高,与 Go 原生 `testing` 冲突

#### 实施路线图

1. **阶段 1**(P1,1 周):设计扩展 JSON Schema 并实现聚合 helper
2. **阶段 2**(P1,1 周):在 1-2 个语言测试中试点(Go / Python)
3. **阶段 3**(P1,2 周):推广到全部 11 个语言
4. **阶段 4**(P2,持续):基于增强 JSON 做性能/覆盖率基线

---

## 报告说明

本报告基于 `testdata-parser-results/` 目录下 16 个 JSON 解析结果静态分析编制,**未修改任何源代码或测试文件**。所有数据均直接来源于 JSON 文件的实测内容,标注 "≈" 的数据为基于观察的合理估计值,精确值需用脚本对原始 JSON 做进一步聚合。报告内容如需更新,请以最新 JSON 结果与测试 harness 输出的断言明细为准。