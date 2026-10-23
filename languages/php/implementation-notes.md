# PHP 词法绑定实施决策

## 目录与依赖

`lexical` 子包承担共享事实生产，依赖 basetypes、共享 lexical builder/query 和 tree-sitter；不依赖图目标解析。根包承担入口装配、精确声明投影、PHP 属性/方法语义及框架适配。按能力维持边界，不按文件数量机械拆包。

## 名字与身份

变量包含 `$` 前缀且区分大小写；function/type 查询键及完整限定身份采用小写；constant 保留大小写。函数调用的 `lookup_qualified_name` 只记录原语法限定意图，不能从解析后的目标反推。调用/参数/返回 metadata 必须引用真实 callable ID，因此在 P0 声明 enrichment 后立即调用共享 canonicalization，并按精确起始位置重建语法 owner 映射。

旧 typeEnv、参数 name+ordinal selector、裸变量名 flow map、重复闭包 capture 名字选择及接收者 raw fallback 已移除。赋值版本保留原声明 token；flow 表以该位置作为键。稳定直接闭包初始化器使用共享 CallableDeclaration，重赋值清除此证据。

## 控制流和属性

控制分支产生执行区域，顺序赋值版本只在完成后可见。join 只有所有可达分支类型一致才保留类型；短路 RHS、for update、异常 catch/finally、case label 副作用与 fallthrough 保守未知。switch 的无条件 return/throw 不参与后续 join，break 阻断跨 case 传播。

属性声明、PHPDoc 与构造器赋值保留优先级专属语义。构造器 RHS 变量类型来自共享 query 选中的精确版本，不能用参数名字 map 绕过重赋值。属性所属类使用 AST 身份，避免同一行相邻类串用属性类型。

## 明确边界

动态变量/include 的名字效果标记 unknown。运行时条件/嵌套 named item 注册不能静态证明时 snapshot 明确 incomplete。by-reference capture 保留声明身份而不证明值类型；静态 callable 不提供 `$this`。复杂引用别名、动态 bind、复合类型和依赖执行次序的外部注册保持未知关系，不提升为 source 或 builtin。
