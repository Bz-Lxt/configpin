package engine

import (
	"github.com/Bz-Lxt/configpin/event"
)

// Stats 返回各计数器的快照。
func (v *Vault) Stats() map[string]int64 { return v.metric.Snapshot() }

// Counter 读取单个计数器。
func (v *Vault) Counter(name string) int64 { return v.metric.Get(name) }

// Events 返回最近事件的副本。
func (v *Vault) Events() []event.Event { return v.events.List() }

// EventCount 返回缓冲中的事件数。
func (v *Vault) EventCount() int { return v.events.Len() }
