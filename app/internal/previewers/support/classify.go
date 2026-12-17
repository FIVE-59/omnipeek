package support

var videoExt = map[string]bool{
	".mp4": true, ".m4v": true, ".mov": true, ".mkv": true, ".webm": true,
	".avi": true, ".flv": true, ".ts": true, ".m2ts": true, ".wmv": true, ".rmvb": true,
}

var audioExt = map[string]bool{
	".mp3": true, ".flac": true, ".wav": true, ".aac": true, ".m4a": true,
	".ogg": true, ".opus": true, ".wma": true,
}

var docExt = map[string]bool{
	".pdf": true, ".ofd": true, ".docx": true, ".xlsx": true, ".pptx": true,
	".doc": true, ".xls": true, ".ppt": true, ".html": true, ".htm": true,
}

var archiveExt = map[string]bool{
	".zip": true, ".7z": true, ".rar": true, ".tar": true, ".gz": true,
	".bz2": true, ".xz": true, ".zst": true, ".cab": true, ".iso": true,
	".lzh": true, ".lha": true, ".cpio": true, ".xar": true, ".lz4": true,
	".apk": true, ".jar": true, ".war": true, ".ear": true, ".nupkg": true,
	".snupkg": true, ".vsix": true, ".whl": true, ".egg": true, ".cbz": true,
	".cbr": true, ".cb7": true, ".cbt": true, ".deb": true, ".xpi": true,
	".lzma": true, ".gzip": true,
}

var modelExts = map[string]bool{
	".stl": true, ".obj": true, ".gltf": true, ".glb": true, ".ply": true,
	".3ds": true, ".dae": true, ".3mf": true, ".amf": true, ".off": true,
	".wrl": true, ".vrml": true,
}

// ClassifyEntry 给目录项/压缩包条目打一个粗分类标签，供前端选图标与打开方式。
func ClassifyEntry(isDir bool, ext string) string {
	if isDir {
		return "folder"
	}
	switch {
	case ImageMIME[ext] != "":
		return "image"
	case videoExt[ext]:
		return "video"
	case audioExt[ext]:
		return "audio"
	case docExt[ext]:
		return "doc"
	case archiveExt[ext]:
		return "archive"
	case modelExts[ext]:
		return "model"
	case TextExt[ext]:
		return "text"
	}
	return "other"
}
