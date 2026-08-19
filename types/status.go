package types

// 版本状态常量。
const (
	StatusActive  = "active"  // 正常写入的版本
	StatusPinned  = "pinned"  // 当前被钉住的版本
	StatusCurrent = "current" // 当前生效的版本
	StatusStale   = "stale"   // 已被新版本取代但仍在历史中
	StatusRolled  = "rolled"  // 回滚操作选定的版本
)

// KnownStatus 判断状态字符串是否为已知值。
func KnownStatus(s string) bool {
	switch s {
	case StatusActive, StatusPinned, StatusCurrent, StatusStale, StatusRolled:
		return true
	default:
		return false
	}
}

// StateName 把内部状态映射为运维页可读名称。
func StateName(s string) string {
	switch s {
	case StatusActive:
		return "active"
	case StatusPinned:
		return "pinned"
	case StatusCurrent:
		return "current"
	case StatusRolled:
		return "rolled"
	case StatusStale:
		return "stale"
	default:
		return s
	}
}
