package policy

// BackoffSeconds 返回第 tries 次重试前应等待的秒数，指数退避且上限 64 秒。
func BackoffSeconds(tries int) int {
	if tries <= 1 {
		return 1
	}
	n := 1
	for i := 1; i < tries && n < 64; i++ {
		n *= 2
	}
	return n
}

// MaxRetries 返回允许的最大重试次数，n 为非正数时取默认 3，超过 16 截断。
func MaxRetries(n int) int {
	if n <= 0 {
		return 3
	}
	if n > 16 {
		return 16
	}
	return n
}
