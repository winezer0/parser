# C++ 语言解析器

基于 tree-sitter 提取 C++ 声明、调用、字段读写、值流及 Qt 信号槽关系。入口通过共享 ExtractPipeline 执行结构、基础值流、完整值流和闭包阶段。

## 名字解析职责

lexical/ 独立生成词法事实；handler.go 调用共享 Prepare 建立唯一 LexicalIndex。普通名字的类型和值遮蔽、显式类型与 tag 查询、using、命名空间、重载集合、参数和 lambda 捕获均由共享查询选择声明。

declaration_context.go 只按选中事实的精确 token 关联 AST 并解释类型语法；不按名字或最近位置再次选声明。成员和返回类型索引保留语义派发职责。call_evidence.go 区分基础声明槽位、限定查找意图、接收者路径及不确定派发。callable_ownership.go 使用精确函数 token 关联完整 AST 归属区域。

## 调用与值流

calls.go 一次生成结构调用目标；基础和完整值流复用同一 owner、文件、行列调用身份。ArgOf、ReturnsTo 保留 CallerCallable、CalleeTarget 和原调用位置。稳定直接 lambda initializer 通过 CallableDeclaration 精确定位闭包；捕获与局部值传播以声明位置为键。

函数、方法、参数、字段及局部声明采用名字 token 坐标，完整 AST 范围用于归属判断。命名空间函数和类型使用完整 :: 路径；成员 TypeName 使用完整所属类型路径。

## 保守边界

模板实例化、dependent 类型、ADL、继承歧义、宏和条件预处理不足以证明唯一目标时保留 unknown。函数指针和可调用对象不会凭同名普通函数升级。外部头文件目标须由索引层证明可见单元和精确源声明。显式语义 unknown 不应被后续普通名字查询覆盖。

## 目录边界

根包承担解析流水线适配和图输出，lexical/ 仅依赖共享事实、共享词法构建器及语法树，不反向依赖根包。27 个根生产文件按紧密协作的输出职责组织，没有为文件数量拆包；最大生产文件低于 400 行。原 typeEnv、全文件 using 选择器和重复文本 capture 选择已移除。

## 验证

完整语言测试及独立 producer、adapter 测试覆盖名字空间、遮蔽、类完成区域、using 扩展、捕获、初始化、精确声明投影、未知派发和重复快照确定性。跨文件和双存储完整生命周期 fixture 位于 vulndemo/others/builtin-binding/cpp/lifecycle，由索引层独立验证。
