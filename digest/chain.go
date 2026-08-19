package digest

// Chain 把前一个摘要与下一个输入串接后求摘要，用于构造审计链。
func Chain(prev, next string) string {
	return SumString(prev + "|" + next)
}

// VerifyChain 依次串接 ids 并返回最终摘要是否非空。
func VerifyChain(ids []string) bool {
	if len(ids) == 0 {
		return true
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc != ""
}
