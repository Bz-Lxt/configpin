package types

// KeyInfo 描述一个 key 的当前钉住状态。
// Pinned 为 0 表示未钉住；大于 0 表示钉住在该版本号。
type KeyInfo struct {
	Key      string `json:"key"`
	Current  int64  `json:"current"`
	Pinned   int64  `json:"pinned,omitempty"`
	Versions int    `json:"versions"`
	Created  string `json:"created"`
	Updated  string `json:"updated"`
}

// IsPinned 报告该 key 是否处于钉住状态。
func (k KeyInfo) IsPinned() bool { return k.Pinned > 0 }

// Effective 返回 Get 应当返回的版本号：钉住则取钉住版本，否则取当前版本。
func (k KeyInfo) Effective() int64 {
	if k.Pinned > 0 {
		return k.Pinned
	}
	return k.Current
}

// CloneKeyInfo 返回副本。
func CloneKeyInfo(k KeyInfo) KeyInfo { return k }
