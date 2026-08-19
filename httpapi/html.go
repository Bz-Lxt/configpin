package httpapi

// fallbackHTML 是 embed.FS 不可用时的最后兜底页面。
const fallbackHTML = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>configpin</title>
<style>body{font-family:ui-sans-serif,system-ui;margin:32px;background:#0b1220;color:#e5eefc}
h1{font-size:22px}a{color:#7dd3fc}</style></head>
<body><h1>configpin 运维页</h1><p><a href="/health">health</a></p></body></html>`
