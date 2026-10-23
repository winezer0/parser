# C++ 词法事实

`Build(root, source)` 独立生成共享 `LexicalSnapshot`，不依赖 C 生产器、图节点或索引解析器。根适配器经共享 `Prepare` 建立唯一查询索引。

普通名字统一处理类型、值、函数与导入的遮蔽；显式类型语境和 elaborated type 使用独立类别。事实记录精确声明 token、完整 declarator 后的可见点、初始化状态、作用域、重载声明集合和稳定直接 lambda 初始化位置。

支持块、参数、类完成区域、命名空间重开、限定名字、using declaration/directive、namespace alias、顺序多声明、range-for、structured binding、显式与默认 lambda 捕获及 init capture。事实追加顺序确定，重复构建完整快照一致。

模板依赖、宏与条件预处理、未知 using directive、继承歧义保留明确未知边界。事实生产器不承担 ADL、模板实例化或跨头文件语义派发；消费者必须保留这些边界，不能凭同名源码或 builtin 补成确定目标。
