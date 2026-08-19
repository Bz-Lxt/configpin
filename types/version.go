package types

// Version 表示某个 key 的一次版本快照。
type Version struct {
	Key     string `json:"key"`
	Version int64  `json:"version"`
	Value   string `json:"value"`
	Stamp   string `json:"stamp"`
	Status  string `json:"status"`
}

// CloneVersion 返回副本，避免调用方意外共享底层数据。
func CloneVersion(v Version) Version { return v }

// VersionsByStampDesc 把版本按时间戳倒序排列（最近的在前）。
func VersionsByStampDesc(items []Version) []Version {
	out := make([]Version, len(items))
	copy(out, items)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Stamp > out[j-1].Stamp; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// CollectVersions 从版本列表中提取版本号。
func CollectVersions(items []Version) []int64 {
	out := make([]int64, 0, len(items))
	for _, v := range items {
		out = append(out, v.Version)
	}
	return out
}
