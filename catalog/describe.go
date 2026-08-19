package catalog

// Describe 把操作类型映射为运维页可读名称。
func Describe(op string) string {
	switch op {
	case "put":
		return "写入新版本"
	case "pin":
		return "钉住版本"
	case "rollback":
		return "回滚到版本"
	default:
		return op
	}
}

// DescribeStatus 把版本状态映射为运维页可读名称。
func DescribeStatus(status string) string {
	switch status {
	case "active":
		return "活跃"
	case "pinned":
		return "已钉住"
	case "current":
		return "当前"
	case "rolled":
		return "回滚点"
	case "stale":
		return "已取代"
	default:
		return status
	}
}
