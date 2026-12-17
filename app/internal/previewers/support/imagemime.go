package support

// ImageMIME 是被 image 预览器直接透传、并被目录/压缩包条目标注成 image 的那批扩展名。
var ImageMIME = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".bmp":  "image/bmp",
	".ico":  "image/x-icon",
	".svg":  "image/svg+xml",
	".svgz": "image/svg+xml",
	".avif": "image/avif",
	".tif":  "image/tiff",
	".tiff": "image/tiff",
}
