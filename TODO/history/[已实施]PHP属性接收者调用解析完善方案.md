# PHP 属性接收者调用解析完善方案

## 一、状态与范围

- 状态：待实施。
- 涉及模块：`parser`、`codeindex`。
- 测试 fixture：`vulndemo/simple/php`。
- 不涉及：`semantic`、数据库迁移、旧图谱格式兼容。

本方案解决 PHP Web 项目中通过类属性保存依赖后，成员方法调用无法准确定位的问题，重点覆盖构造器依赖注入、接口依赖、本地文件上传和 OSS 文件上传等常见框架开发模式。

## 二、问题现状

`codeindex/testdata-indexer/php_upload_inheritance_test.go` 对 `vulndemo/simple/php` 的当前分析结果为：

- 8 个 PHP 文件成功进入索引。
- 生成 89 个节点、184 条边，失败文件为 0。
- 类继承和接口实现关系能够正确查找。
- 父类方法 `validate`、`originalName`、`temporaryPath` 能够正确解析到 `AbstractFileUploader`。
- `$this->service->upload()` 被错误解析为 `UploadController.upload()`。
- `$this->client->putObject()` 只能生成 `*.putObject` 未解析调用。

全局检索未发现 Go 测试代码依赖 `vulndemo/simple/phpvulnweb`；新增测试应继续只引用 `vulndemo/simple/php`，避免改变原漏洞 Web fixture 的用途和测试行为。

## 三、根因分析

### 3.1 parser 缺少类属性类型环境

当前 `parser/languages/php/type_env.go` 主要收集：

- 有类型声明的方法参数，例如 `UploadService $service`。
- 由 `new` 表达式创建的局部变量，例如 `$service = new UploadService()`。

尚未形成“所属类 + 属性名 → 属性类型”的类级类型环境，因此无法从 `$this->service` 得到 `UploadService`。

### 3.2 成员访问表达式未参与接收者类型推导

当前 PHP 调用接收者类型推导主要识别：

- `new Service()`。
- `$service` 等局部变量。
- 括号表达式。

`$this->service` 在 AST 中属于 `member_access_expression`，当前不会根据属性声明推导类型，调用边因而缺少可靠的 `receiver_type`。

### 3.3 codeindex 在证据不足时发生错误回退

当调用边没有可靠属性类型时，resolver 可能根据当前方法、当前类或同名候选进行回退。对 `$this->service->upload()` 而言，这会把属性接收者错误压缩成 `$this`，最终产生指向 `UploadController.upload()` 的虚假调用边。

## 四、目标与非目标

### 4.1 目标

1. 支持 PHP 显式类型属性、构造器属性提升、PHPDoc 属性和构造器赋值模式。
2. 为 `$this->property->method()` 生成可靠的接收者类型证据。
3. 精确解析类属性和接口属性的方法调用。
4. 类型不足时保持 unresolved，不生成当前类同名方法等虚假目标。
5. 保持现有局部变量、参数、新建对象和父类方法解析行为。

### 4.2 非目标

1. 本阶段不实现完整 PHP 数据流类型推导。
2. 不推断容器动态取值，例如 `$container->get($name)` 的运行时类型。
3. 不猜测魔术方法 `__get()` 返回类型。
4. 不在 codeindex 中重新解析 PHP 源码。
5. 不要求 PHP LSP 或其他外部进程参与基础索引。

## 五、总体职责划分

### 5.1 parser：生成可信事实

parser 负责理解 PHP 语法、提取属性声明类型，并把类型事实写入节点、`typed_as` 边和调用边元数据。

### 5.2 codeindex：基于事实解析目标

codeindex 负责根据 `receiver_type`、接口关系、继承关系和作用域选择调用目标；证据不足时负责阻止误解析。

### 5.3 semantic：本阶段不参与

本问题所需信息来自 PHP 源码中的显式类型和 PHPDoc，parser 可以确定性提取。将基础正确性依赖 PHP LSP 会增加环境依赖和结果不稳定性，因此本阶段不修改 semantic。

## 六、parser 完善方案

### 6.1 增加类属性类型表

在 PHP 类型环境中增加类级属性绑定，逻辑结构如下：

```text
owner class
  └─ property name
       ├─ normalized type name
       ├─ evidence source
       └─ declaration line
```

属性绑定必须限定在所属类中，禁止仅按属性名称做全文件或全项目匹配。

### 6.2 支持的类型来源

按以下优先级提取属性类型：

1. 显式属性类型：`private UploadService $service`。
2. 构造器属性提升：`__construct(private UploadService $service)`。
3. 构造器有类型参数赋值：`$this->service = $service`，其中参数为 `UploadService $service`。
4. PHPDoc：`/** @var UploadService */ private $service`。

同一属性出现冲突类型时，不选择低优先级类型；同优先级出现多个不同类型时标记为不确定，不输出强类型证据。

联合类型和交叉类型本阶段不做单一目标推断。可空单类型 `?UploadService` 可规范化为 `UploadService`。

### 6.3 完善属性节点

属性节点应继续使用 `field`，并补充：

- `MetaFieldType`：规范化后的声明类型。
- `MetaReceiver`：属性所属类。
- `typed_as` 边：属性指向对应类或接口。
- 类型证据来源：显式属性、属性提升、构造器赋值或 PHPDoc。

优先复用现有节点和边字段，不新增图谱 schema。

### 6.4 完善成员调用接收者推导

扩展 `phpReceiverTypeFromNode`，识别以下表达式：

```php
$this->service->upload($file);
$this->client->putObject($bucket, $key, $path);
```

处理步骤：

1. 判断调用对象是否为 `member_access_expression`。
2. 确认根对象为 `$this`。
3. 获取当前方法所属类。
4. 在当前类的属性类型表中查找属性。
5. 找到唯一可靠类型后返回规范化类型。
6. 未找到、冲突或联合类型时返回空类型。

本阶段只处理 `$this->property`。任意对象属性链 `$object->property->method()` 需要返回类型分析，不在本阶段推断。

### 6.5 调用边契约

成功推导属性类型时，调用边必须包含：

- `receiver`：原始属性接收者，例如 `$this->service`。
- `receiver_type`：例如 `UploadService`。
- `receiver_evidence=typed`。
- `receiver_type_source`：属性类型绑定来源。

接收者类型不可靠时，不写入强类型证据，也不得把 `$this->property`改写为 `$this`。

## 七、codeindex 完善方案

### 7.1 类属性调用解析

对于 `receiver_type=UploadService` 的 `upload` 调用：

1. 仅在 `UploadService` 的方法集合中查找 `upload`。
2. 找到唯一候选后生成 resolved 调用边。
3. 不允许回退到调用方所属类的同名方法。

正确结果应为：

```text
UploadController.upload -> UploadService.upload
```

### 7.2 接口属性调用解析

对于 `receiver_type=OssClient` 或 `FileUploader`：

1. 主调用边指向接口声明方法。
2. 已知具体实现时，由现有动态分派或实现关系生成候选实现边。
3. 没有具体实现证据时，不猜测实现类。

正确结果应包括：

```text
OssFileUploader.upload -> OssClient.putObject
UploadService.upload -> FileUploader.upload
```

### 7.3 防误判保护

resolver 增加以下约束：

1. 调用存在显式成员接收者，但没有强类型时，禁止使用隐式 `$this` 类型。
2. `$this->property->method()` 不得退化为 `$this->method()`。
3. 同名候选不唯一时保持 unresolved。
4. 未解析边可以保留候选、原因和接收者表达式，但不得标记为 resolved。
5. 禁止产生 `UploadController.upload -> UploadController.upload` 虚假自调用边。

该保护是 parser 类型提取之外的第二道防线，确保新增或暂不支持的 PHP 表达式不会因为回退策略产生错误图谱。

## 八、测试方案

### 8.1 parser 单元测试

新增表驱动测试覆盖：

1. 显式类型属性调用。
2. 构造器属性提升调用。
3. PHPDoc 属性调用。
4. 构造器有类型参数赋值。
5. 接口类型属性调用。
6. 可空单类型属性。
7. 无类型属性保持 unresolved。
8. 联合类型不生成单一强类型。
9. 当前类存在同名方法时不得错误自解析。
10. 不同类存在同名属性时必须按所属类隔离。

每个正向测试至少断言：

- 属性节点类型。
- `typed_as` 边。
- 调用边的 `receiver`。
- 调用边的 `receiver_type`。
- 接收者证据来源。

### 8.2 codeindex 集成测试

将 `codeindex/testdata-indexer/php_upload_inheritance_test.go` 从诊断日志测试升级为严格回归测试，断言：

- `UploadController extends BaseController`。
- `LocalFileUploader extends AbstractFileUploader`。
- `OssFileUploader extends AbstractFileUploader`。
- `AbstractFileUploader implements FileUploader`。
- `UploadController.upload -> UploadService.upload`。
- `UploadService.upload -> FileUploader.upload`。
- `OssFileUploader.upload -> OssClient.putObject`。
- 父类方法 `validate`、`originalName`、`temporaryPath` 继续正确解析。
- 不存在 `UploadController.upload -> UploadController.upload`。
- 未知属性类型调用保持 unresolved。

测试 fixture 固定使用 `vulndemo/simple/php`，不得引用或修改 `phpvulnweb`。

### 8.3 回归测试

定向测试：

```powershell
go test ./languages/php -count=1
go test ./testdata-indexer -run '^TestIndexer_PHPSimpleUploadLookup$' -count=1 -v
```

模块测试：

```powershell
go test ./... -count=1
```

workspace 完整验收使用：

```powershell
.\script\go-test-workspace.ps1 -CountOne
```

测试必须使用项目规范指定的固定 `GOCACHE` 和 `GOMODCACHE`。

## 九、实施步骤

### 阶段一：冻结当前问题

1. 保留 `vulndemo/simple/php` 当前依赖注入代码。
2. 记录当前错误目标和 unresolved 目标。
3. 确认 `phpvulnweb` 没有测试依赖。

### 阶段二：完善 parser 类型事实

1. 收集类属性类型。
2. 支持构造器属性提升和构造器赋值。
3. 完善属性节点和 `typed_as` 边。
4. 为成员调用写入可靠接收者证据。
5. 完成 parser 单元测试。

### 阶段三：完善 codeindex 解析保护

1. 使用属性接收者类型精确选择方法。
2. 正确处理接口方法目标。
3. 阻止属性调用退化为当前类调用。
4. 保留 unresolved 边及诊断证据。

### 阶段四：升级集成测试

1. 把诊断日志改为严格目标断言。
2. 增加禁止边断言。
3. 执行 parser、codeindex 和 workspace 完整测试。

## 十、预计修改文件

parser：

- `parser/languages/php/type_env.go`
- `parser/languages/php/extractor.go`
- `parser/languages/php/edges.go`
- PHP receiver/property 相关测试文件

codeindex：

- `codeindex/resolver/resolve_receiver.go`
- 必要的 receiver evidence 或 fallback 辅助文件
- `codeindex/testdata-indexer/php_upload_inheritance_test.go`

fixture：

- `vulndemo/simple/php` 仅在需要补充语法场景时修改。
- 不修改 `vulndemo/simple/phpvulnweb`。

实施时应控制单文件行数；若现有文件接近规范上限，按“属性类型环境”或“PHP 属性接收者”职责拆分文件，禁止创建无明确职责的通用 helper。

## 十一、验收标准

满足以下条件后方可标记实施完成：

1. `vulndemo/simple/php` 全部 PHP 文件索引成功。
2. 类继承、接口实现和父类方法解析无回归。
3. `UploadController.upload` 精确调用 `UploadService.upload`。
4. `UploadService.upload` 精确调用 `FileUploader.upload`。
5. `OssFileUploader.upload` 精确调用 `OssClient.putObject`。
6. 不再出现 `UploadController.upload -> UploadController.upload` 虚假边。
7. 无类型、冲突类型和联合类型属性不会生成虚假 resolved 边。
8. 新增 parser 和 codeindex 测试全部通过。
9. parser、semantic、codeindex、mgsast workspace 完整测试通过。

## 十二、关键决策

1. 类型事实归 parser，跨文件目标选择归 codeindex。
2. 基础正确性不依赖 PHP LSP。
3. 接口调用的主边指向接口方法，具体实现通过分派候选表达。
4. 信息不足时优先 unresolved，禁止以覆盖率为由生成虚假 resolved 边。
5. 新增完善 fixture 统一维护在 `vulndemo`，模块仓库不复制测试项目。
