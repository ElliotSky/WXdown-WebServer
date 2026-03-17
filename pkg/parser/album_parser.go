package parser

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// tryParseAlbumHTML 尝试将页面按“图集”解析并重写为极简离线 HTML。
// ok=true 表示已按图集处理（无论是否有图片，都视为图集页；但无图片时会 ok=false 让上层回退到文章解析）。
func tryParseAlbumHTML(htmlContent []byte, baseURL string) (*ArticleInfo, []Resource, []byte, bool, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(htmlContent))
	if err != nil {
		return nil, nil, nil, false, nil
	}

	if !hasPicturePageInfoList(doc) {
		return nil, nil, nil, false, nil
	}

	info := &ArticleInfo{}
	info.Title = extractAlbumTitle(doc)
	info.Author = strings.TrimSpace(doc.Find("#js_name").Text())
	if info.Author == "" {
		info.Author = strings.TrimSpace(doc.Find(".wx_follow_nickname").First().Text())
	}

	jsContent := doc.Find("#js_content")
	textHTML := extractAlbumTextHTML(doc, jsContent)

	albumURLs := parseAlbumTopLevelImageURLs(doc, baseURL)
	if len(albumURLs) == 0 {
		// 有图集标志但未抽到图片，回退到文章解析（避免误伤）
		return nil, nil, nil, false, nil
	}

	var resources []Resource
	for _, u := range albumURLs {
		resources = append(resources, Resource{Type: "image", URL: u})
	}
	info.Resources = resources
	info.Content = textHTML

	simple := buildSimpleAlbumHTML(info.Title, info.Author, textHTML, albumURLs)
	return info, resources, []byte(simple), true, nil
}

func extractAlbumTitle(doc *goquery.Document) string {
	// 1) 常规标题
	if t := strings.TrimSpace(doc.Find("#activity-name").Text()); t != "" {
		return t
	}
	// 2) og:title 往往更可靠
	if t, ok := doc.Find(`meta[property="og:title"]`).Attr("content"); ok {
		if t = strings.TrimSpace(t); t != "" {
			return t
		}
	}
	// 3) twitter:title
	if t, ok := doc.Find(`meta[name="twitter:title"]`).Attr("content"); ok {
		if t = strings.TrimSpace(t); t != "" {
			return t
		}
	}
	// 4) <title>
	if t := strings.TrimSpace(doc.Find("title").Text()); t != "" {
		return t
	}

	// 5) 回退：从脚本里抓 msg_title / window.title（与旧版 WXdown 思路一致）
	var scripts []string
	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		scripts = append(scripts, s.Text())
	})
	all := strings.Join(scripts, "\n")

	// msg_title: '...'
	msgTitleRe := regexp.MustCompile(`(?s)\bmsg_title\s*[:=]\s*["']([^"']+)["']`)
	if m := msgTitleRe.FindStringSubmatch(all); len(m) == 2 {
		t := strings.TrimSpace(html.UnescapeString(jsDecode(m[1])))
		if t != "" {
			return t
		}
	}
	// window.title = '...'
	winTitleRe := regexp.MustCompile(`(?s)\bwindow\.title\s*=\s*["']([^"']+)["']`)
	if m := winTitleRe.FindStringSubmatch(all); len(m) == 2 {
		t := strings.TrimSpace(html.UnescapeString(jsDecode(m[1])))
		if t != "" {
			return t
		}
	}

	return ""
}

func extractAlbumTextHTML(doc *goquery.Document, jsContent *goquery.Selection) string {
	// 1) 优先使用 #js_content 的 innerHTML（保留话题链接等）
	if jsContent != nil && jsContent.Length() > 0 {
		if h, err := jsContent.Html(); err == nil {
			h = strings.TrimSpace(h)
			// 图集页常见：#js_content 只有一两行文本/话题标签，但也应保留
			if h != "" {
				return h
			}
		}
	}

	// 2) 回退：从脚本变量 content_noencode / text_page_info.content 提取（项目已有实现）
	if extracted := extractContentFromJavaScript(doc); strings.TrimSpace(extracted) != "" {
		extracted = strings.TrimSpace(extracted)
		if strings.Contains(extracted, "<") && strings.Contains(extracted, ">") {
			return extracted
		}
		return convertTextToHTML(extracted)
	}

	// 3) 再兜底：从 window.desc 中提取（常见为 \x.. 形式，需 jsDecode）
	// window.desc = "....";
	var scripts []string
	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		scripts = append(scripts, s.Text())
	})
	all := strings.Join(scripts, "\n")
	descRe := regexp.MustCompile(`(?s)window\.desc\s*=\s*"([^"]*)"\s*;`)
	if m := descRe.FindStringSubmatch(all); len(m) == 2 {
		decoded := jsDecode(m[1])
		decoded = strings.TrimSpace(decoded)
		// window.desc 往往包含 \x26lt; 等，需要再反实体化一次
		decoded = html.UnescapeString(decoded)
		if decoded != "" {
			if strings.Contains(decoded, "<") && strings.Contains(decoded, ">") {
				return decoded
			}
			return convertTextToHTML(decoded)
		}
	}

	return ""
}

// buildSimpleAlbumHTML 生成“图集专用”的极简离线 HTML。
// 目标：
// - 不依赖微信原页面脚本/样式（预览会清脚本、wkhtmltopdf 默认禁 JS）
// - 只渲染标题/作者/正文文本 + 图片列表
// - 图片以 <img src> 直接展示，后续 ReplaceResourceURLs 会替换为 ../images/...
func buildSimpleAlbumHTML(title, author, textHTML string, imageURLs []string) string {
	var b strings.Builder
	b.Grow(16 * 1024)

	escTitle := html.EscapeString(strings.TrimSpace(title))
	escAuthor := html.EscapeString(strings.TrimSpace(author))

	b.WriteString(`<!doctype html><html><head><meta charset="utf-8">`)
	b.WriteString(`<meta name="viewport" content="width=device-width, initial-scale=1">`)
	b.WriteString(`<title>`)
	if escTitle != "" {
		b.WriteString(escTitle)
	} else {
		b.WriteString("WXdown Album")
	}
	b.WriteString(`</title>`)
	b.WriteString(`<style>
		:root{color-scheme:light;}
		body{margin:0;background:#fff;color:#111;font:16px/1.6 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif;}
		.wrap{max-width:760px;margin:0 auto;padding:24px 16px;}
		h1{font-size:22px;line-height:1.25;margin:0 0 6px 0;}
		.meta{color:#666;font-size:13px;margin:0 0 16px 0;}
		.text{margin:0 0 18px 0;word-break:break-word;}
		.text a{color:#1565c0;text-decoration:none;}
		.text a:hover{text-decoration:underline;}
		.album{margin:0;padding:0;list-style:none;}
		.album li{margin:0 0 14px 0;page-break-inside:avoid;break-inside:avoid;}
		.album img{
			display:block;
			max-width:100%;
			height:auto;
			background:#f3f3f3;
			border-radius:10px;
			box-shadow:0 10px 24px rgba(0,0,0,.08);
			/* 预览时避免“顶满屏幕过大” */
			max-height:80vh;
			object-fit:contain;
		}
		@media print {
			.wrap{max-width:none;padding:12mm 10mm;}
			.album img{max-height:none;box-shadow:none;border-radius:0;}
		}
	</style></head><body><div class="wrap">`)

	if escTitle != "" {
		b.WriteString(`<h1>`)
		b.WriteString(escTitle)
		b.WriteString(`</h1>`)
	}
	if escAuthor != "" {
		b.WriteString(`<div class="meta">`)
		b.WriteString(fmt.Sprintf("来源：%s", escAuthor))
		b.WriteString(`</div>`)
	}

	textHTML = strings.TrimSpace(textHTML)
	if textHTML != "" {
		// textHTML 来自原文 #js_content 的 innerHTML，可能包含链接/话题标签；这里直接拼接，避免丢信息
		b.WriteString(`<div class="text">`)
		b.WriteString(textHTML)
		b.WriteString(`</div>`)
	}

	b.WriteString(`<ul class="album">`)
	for _, u := range imageURLs {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		// 注意：这里需要保留 &，避免 URL 被写成 &amp; 后 replacements 匹配不到
		escapedURL := escapeAttrKeepAmp(u)
		b.WriteString(`<li><img src="`)
		b.WriteString(escapedURL)
		b.WriteString(`" /></li>`)
	}
	b.WriteString(`</ul></div></body></html>`)
	return b.String()
}

// hasPicturePageInfoList 判断 script 中是否包含 picture_page_info_list（图集特征）
func hasPicturePageInfoList(doc *goquery.Document) bool {
	found := false
	doc.Find("script").EachWithBreak(func(i int, s *goquery.Selection) bool {
		if strings.Contains(s.Text(), "picture_page_info_list") {
			found = true
			return false
		}
		return true
	})
	return found
}

// parseAlbumTopLevelImageURLs 从 picture_page_info_list 中提取“顶层图片项”的 cdn_url（去重）
// 避免误抓 watermark/share_cover 等嵌套 cdn_url。
func parseAlbumTopLevelImageURLs(doc *goquery.Document, baseURL string) []string {
	var urls []string
	seen := make(map[string]struct{})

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
		urls = append(urls, u)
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

	return urls
}

// escapeAttrKeepAmp 只转义会破坏属性边界的字符，保留 & 以避免把 URL 变成 &amp; 后无法匹配。
func escapeAttrKeepAmp(s string) string {
	s = strings.ReplaceAll(s, `"`, "&quot;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

