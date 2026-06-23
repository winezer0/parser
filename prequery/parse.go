package prequery

import (
	"context"
	"fmt"
	"time"

	"github.com/winezer0/parser/tsitter"
)

const parseTimeout = 5 * time.Second

// ParseFile 根据指定语言解析源码字节流，返回解析后的语法树
// 调用方使用完毕后，必须主动调用 tree.Close() 释放资源
func ParseFile(src []byte, lang *tsitter.Language) (*tsitter.Tree, error) {
	// 从对象池获取解析器，并绑定目标语言
	parser := getParser(lang)
	// 仅解析完全成功时，才将解析器放回对象池
	// 解析失败、被取消、超时等场景，底层C解析器的 canceled_balancing 标记无法通过重置清除，
	// 若继续复用会导致下一次解析直接异常终止。
	// 延迟函数兜底：解析未成功回收时，直接关闭解析器释放资源
	pooled := false
	defer func() {
		if !pooled {
			parser.Close()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), parseTimeout)
	defer cancel()

	tree, err := parser.ParseCtx(ctx, nil, src)
	if err != nil {
		return nil, fmt.Errorf("tree-sitter parse: %w", err)
	}
	putParser(parser)
	pooled = true
	return tree, nil
}
