package parser

// ParseHTML 解析 HTML 并提取信息。
// - 图集：走专用图集解析（生成极简离线 HTML）
// - 普通文章：走文章解析流程（保留原页面结构，替换资源链接）
func ParseHTML(htmlContent []byte, baseURL string) (*ArticleInfo, []Resource, []byte, error) {
	if info, resources, out, ok, err := tryParseAlbumHTML(htmlContent, baseURL); ok || err != nil {
		return info, resources, out, err
	}
	return parseArticleHTML(htmlContent, baseURL)
}

