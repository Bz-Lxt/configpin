package ledger

// Entry 是一条审计记录。
type Entry struct {
	ID   string
	Kind string
	Note string
}

// Book 是按追加顺序保存的审计簿。
type Book struct{ items []Entry }

// New 构造空审计簿。
func New() *Book { return &Book{} }

// Add 追加一条审计记录。
func (b *Book) Add(e Entry) { b.items = append(b.items, clone(e)) }

// All 返回审计记录的副本。
func (b *Book) All() []Entry {
	out := make([]Entry, len(b.items))
	copy(out, b.items)
	return out
}

// Len 返回审计记录数。
func (b *Book) Len() int { return len(b.items) }

func clone(e Entry) Entry { return e }
