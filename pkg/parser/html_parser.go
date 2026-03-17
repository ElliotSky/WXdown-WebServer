package parser

// 本文件基于原项目 WXdown (https://github.com/systemmin/wxdown) 的 HTML 解析逻辑进行重构
// 原项目作者: systemmin (https://github.com/systemmin)
// 原项目许可证: Apache-2.0

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// ArticleInfo 文章信息
type ArticleInfo struct {
	Title       string
	Author      string
	PublishTime *time.Time
	Content     string
	Resources   []Resource
}

// Resource 资源信息
type Resource struct {
	Type      string // image, audio, video, css, js
	URL       string
	LocalPath string
	// ScriptTarget 用于“图集/脚本渲染类页面”的字符串替换：
	// 微信图集页面的图片 URL 往往只出现在 script 文本中（例如 picture_page_info_list），需要把脚本内的 URL 也替换成本地路径。
	// 该字段保存“脚本中原始出现的字符串”（可能包含 \x26amp;、\u0026 等转义），用于后续精准替换。
	ScriptTarget string
	Alt       string // 图片alt文本
}

// parseArticleHTML 解析“普通文章”HTML并提取信息
// 返回：文章信息、资源列表、处理后的HTML内容
func parseArticleHTML(htmlContent []byte, baseURL string) (*ArticleInfo, []Resource, []byte, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(htmlContent))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("解析HTML失败: %w", err)
	}

	info := &ArticleInfo{}
	var resources []Resource

	// 提取标题
	info.Title = strings.TrimSpace(doc.Find("#activity-name").Text())
	if info.Title == "" {
		info.Title = strings.TrimSpace(doc.Find("title").Text())
	}

	// 提取作者
	info.Author = strings.TrimSpace(doc.Find("#js_name").Text())
	if info.Author == "" {
		info.Author = strings.TrimSpace(doc.Find(".wx_follow_nickname").First().Text())
	}

	// 提取发布时间（从script标签中）
	publishTime := extractPublishTime(doc)
	if publishTime != nil {
		info.PublishTime = publishTime
	}

	// 设置内容可见并预渲染内容（旧版逻辑：设置 #js_content 的 style="visibility: visible"）
	jsContent := doc.Find("#js_content")
	
	// 如果#js_content不存在，创建一个
	if jsContent.Length() == 0 {
		// 查找body或创建js_content容器
		body := doc.Find("body")
		if body.Length() > 0 {
			// 在body中创建#js_content div
			body.AppendHtml(`<div id="js_content" style="visibility: visible;"></div>`)
			jsContent = doc.Find("#js_content")
		}
	} else {
		// 旧版逻辑：设置 visibility: visible 以确保内容预渲染
		jsContent.SetAttr("style", "visibility: visible")
	}

	// 尝试从JavaScript变量中提取content_noencode或text_page_info.content内容并预渲染
	// 这是为了确保PDF转换时内容可见（即使禁用JavaScript）
	extractedContent := extractContentFromJavaScript(doc)
	if extractedContent != "" {
		// 如果#js_content为空或内容很少，使用提取的内容
		currentContent, _ := jsContent.Html()
		if len(strings.TrimSpace(currentContent)) < 100 {
			// 检查提取的内容是否是HTML格式
			if strings.Contains(extractedContent, "<") && strings.Contains(extractedContent, ">") {
				// 已经是HTML格式，直接使用
				jsContent.SetHtml(extractedContent)
			} else {
				// 纯文本格式，转换为HTML格式
				htmlContent := convertTextToHTML(extractedContent)
				jsContent.SetHtml(htmlContent)
			}
		}
	}

	// 提取内容HTML
	contentHTML, _ := jsContent.Html()
	info.Content = contentHTML

	// 旧版逻辑：普通文章使用 RecursionElement 从 #js_content 中递归提取
	// 图集：额外从 JavaScript 的 picture_page_info_list 变量中提取（ParseAlbum）
	// 递归提取图片、背景图、音频、视频
	if jsContent.Length() > 0 {
		// 使用递归方式提取资源（旧版 RecursionElement 功能）
		recursionResources := recursionElement(jsContent, baseURL)
		resources = append(resources, recursionResources...)
	} else {
		// 如果没有#js_content，从整个文档中查找图片（但排除一些系统图片）
		doc.Find("img").Each(func(i int, s *goquery.Selection) {
			src, exists := s.Attr("data-src")
			if !exists {
				src, _ = s.Attr("src")
			}
			if src != "" && !strings.HasPrefix(src, "data:") {
				// 排除一些系统资源，只提取文章内容相关的图片
				if strings.Contains(src, "mmbiz.qpic.cn") || strings.Contains(src, "qpic.cn") {
					absoluteURL := resolveURL(baseURL, src)
					alt, _ := s.Attr("alt")
					resources = append(resources, Resource{
						Type: "image",
						URL:  absoluteURL,
						Alt:  alt,
					})
				}
			}
		})
	}

	// 旧版逻辑：CSS文件处理
	// 普通文章：使用 6 个 CSS 文件（index.lyptmz0d196f5b68.css、cover_next.lyptmz0d8abb784e.css 等）
	// 注意：旧版本使用硬编码的 CSS 文件名列表，按 <link> 标签顺序替换
	cssFiles := []string{
		"index.lyptmz0d196f5b68.css",
		"cover_next.lyptmz0d8abb784e.css",
		"interaction.lyptmz0d9570c58b.css",
		"qqmail_tpl_vite_entry.lyptmz0da92f2c62.css",
		"tencent_portfolio_light.lyptmz0d0cd74df8.css",
		"weui.min.css",
	}

	// 修改 link 引入文件路径（按顺序替换）
	linkIndex := 0
	doc.Find("link[rel='stylesheet']").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists && href != "" {
			// 跳过data:和内联样式
			if strings.HasPrefix(href, "data:") {
				return
			}
			// 处理相对URL和协议相对URL（//res.wx.qq.com/...）
			absoluteURL := resolveURL(baseURL, href)
			// 只处理微信相关的CSS文件
			if strings.Contains(absoluteURL, "res.wx.qq.com") || strings.Contains(absoluteURL, "wx.qq.com") {
				// 旧版逻辑：按顺序替换CSS文件名
				if linkIndex < len(cssFiles) {
					// 重置 href 路径为本地CSS文件
					// 使用以 /wx/css/ 开头的绝对路径，确保通过静态路由 /wx/*path 映射到 data/css
					s.SetAttr("href", "/wx/css/"+cssFiles[linkIndex])
					// 记录资源（用于下载），使用硬编码的文件名作为LocalPath
					resources = append(resources, Resource{
						Type:      "css",
						URL:       absoluteURL,
						LocalPath: cssFiles[linkIndex], // 使用硬编码的文件名
					})
					linkIndex++
				}
			}
		}
	})

	// 提取JavaScript文件（script[src]）
	doc.Find("script[src]").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists && src != "" {
			// 跳过data:和内联脚本
			if strings.HasPrefix(src, "data:") {
				return
			}
			// 处理相对URL和协议相对URL
			absoluteURL := resolveURL(baseURL, src)
			// 只处理微信相关的JS文件
			if strings.Contains(absoluteURL, "res.wx.qq.com") || strings.Contains(absoluteURL, "wx.qq.com") {
				resources = append(resources, Resource{
					Type: "js",
					URL:  absoluteURL,
				})
			}
		}
	})

	// 旧版逻辑：HTML后处理
	// 1. 公众号二维码加载：移除 #js_pc_qr_code
	doc.Find("#js_pc_qr_code").Remove()
	
	// 生成处理后的HTML（包含预渲染的内容）
	processedHTMLStr, err := doc.Html()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("生成HTML失败: %w", err)
	}

	// 2. 采集页面信息 URL 替换：移除 badjs.weixinbridge.com
	processedHTMLStr = strings.ReplaceAll(processedHTMLStr, "https://badjs.weixinbridge.com", "")
	
	// 3. 字体格式处理，防止中文乱码（旧版逻辑）
	// @see https://github.com/systemmin/wxdown/issues/16#issuecomment-2726465545
	processedHTMLStr = strings.ReplaceAll(processedHTMLStr, "仿宋", "FangSong")

	return info, resources, []byte(processedHTMLStr), nil
}

// extractPublishTime 从script标签中提取发布时间
func extractPublishTime(doc *goquery.Document) *time.Time {
	var publishTime *time.Time

	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		scriptText := s.Text()
		// 尝试从常见的格式中提取时间
		// 这里可以根据实际情况调整
		if strings.Contains(scriptText, "publish_time") {
			// 解析时间逻辑
			// 简化处理，实际需要根据微信HTML结构解析
		}
	})

	return publishTime
}

// resolveURL 解析相对URL为绝对URL
func resolveURL(baseURL, relativeURL string) string {
	// 处理协议相对URL（//res.wx.qq.com/...）
	if strings.HasPrefix(relativeURL, "//") {
		return "https:" + relativeURL
	}
	
	if strings.HasPrefix(relativeURL, "http://") || strings.HasPrefix(relativeURL, "https://") {
		return relativeURL
	}

	base, err := url.Parse(baseURL)
	if err != nil {
		return relativeURL
	}

	rel, err := url.Parse(relativeURL)
	if err != nil {
		return relativeURL
	}

	return base.ResolveReference(rel).String()
}

// extractBackgroundImageURL 从style中提取背景图片URL
func extractBackgroundImageURL(style string) string {
	// 查找url(...)模式
	start := strings.Index(style, "url(")
	if start == -1 {
		return ""
	}
	start += 4 // 跳过"url("

	end := strings.Index(style[start:], ")")
	if end == -1 {
		return ""
	}

	urlStr := strings.TrimSpace(style[start : start+end])
	// 移除引号
	urlStr = strings.Trim(urlStr, `"'`)
	return urlStr
}

// ReplaceResourceURLs 替换HTML中的资源URL为本地路径
func ReplaceResourceURLs(docHTML string, replacements map[string]string) string {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader([]byte(docHTML)))
	if err != nil {
		// 解析失败时回退到原文，避免破坏内容
		return docHTML
	}

	matchAndReplace := func(raw string) (string, bool) {
		if raw == "" {
			return "", false
		}
		if v, ok := replacements[raw]; ok {
			return v, true
		}
		// 兼容 HTML 实体（例如 &amp;），避免注入/序列化导致的键不一致
		if unescaped := html.UnescapeString(raw); unescaped != raw {
			if v, ok := replacements[unescaped]; ok {
				return v, true
			}
		}
		// 兼容协议相对URL（//res.wx.qq.com/...）
		if strings.HasPrefix(raw, "//") {
			if v, ok := replacements["https:"+raw]; ok {
				return v, true
			}
		}
		return "", false
	}

	// 仅替换DOM属性，避免误替换脚本中的URL导致 `new URL(...)` 报错
	doc.Find("[src], [href], [poster], [data-cover]").Each(func(i int, s *goquery.Selection) {
		for _, attr := range []string{"src", "href", "poster", "data-cover"} {
			if raw, exists := s.Attr(attr); exists {
				if newPath, ok := matchAndReplace(raw); ok {
					s.SetAttr(attr, newPath)
				}
			}
		}
	})

	// 对图片：如果 data-src 可替换，则写入 src，但保留 data-src 原值供页面脚本使用
	doc.Find("img[data-src]").Each(func(i int, s *goquery.Selection) {
		if raw, exists := s.Attr("data-src"); exists {
			if newPath, ok := matchAndReplace(raw); ok {
				s.SetAttr("src", newPath)
			}
		}
	})

	// 图集类页面：图片 URL 常出现在 script 文本里（picture_page_info_list 等），需要同步替换成本地路径。
	// 该行为与 WXdown 的“Type=2 节点替换脚本文本”一致，但这里用 replacements 映射做精确替换。
	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		// 注意：如果用 SetText 写回，goquery 会把 `'` 转成 `&#39;`，从而破坏脚本语法（你贴的片段就是这个问题）。
		// WXdown 旧版对 script 使用 SetHtml(replace) 写回，保持脚本原样。
		text, err := s.Html()
		if err != nil || text == "" {
			return
		}
		updated := text
		for raw, newPath := range replacements {
			// 只替换看起来像资源 URL/片段的键，避免无意义的全量扫描
			if raw == "" || (!strings.Contains(raw, "http://") && !strings.Contains(raw, "https://") && !strings.Contains(raw, "mmbiz.qpic.cn") && !strings.Contains(raw, "wx_fmt")) {
				continue
			}
			if strings.Contains(updated, raw) {
				updated = strings.ReplaceAll(updated, raw, newPath)
			}
		}
		if updated != text {
			// 对 script 必须用 SetHtml，避免引号被实体转义导致脚本失效
			s.SetHtml(updated)
		}
	})

	result, err := doc.Html()
	if err != nil {
		return docHTML
	}

	// 关键修复：goquery/net/html 在序列化时会对 <script> 内容进行实体化（例如 ' -> &#39;），从而破坏 JS 语法。
	// 这里在返回前只针对 <script> 内容做一次反实体化，避免影响正文 HTML。
	return deEntityScriptContent(result)
}

func deEntityScriptContent(docHTML string) string {
	// (?is) 让 . 匹配换行，且大小写不敏感
	scriptRe := regexp.MustCompile(`(?is)<script\b[^>]*>[\s\S]*?</script\s*>`)
	// 捕获：1=<script ...> 2=content 3=</script>
	splitRe := regexp.MustCompile(`(?is)^(<script\b[^>]*>)([\s\S]*?)(</script\s*>)$`)

	return scriptRe.ReplaceAllStringFunc(docHTML, func(m string) string {
		sub := splitRe.FindStringSubmatch(m)
		if len(sub) != 4 {
			return m
		}
		openTag, content, closeTag := sub[1], sub[2], sub[3]
		// 只反实体化脚本文本；不要触碰 open/close tag，避免破坏属性引号等
		return openTag + html.UnescapeString(content) + closeTag
	})
}

// EmbedLocalImagesAsBase64 将HTML中本地图片路径转换为base64 data URI
// htmlDir 为HTML文件所在目录（用于解析相对路径）
func EmbedLocalImagesAsBase64(html, htmlDir string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader([]byte(html)))
	if err != nil {
		return "", fmt.Errorf("解析HTML失败: %w", err)
	}

	// 避免把大图嵌成 data URI：wkhtmltopdf 0.12.x 对超大 base64 图片兼容性较差，
	// 可能导致 PDF 几乎空白但不显式报错。超过阈值的图片保留本地相对路径，让 wkhtmltopdf 通过 HTTP 拉取。
	const maxEmbedBytes = 120 * 1024 // 120KB

	resolveAndEncode := func(raw string) (string, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return "", false
		}
		// 只处理本地相对路径，避免对远程资源做无意义嵌入
		if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "//") || strings.HasPrefix(raw, "data:") {
			return "", false
		}
		absPath := filepath.Clean(filepath.Join(htmlDir, raw))
		data, readErr := os.ReadFile(absPath)
		if readErr != nil || len(data) == 0 {
			return "", false
		}
		if len(data) > maxEmbedBytes {
			return "", false
		}
		mimeType := detectImageMimeType(absPath)
		if mimeType == "" {
			return "", false
		}
		encoded := base64.StdEncoding.EncodeToString(data)
		return "data:" + mimeType + ";base64," + encoded, true
	}

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		if src, ok := s.Attr("src"); ok {
			if dataURI, replaced := resolveAndEncode(src); replaced {
				s.SetAttr("src", dataURI)
			}
		}
		if dataSrc, ok := s.Attr("data-src"); ok {
			if dataURI, replaced := resolveAndEncode(dataSrc); replaced {
				s.SetAttr("data-src", dataURI)
			}
		}
	})

	result, err := doc.Html()
	if err != nil {
		return "", fmt.Errorf("生成HTML失败: %w", err)
	}
	return result, nil
}

func detectImageMimeType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	default:
		return ""
	}
}

// extractContentFromJavaScript 从JavaScript变量中提取content_noencode内容
func extractContentFromJavaScript(doc *goquery.Document) string {
	var scripts []string
	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		scripts = append(scripts, s.Text())
	})
	
	// 拼接所有script内容
	allScripts := strings.Join(scripts, "")
	
	// 尝试提取content_noencode字段
	// 匹配模式：content_noencode:\s*JsDecode\('([^']+)'\)
	// 注意：内容可能跨多行，需要使用(?s)标志使.匹配换行符
	// 使用更简单的方法：找到content_noencode位置，然后提取到匹配的右括号
	patterns := []*regexp.Regexp{
		// 优先匹配content_noencode（这是未编码的HTML内容或纯文本）
		// 使用非贪婪匹配，匹配到第一个未转义的右括号
		regexp.MustCompile(`(?s)content_noencode\s*:\s*JsDecode\('([^']*(?:\\.[^']*)*)'\)`),
		regexp.MustCompile(`(?s)content_noencode\s*:\s*JsDecode\("([^"]*(?:\\.[^"]*)*)"\)`),
		// 也尝试text_page_info.content
		regexp.MustCompile(`(?s)text_page_info\s*:\s*\{[^}]*content\s*:\s*JsDecode\('([^']*(?:\\.[^']*)*)'\)`),
		regexp.MustCompile(`(?s)text_page_info\s*:\s*\{[^}]*content\s*:\s*JsDecode\("([^"]*(?:\\.[^"]*)*)"\)`),
	}
	
	for _, pattern := range patterns {
		matches := pattern.FindStringSubmatch(allScripts)
		if len(matches) > 1 {
			encodedContent := matches[1]
			// 解码JsDecode编码的内容
			decodedContent := jsDecode(encodedContent)
			if len(decodedContent) > 100 {
				// 内容足够长，返回
				return decodedContent
			}
		}
	}
	
	return ""
}

// jsDecode 解码JsDecode函数编码的字符串
// JsDecode函数会将特殊字符转义为\xXX格式
func jsDecode(str string) string {
	if str == "" {
		return ""
	}
	
	// 按照JsDecode函数的逻辑进行解码
	// .replace(/\\x5c/g, '\\')
	// .replace(/\\x0d/g, '\r')
	// .replace(/\\x22/g, '"')
	// .replace(/\\x26/g, '&')
	// .replace(/\\x27/g, '\'')
	// .replace(/\\x3c/g, '<')
	// .replace(/\\x3e/g, '>')
	// .replace(/\\x0a/g, '\n')
	
	result := str
	result = strings.ReplaceAll(result, "\\x5c", "\\")
	result = strings.ReplaceAll(result, "\\x0d", "\r")
	result = strings.ReplaceAll(result, "\\x22", "\"")
	result = strings.ReplaceAll(result, "\\x26", "&")
	result = strings.ReplaceAll(result, "\\x27", "'")
	result = strings.ReplaceAll(result, "\\x3c", "<")
	result = strings.ReplaceAll(result, "\\x3e", ">")
	result = strings.ReplaceAll(result, "\\x0a", "\n")
	
	// 处理其他可能的转义序列
	result = strings.ReplaceAll(result, "\\x0A", "\n")
	result = strings.ReplaceAll(result, "\\x0D", "\r")
	
	return result
}

// convertTextToHTML 将纯文本转换为基本HTML格式
func convertTextToHTML(text string) string {
	if text == "" {
		return ""
	}
	
	// 转义HTML特殊字符
	text = strings.ReplaceAll(text, "&", "&amp;")
	text = strings.ReplaceAll(text, "<", "&lt;")
	text = strings.ReplaceAll(text, ">", "&gt;")
	
	// 将换行符转换为段落
	// 连续两个换行符表示新段落
	paragraphs := strings.Split(text, "\n\n")
	var htmlParts []string
	
	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		// 单个换行符转换为<br>
		para = strings.ReplaceAll(para, "\n", "<br/>")
		htmlParts = append(htmlParts, "<p>"+para+"</p>")
	}
	
	if len(htmlParts) == 0 {
		// 如果没有段落，至少保留原始文本
		text = strings.ReplaceAll(text, "\n", "<br/>")
		return "<p>" + text + "</p>"
	}
	
	return strings.Join(htmlParts, "\n")
}

// recursionElement 递归查找图片节点和包含background-image的节点（旧版 RecursionElement 功能）
// 从 #js_content 中递归提取图片、背景图、音频、视频
func recursionElement(selection *goquery.Selection, baseURL string) []Resource {
	var resources []Resource
	
	// 遍历当前节点下的所有子节点
	selection.Children().Each(func(i int, child *goquery.Selection) {
		// 图片节点处理
		resources = append(resources, handleImageNode(child, baseURL)...)
		// 音频节点处理
		resources = append(resources, handleAudioNode(child, baseURL)...)
		// 视频节点处理
		resources = append(resources, handleVideoNode(child, baseURL)...)
		// 递归调用查找子节点
		resources = append(resources, recursionElement(child, baseURL)...)
	})
	
	return resources
}

// handleImageNode 处理图片节点（旧版 handleImage 功能）
func handleImageNode(child *goquery.Selection, baseURL string) []Resource {
	var resources []Resource
	
	// 1. 检查当前节点是否是图片节点
	if child.Is("img") {
		src, exists := child.Attr("data-src")
		if !exists {
			src, _ = child.Attr("src")
		}
		if src != "" && !strings.HasPrefix(src, "data:") {
			absoluteURL := resolveURL(baseURL, src)
			alt, _ := child.Attr("alt")
			resources = append(resources, Resource{
				Type: "image",
				URL:  absoluteURL,
				Alt:  alt,
			})
		}
	}
	
	// 2. 检查当前节点的 style 属性是否包含 data-lazy-bgimg
	bg, exists := child.Attr("data-lazy-bgimg")
	if !exists {
		// 3. 检查当前节点的 style 属性是否包含background-image
		style, exists := child.Attr("style")
		if exists && strings.Contains(style, "background-image") && strings.Contains(style, "url") {
			// 处理样式 替换双引号
			style = strings.ReplaceAll(style, "&quot;", "\"")
			style = strings.ReplaceAll(style, "&amp;", "&")
			bg = extractBackgroundImageURL(style)
		}
	}
	
	if bg != "" && !strings.HasPrefix(bg, "data:") {
		absoluteURL := resolveURL(baseURL, bg)
		resources = append(resources, Resource{
			Type: "image",
			URL:  absoluteURL,
		})
	}
	
	// 4. svg embed
	if child.Is("embed") {
		src, exists := child.Attr("src")
		if exists && src != "" && !strings.HasPrefix(src, "data:") {
			absoluteURL := resolveURL(baseURL, src)
			resources = append(resources, Resource{
				Type: "image",
				URL:  absoluteURL,
			})
		}
	}
	
	return resources
}

// handleAudioNode 处理音频节点（旧版 handleAudio 功能）
func handleAudioNode(child *goquery.Selection, baseURL string) []Resource {
	var resources []Resource
	
	if child.Is("section") {
		html, err := child.Html()
		if err == nil {
			htmlTrim := strings.Trim(strings.ReplaceAll(html, "\n", ""), " ")
			// 检查是否是微信音频标签
			if strings.HasPrefix(htmlTrim, "<mp-common-mpaudio") && strings.HasSuffix(htmlTrim, "</mp-common-mpaudio>") {
				// 从HTML中提取音频URL
				audioURL := extractAudioURLFromHTML(html)
				if audioURL != "" {
					absoluteURL := resolveURL(baseURL, audioURL)
					resources = append(resources, Resource{
						Type: "audio",
						URL:  absoluteURL,
					})
				}
			}
			if strings.HasPrefix(htmlTrim, "<mpvoice") && strings.HasSuffix(htmlTrim, "</mpvoice>") {
				// 从HTML中提取音频URL
				audioURL := extractAudioURLFromHTML(html)
				if audioURL != "" {
					absoluteURL := resolveURL(baseURL, audioURL)
					resources = append(resources, Resource{
						Type: "audio",
						URL:  absoluteURL,
					})
				}
			}
		}
	}
	
	return resources
}

// handleVideoNode 处理视频节点（旧版 handleVideo 功能）
func handleVideoNode(child *goquery.Selection, baseURL string) []Resource {
	var resources []Resource
	
	if child.Is("iframe") {
		_, exists := child.Attr("data-mpvid")
		if exists {
			// 视频ID需要进一步处理，这里先记录
			// 实际视频URL需要从JavaScript中解析
			// 暂时跳过，因为需要解析videoPageInfos
		}
	}
	
	return resources
}

// extractAudioURLFromHTML 从音频HTML标签中提取URL
func extractAudioURLFromHTML(html string) string {
	// 尝试从HTML中提取音频URL
	// 微信音频标签可能包含 src 或其他属性
	// 这里简化处理，实际可能需要更复杂的解析
	urlPattern := regexp.MustCompile(`(?:src|data-src|voice_encode_fileid)=["']([^"']+)["']`)
	matches := urlPattern.FindStringSubmatch(html)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// parseAlbumScriptImages 解析图集图片资源（只取 picture_page_info_list 顶层图片项的 cdn_url）
// 返回的 Resource 中：
// - URL：用于实际下载（已做必要的反转义）
// - ScriptTarget：脚本中原始出现的字符串（用于后续把脚本里的 URL 替换成本地路径）
//
// 说明：
// - 图集脚本里除了每张图的 cdn_url，还会包含 watermark_info/share_cover 等嵌套 cdn_url；
//   这里用简化的括号深度解析，只在“顶层图片对象（depth==1）”时采集 cdn_url，避免误抓过多图片。
func parseAlbumScriptImages(doc *goquery.Document, baseURL string) []Resource {
	var out []Resource
	seen := make(map[string]struct{})

	// 匹配 cdn_url: JsDecode('...') 或 cdn_url: '...'
	// 捕获的 raw 为“脚本中出现的原始片段”（含转义），用于 ScriptTarget
	cdnURLRe := regexp.MustCompile(`cdn_url\s*:\s*(?:JsDecode\('([^']+)'\)|'([^']+)')`)

	add := func(raw string) {
		if raw == "" {
			return
		}
		decoded := raw
		decoded = strings.ReplaceAll(decoded, "\\x26amp;", "&")
		decoded = strings.ReplaceAll(decoded, "\\u0026", "&")
		decoded = strings.ReplaceAll(decoded, "\\x26", "&")

		u := resolveURL(baseURL, decoded)
		if u == "" || !strings.Contains(u, "wx_fmt") {
			return
		}
		if _, ok := seen[u]; ok {
			return
		}
		seen[u] = struct{}{}
		out = append(out, Resource{
			Type:         "image",
			URL:          u,
			ScriptTarget: raw,
		})
	}

	doc.Find("script").Each(func(i int, child *goquery.Selection) {
		text := child.Text()
		if !strings.Contains(text, "picture_page_info_list") {
			return
		}

		inList := false
		depth := 0

		lines := strings.Split(text, "\n")
		for _, line := range lines {
			if !inList {
				if strings.Contains(line, "picture_page_info_list") && strings.Contains(line, "[") {
					inList = true
				} else {
					continue
				}
			}

			// depth==1：顶层图片对象内部
			if depth == 1 && strings.Contains(line, "cdn_url") {
				m := cdnURLRe.FindStringSubmatch(line)
				if len(m) >= 3 {
					raw := m[1]
					if raw == "" {
						raw = m[2]
					}
					add(raw)
				}
			}

			depth += strings.Count(line, "{")
			depth -= strings.Count(line, "}")

			if inList && depth <= 0 && strings.Contains(line, "]") {
				break
			}
		}
	})

	return out
}

