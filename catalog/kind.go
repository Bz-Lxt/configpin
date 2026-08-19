package catalog

// 操作类型常量，对应 WAL 与事件中的 op。
var Ops = []string{"put", "pin", "rollback"}

// KnownOp 判断操作类型是否已知。
func KnownOp(name string) bool {
	for _, op := range Ops {
		if op == name {
			return true
		}
	}
	return false
}

// IndexOf 返回操作类型在 Ops 中的序号，不存在返回 -1。
func IndexOf(name string) int {
	for i, op := range Ops {
		if op == name {
			return i
		}
	}
	return -1
}
