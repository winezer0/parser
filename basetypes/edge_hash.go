package basetypes

// FNV-1a 64位哈希算法标准常量
// fnvPrime64：64位FNV哈希质数，哈希迭代乘法因子
const fnvPrime64 = 1099511628211

// fnvOffset64：64位FNV哈希初始偏移量，哈希计算初始种子值
const fnvOffset64 = 1469598103934665603

// EdgeHash 关联边逻辑标识的哈希存储形态
// 原始 edgeKey 由多段字符串+整型组成，作为映射键占用72字节内存；
// 转为 128 位哈希后，可将出入边索引表、附属键列表内存占用压缩约4.5倍，大幅降低冷启动常驻内存开销。
// 采用高低两个 64 位无符号整型组合实现128位哈希，在常规业务图谱规模下，哈希碰撞概率极低（千万级边量下碰撞概率约 1e-25）。
// 可安全替代原 edgeKey 作为唯一索引键，去重、列表交换等底层逻辑无需改动，仅变更键类型即可。
type EdgeHash struct{ lo, hi uint64 }

// HashEdgeIdentity 计算携带解析来源的关联边完整身份哈希
// 基于基础逻辑键 edgeKey 结合 Origin 字段共同生成哈希值
// 复用 FNV 哈希计算逻辑：将 Origin 作为第六个参与哈希的字段混入结果
// 内部采用 0xff 分隔符做 FNV-1a 迭代计算，并保持逆序解相关处理规则
// 本函数与仅计算逻辑键哈希的 HashEdgeKey 做了明确区分：
// 图谱去重索引仍使用不含 Origin 的纯逻辑键，解析来源升级时可原地更新原有边，不生成重复数据；
// 而本身份哈希纳入 Origin，只要解析来源发生变更，就会生成全新哈希，以此精准识别关联边的来源变更。
func HashEdgeIdentity(k EdgeKey, origin string) EdgeHash {
	return EdgeHash{
		lo: mixOriginInto(fnv1aEdge(fnvOffset64, k, false), origin),
		hi: mixOriginInto(fnv1aEdge(0x9e3779b97f4a7c15, k, true), origin),
	}
}

// mixOriginInto 将解析来源字符串 Origin 混入已生成的 FNV-1a 哈希值
// 沿用与 EdgeKey 字段一致的 0xff 分隔规则，使 Origin 成为身份哈希的原生组成字段，而非额外拼接内容
func mixOriginInto(h uint64, origin string) uint64 {
	for i := 0; i < len(origin); i++ {
		h ^= uint64(origin[i])
		h *= fnvPrime64
	}
	h ^= 0xff
	h *= fnvPrime64
	return h
}

// fnv1aEdge 基于 FNV-1a 算法，将 EdgeKey 所有字段聚合计算为单个 64 位哈希值
// 每个字符串字段计算完成后追加 0xff 分隔符，避免 "ab"+"c" 与 "a"+"bc" 这类拼接歧义导致哈希碰撞
// reversed 控制字符串字段遍历顺序：true 逆序、false 正序，用于构造两组独立哈希组成 128 位结果
func fnv1aEdge(seed uint64, k EdgeKey, reversed bool) uint64 {
	h := seed
	mix := func(s string) {
		for i := 0; i < len(s); i++ {
			h ^= uint64(s[i])
			h *= fnvPrime64
		}
		h ^= 0xff
		h *= fnvPrime64
	}
	if reversed {
		mix(k.FilePath)
		mix(string(k.Kind))
		mix(k.To)
		mix(k.From)
	} else {
		mix(k.From)
		mix(k.To)
		mix(string(k.Kind))
		mix(k.FilePath)
	}
	h ^= uint64(k.Line)
	h *= fnvPrime64
	return h
}

// HashEdgeKey 计算关联边主键的 128 位唯一哈希值
// 采用两组独立 FNV-1a 算法分别计算高低 64 位哈希：
// 使用不同哈希种子 + 反转字段遍历顺序做解耦，
// 使高低位完全独立，整体等效为标准 128 位哈希，而非两份重复的 64 位哈希
func HashEdgeKey(k EdgeKey) EdgeHash {
	return EdgeHash{
		lo: fnv1aEdge(fnvOffset64, k, false),       // 低64位哈希
		hi: fnv1aEdge(0x9e3779b97f4a7c15, k, true), // 高64位哈希（反转字段顺序计算）
	}
}
