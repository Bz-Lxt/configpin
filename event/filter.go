package event

// FilterKind 返回类型等于 kind 的事件。
func FilterKind(evs []Event, kind string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

// KindOf 返回事件的类型。
func KindOf(ev Event) string { return ev.Kind }
