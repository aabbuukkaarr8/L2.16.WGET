package wget

import (
	"net/url"
	"path/filepath"
	"strings"
)

func urlToFilePath(urlStr, outputDir string) string {
	u, _ := url.Parse(urlStr)
	path := u.Path
	if path == "" || strings.HasSuffix(path, "/") {
		path += "index.html"
	} else if !strings.Contains(filepath.Base(path), ".") {
		path = filepath.Join(path, "index.html")
	}
	localPath := filepath.Join(outputDir, u.Host, path)
	return localPath
}
