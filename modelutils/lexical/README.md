# 共享词法事实查询

验证、复制、查询和编解码 parser 产出的文件词法快照。公共数据契约属于 basetypes；本包仅解释显式范围、查找父链、名字重定向、求值区域及状态事件，不识别语言 AST，也不依赖图存储。

查询结果区分 absent、bound、uninitialized、unknown；延迟读取和捕获写入保持时序不确定，动态环境不能证明名字缺失。文件节点只持久化不可变 JSON，调用方得到分离的事实副本。

格式 8 支持 value、type、method、macro、function、constant、tag、label、member 独立类别；C 的普通标识符使用默认类别，成员另以所属类型作用域隔离。`CallableDeclaration` 保存稳定直接可调用初始化的精确位置。`LookupNamespace(name, namespace, at)` 精确查询类别；空类别及 `Lookup` 保持已有语言的默认查询行为，不混合显式类别。语言特有大小写规范化由生产器和适配器负责。Builder 槽位键同步包含类别；重载位置仍由 `AdditionalDeclarations` 保存，类别不承担重载适用性判断。非法类别被校验拒绝，查询非法类别返回 unknown。文件 JSON 保留类别和初始化身份，校验、深复制及回读测试由本包统一负责；不兼容旧版本快照。

格式 3 的 NameWrites 单独描述源码槽位以外的名字写入风险；仅在真实绑定查找结束、原结果为 absent 时应用。支持完成位置、延迟标志、通配名字与保守激活位置；校验及深复制仍由本包统一负责。共享查询不判断 globalThis、类语法或内置函数名单。
