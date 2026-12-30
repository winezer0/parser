# parser/langmeta/builtin

## 功能

提供语言元数据、语法能力和解析器特征描述。

## 边界

本包只负责上述领域内的职责；跨包流程编排由上层包完成。



## Python 编解码内容契约

现有 `str.encode`、`bytes.decode`、`bytearray.decode` 已有准确的 0–2 个位置实参与 bytes／str 返回类型；本轮只补内容模型，Catalog 6→7。依据 [Python 3.14 官方内置类型](https://docs.python.org/3.14/library/stdtypes.html#bytes.decode)，接收者及显式 codec／errors 参数均保留到返回值的可能依赖。自定义 codec 和错误处理器仍不透明，不声明完整返回、成功执行或净化；关键字及动态展开不假装完成位置绑定。

目录命中不等于模型实际执行。CodeIndex 的通用输入证据检查必须区分精确空实参集合与缺失／未知实参，否则默认 encode()／decode() 只剩 opaque 回退。双后端原生生命周期测试同时要求可查询路径和模型来源，并验证独立返回、替换／恢复及重开。
