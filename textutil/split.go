package textutil

// Chunk 把字节流切成大小不超过 size 的片段，size 为非正数时取 4096。
func Chunk(body []byte, size int) [][]byte {
	if size <= 0 {
		size = 4096
	}
	if len(body) == 0 {
		return nil
	}
	out := make([][]byte, 0, (len(body)+size-1)/size)
	for i := 0; i < len(body); i += size {
		j := i + size
		if j > len(body) {
			j = len(body)
		}
		part := make([]byte, j-i)
		copy(part, body[i:j])
		out = append(out, part)
	}
	return out
}

// Concat 把多段字节顺序拼接为一段。
func Concat(parts [][]byte) []byte {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Dedup 保持顺序去重字符串。
func Dedup(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, it := range items {
		if _, ok := seen[it]; ok {
			continue
		}
		seen[it] = struct{}{}
		out = append(out, it)
	}
	return out
}
