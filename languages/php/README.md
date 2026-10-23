# PHP 语言解析器

基于 tree-sitter 的 PHP 图谱提取器，支持命名空间、类/接口/trait/枚举、函数、属性、导入、调用、闭包、参数及返回值传播，并保留 Laravel、Symfony、ThinkPHP 框架语义。

## 词法权威与职责

- `lexical.Build(root, source)` 只生产共享 `LexicalSnapshot`；入口经共享 `lexical.Prepare` 安装唯一查询。
- 默认类别保存大小写敏感的 `$variable`；function/type 类别使用小写查询键，constant 类别保持大小写。函数与类的 `QualName` 使用完整小写命名空间路径。
- `binding_facts.go`、`call_bindings.go`、`flow_bindings.go` 只查询共享事实并按精确声明 token 投影语法/图节点，不维护第二套按名字选声明的类型环境。
- 属性优先级、方法派发、框架语义属于语言专属能力；构造器赋值读取共享查询选中的参数/变量版本，属性接收者按精确类语法身份隔离。
- 数据流传播表以声明位置作为键；结构调用、参数和结果使用相同调用列及真实 callable ID。P0 身份规范化在写入 flow metadata 前完成。

## 支持范围

支持全域函数/type item、顺序赋值、参数、混合分组 use、namespace 区域隔离、显式 use 捕获、箭头隐式捕获、by-reference 未知值、稳定直接闭包初始化器、分支/循环/foreach/catch/switch/match 的保守执行状态。限定函数调用保留原始 lookup 意图，普通调用允许共享 resolver 执行当前 namespace→global→builtin 回退。

动态变量、动态成员、include 引入名和无法证明的运行时 item 注册保留 unknown；静态 callable 不继承 `$this`。条件赋值、异常路径、case label 副作用与 fallthrough 不会变成确定 receiver。引用别名写入、动态闭包绑定、复合接收者类型和复杂运行时注册不猜测目标。

## 验证

完整测试：`go test ./parser/languages/php/...`；覆盖率、race、vet 使用仓库固定 Go 缓存环境。可复用跨文件 fixture 位于 `vulndemo/others/builtin-binding/php/lifecycle`，其编辑/删除/克隆/reopen 验收由 codeindex 测试覆盖。
