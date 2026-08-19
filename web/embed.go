// Package web 通过 embed.FS 把运维页打进二进制，运行期无需外部静态文件目录。
package web

import "embed"

// Content 是嵌入的静态资源文件系统，根为包目录。
//
//go:embed index.html
var Content embed.FS

// Raw 是 index.html 的字节内容，供直接写出。
//
//go:embed index.html
var Raw []byte

// HTML 返回运维页 HTML 字符串。
func HTML() string { return string(Raw) }
