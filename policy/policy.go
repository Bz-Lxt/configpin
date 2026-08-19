package policy

// MaxVersions 限制单个 key 保留的版本数上限，n 为非正数时取默认 64，超过 4096 截断。
func MaxVersions(n int) int {
	if n <= 0 {
		return 64
	}
	if n > 4096 {
		return 4096
	}
	return n
}

// ShouldArchive 判断版本数是否达到归档阈值。
func ShouldArchive(versions, limit int) bool {
	return versions >= MaxVersions(limit)
}

// MaxValueLen 限制单条 value 的最大字节长度。
func MaxValueLen(n int) int {
	if n <= 0 {
		return 16384
	}
	if n > 1<<20 {
		return 1 << 20
	}
	return n
}

// MaxKeyLen 限制 key 的最大字节长度。
func MaxKeyLen(n int) int {
	if n <= 0 {
		return 256
	}
	if n > 1024 {
		return 1024
	}
	return n
}
