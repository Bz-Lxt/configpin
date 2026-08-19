package types

// CollectKeys 从 KeyInfo 列表中提取 key 名，保持顺序。
func CollectKeys(items []KeyInfo) []string {
	out := make([]string, 0, len(items))
	for _, k := range items {
		out = append(out, k.Key)
	}
	return out
}

// FindKey 在列表中查找指定 key，找不到返回 false。
func FindKey(items []KeyInfo, key string) (KeyInfo, bool) {
	for _, k := range items {
		if k.Key == key {
			return k, true
		}
	}
	return KeyInfo{}, false
}

// PinnedCount 统计处于钉住状态的 key 数量。
func PinnedCount(items []KeyInfo) int {
	n := 0
	for _, k := range items {
		if k.IsPinned() {
			n++
		}
	}
	return n
}
