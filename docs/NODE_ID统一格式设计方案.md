# NODE ID 统一格式设计方案

> 更新日期：2026-07-03

---

## 一、设计目标

用**一种混合格式**（5 位置 + 命名可选字段）覆盖所有已解析节点和未解析边目标，消除当前 41 组短格式。

---

## 二、统一格式定义

### 2.1 结构

```
PREFIX::[K]::[N]::[F]::[L]::[C]  ( [Key:value] )*
```

| 段 | 标识 | 字段 | 类型 | 说明 |
|:--:|:-----|:-----|:-----|:-----|
| 0 | PREFIX | 前缀 | string | `NODE`（已解析）或 `UNRS`（未解析） |
| 1 | K | 节点类型 | string | `function`/`type`/`method`/`field`/`param`/`local`/`import`/`variable`/`constant`/`file`/`interface`/`enum`/`closure`/`generic`/`package`/`macro`/`table`/`config`/`flag`/`event`/`resource`/`image`/`topic`/`string`/`doc`/`license`/`release`/`team`/`fixture`/`migration`/`kustomize`/`artifact`/`agent`/`bridge`/`module` |
| 2 | N | 符号名 | string | 函数名、类名、字段名… |
| 3 | F | 文件路径 | string | 相对路径，UNRS 时为空 |
| 4 | L | 起始行号 | int | 1-based，UNRS 时为 0 |
| 5 | C | 起始列号 | int | 0-based，UNRS 时为 0 |
| 6+ | Key:value | 命名字段 | — | 按需出现，仅非空时输出 |

### 2.2 命名字段

命名字段仅在值非空时出现，格式为 `[全名:值]`：

| Key | 对应 ToNode 字段 | 类型 | 典型搭配的 K |
|:----|:-----------------|:-----|:-----------|
| `QualName` | QualName | string | function/type/method/field |
| `Package` | Package | string | function/type/method/import/module |
| `TypeName` | TypeName | string | method/field/generic/closure |
| `Method` | Method | string | method/param |
| `OwnerID` | OwnerID | string | param/local |
| `Service` | Service | string | method（GRPC 场景） |
| `ImportType` | ImportType | string | import |
| `ImportPath` | ImportPath | string | import |
| `Language` | Language/CodeLang | string | 跨语言调用 |
| `PkgName` | PkgName | string | 跨仓库解析 |
| `PosIndex` | PosIndex | int | param（参数位置） |
| `ScopeStart` | ScopeStart | int | local/closure（作用域行） |
| `ArgCount` | ArgCount | string | 函数/方法（参数数量范围：`N`、`N..M`、`N..*`） |
| `Alias` | Alias | string | import（别名） |

### 2.3 K 与旧短格式对照

| K 字段值 | 旧短格式 | K 字段值 | 旧短格式 |
|:---------|:--------|:--------|:--------|
| `function` | FUNC | `event` | EVENT |
| `type` | TYPE | `resource` | K8S |
| `method` | METH | `image` | IMAGE |
| `field` | FIELD | `topic` | TOPIC |
| `param` | PARAM | `string` | STR |
| `variable` | VARI | `doc` | DOC |
| `file` | FILE | `license` | LICENSE |
| `import` | IMPORT | `release` | RELEASE |
| `builtin` | BUILTIN | `team` | TEAM |
| `local` | LOCAL | `fixture` | FIXTURE |
| `generic` | TPARAM | `migration` | MIGRATION |
| `closure` | CLOSURE | `kustomize` | KUSTOMIZE |
| `table` | DB | `artifact` | ARTIFACT |
| `config` | CFG | `agent` | AGENT |
| `flag` | FLAG | `bridge` | BRIDGE |
| `module` | MODULE | — | — |

---

## 三、示例

### 3.1 已解析函数

```
NODE::[function]::[GetUser]::[main.go]::[12]::[5]::[QualName:main.GetUser]::[Package:main]::[Language:go]::[ArgCount:3]
```

### 3.2 已解析方法

```
NODE::[method]::[ServeHTTP]::[handler.go]::[42]::[0]::[QualName:http.Handler.ServeHTTP]::[Package:http]::[TypeName:Handler]::[Language:go]::[ArgCount:2]
```

### 3.3 已解析类型

```
NODE::[type]::[Server]::[main.go]::[8]::[0]::[QualName:main.Server]::[Package:main]::[Language:go]
```

### 3.4 已解析字段

```
NODE::[field]::[Name]::[user.go]::[6]::[0]::[QualName:User.Name]::[TypeName:User]
```

### 3.5 未解析函数调用（旧 CALL / FUNC）

```
UNRS::[function]::[fmt.Println]::[]::[0]::[0]::[Package:fmt]
```

### 3.6 未解析方法调用（旧 METH）

```
UNRS::[method]::[ping]::[]::[0]::[0]::[TypeName:User]::[ArgCount:1]
```

### 3.7 未解析 new 调用（旧 NEW）

```
UNRS::[type]::[Foo]::[]::[0]::[0]::[TypeName:Foo]::[ArgCount:2]
```

### 3.8 局部变量（旧 LOCAL）

```
UNRS::[local]::[y]::[]::[0]::[0]::[OwnerID:NODE::[function]::[Handler]::[foo.go]::[3]::[0]]::[ScopeStart:3]
```

### 3.9 参数节点（旧 PARAM）

```
UNRS::[param]::[x]::[]::[0]::[0]::[OwnerID:NODE::[function]::[Process]::[pkg.go]::[10]::[0]]::[PosIndex:0]
```

### 3.10 未解析导入（旧 IMPORT）

```
UNRS::[import]::[fmt]::[]::[0]::[0]::[ImportType:package]::[ImportPath:fmt]
```

### 3.11 GRPC 方法（旧 GRPC）

```
UNRS::[method]::[SayHello]::[]::[0]::[0]::[Package:helloworld]::[Method:SayHello]::[Service:Greeter]
```

### 3.12 数据库表（旧 DB）

```
UNRS::[table]::[users]::[]::[0]::[0]::[Package:postgresql]
```

### 3.13 闭包节点

```
NODE::[closure]::[closure@+42]::[handler.go]::[52]::[0]::[TypeName:ServeHTTP]::[ScopeStart:42]
```

### 3.14 数据流字面量（旧 LITERAL）

```
UNRS::[]::[42]::[]::[0]::[0]
```

### 3.15 this 字段引用（旧 THIS）

```
UNRS::[field]::[count]::[]::[0]::[0]::[TypeName:Counter]
```

---

## 四、解析算法

```go
func ParseUnifiedNodeID(id NodeString) ToNode {
    s := string(id)

    // 判断前缀
    isResolved := strings.HasPrefix(s, "NODE::")
    if !isResolved && !strings.HasPrefix(s, "UNRS::") {
        return withUnresolved(ToNode{ID: id})
    }

    body := s[strings.Index(s, "::")+2:]
    parts := splitBracketAware(body, 0)
    if len(parts) < 5 {
        return withUnresolved(ToNode{ID: id})
    }

    tn := ToNode{ID: id, IsResolved: isResolved}

    // 位置段 1-5
    tn.NodeKind  = NodeKind(extractBracketContent(parts[0]))
    tn.Name      = extractBracketContent(parts[1])
    tn.FilePath  = extractBracketContent(parts[2])
    tn.StartLine = intValOrZero(extractBracketContent(parts[3]))
    tn.StartCol  = intValOrZero(extractBracketContent(parts[4]))

    // 命名字段 (parts[5:])
    for i := 5; i < len(parts); i++ {
        content := extractBracketContent(parts[i])
        if content == "" { continue }
        idx := strings.IndexByte(content, ':')
        if idx < 0 { continue }
        key, val := content[:idx], content[idx+1:]

        switch key {
        case "QualName":   tn.QualName = val
        case "Package":    tn.Package = val
        case "TypeName":   tn.TypeName = val
        case "Method":     tn.Method = val
        case "OwnerID":    tn.OwnerID = val
        case "Service":    tn.Service = val
        case "ImportType": tn.ImportType = val
        case "ImportPath": tn.ImportPath = val
        case "Language":   tn.Language = val; tn.CodeLang = val
        case "PkgName": tn.PkgName = val
        case "PosIndex":   tn.PosIndex = atoi(val)
        case "ScopeStart": tn.ScopeStart = atoi(val)
        case "ArgCount":
            if r, err := basetypes.ParseArityRange(val); err == nil { tn.ArgCount = &r }
        case "Alias":      tn.Alias = val
        }
    }
    if isResolved { return tn }
    return withUnresolved(tn)
}
```

---

## 五、编码算法

```go
func (t ToNode) EncodeToNode() NodeString {
    var b strings.Builder
    if t.IsResolved { b.WriteString("NODE") } else { b.WriteString("UNRS") }

    fmt.Fprintf(&b, "::[%s]::[%s]::[%s]::[%d]::[%d]",
        string(t.NodeKind), t.Name,
        ifElse(t.FilePath, ""), t.StartLine, t.StartCol)

    if t.QualName   != "" { fmt.Fprintf(&b, "::[QualName:%s]", t.QualName) }
    if t.Package    != "" { fmt.Fprintf(&b, "::[Package:%s]", t.Package) }
    if t.TypeName   != "" { fmt.Fprintf(&b, "::[TypeName:%s]", t.TypeName) }
    if t.Method     != "" { fmt.Fprintf(&b, "::[Method:%s]", t.Method) }
    if t.OwnerID    != "" { fmt.Fprintf(&b, "::[OwnerID:%s]", t.OwnerID) }
    if t.Service    != "" { fmt.Fprintf(&b, "::[Service:%s]", t.Service) }
    if t.ImportType != "" { fmt.Fprintf(&b, "::[ImportType:%s]", t.ImportType) }
    if t.ImportPath != "" { fmt.Fprintf(&b, "::[ImportPath:%s]", t.ImportPath) }
    if t.Language   != "" { fmt.Fprintf(&b, "::[Language:%s]", t.Language) }
    if t.PkgName != "" { fmt.Fprintf(&b, "::[PkgName:%s]", t.PkgName) }
    if t.PosIndex > 0    { fmt.Fprintf(&b, "::[PosIndex:%d]", t.PosIndex) }
    if t.ScopeStart > 0  { fmt.Fprintf(&b, "::[ScopeStart:%d]", t.ScopeStart) }
    if t.ArgCount != nil  { fmt.Fprintf(&b, "::[ArgCount:%s]", t.ArgCount.String()) }
    if t.Alias      != "" { fmt.Fprintf(&b, "::[Alias:%s]", t.Alias) }

    return NodeString(b.String())
}
```

---

## 六、对比

| 维度 | 当前方案 | 统一方案 |
|:-----|:---------|:---------|
| 前缀 | NODE / 41 组短格式 | **NODE** / **UNRS**（2 种） |
| 格式分类 | K + FMT 双重标识 | **K 唯一**，FMT 通过 K 推导 |
| 解析分支 | 42 路 switch | **0 路分支** |
| 字段 | 每格式 1-6 个位置字段 | 5 位置 + 14 可选命名字段 |
| 可读性 | `CALL::[foo]` | `UNRS::[function]::[fmt.Println]::[]::[0]::[0]::[Package:fmt]` |
| 代码量 | ~800 行（5 文件 + 生成器） | **~70 行** |
| 新格式添加 | 改 5 个文件 | **0 改**（增 key 即用） |
