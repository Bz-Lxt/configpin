package digest

import (
	"crypto/sha256"
	"encoding/binary"
)

// Sum 返回字节流的十六进制 SHA-256 摘要。
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return Encode(sum[:])
}

// SumString 返回字符串的十六进制 SHA-256 摘要。
func SumString(s string) string { return Sum([]byte(s)) }

// CRC32 计算字节流的 CRC-32 校验值（IEEE 多项式）。
func CRC32(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}

// Mix64 把多段字节混合成一个 64 位无符号整数。
func Mix64(parts ...[]byte) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}
