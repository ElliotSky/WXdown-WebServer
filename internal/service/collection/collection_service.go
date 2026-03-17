package collection

// 本文件基于原项目 WXdown (https://github.com/systemmin/wxdown) 的合集解析逻辑进行重构
// 原项目作者: systemmin (https://github.com/systemmin)
// 原项目许可证: Apache-2.0

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"wxdown-webserver-v3/pkg/downloader"
	"wxdown-webserver-v3/pkg/logger"
)

const (
	// CollectHomeUrl 首页合集 URL
	CollectHomeUrl = "https://mp.weixin.qq.com/mp/homepage"
	// CollectAlbumUrl 标签合集 URL
	CollectAlbumUrl = "https://mp.weixin.qq.com/mp/appmsgalbum"
	// TimeOut 请求超时时间
	TimeOut = 60 * time.Second
)

// CollectionResult 合集解析结果
type CollectionResult struct {
	Name string   // 合集名称
	URLs []string // 文章URL列表
}

// CollectionService 合集解析服务
type CollectionService struct {
	httpClient *downloader.HttpClient
}

// NewCollectionService 创建合集解析服务
func NewCollectionService() *CollectionService {
	return &CollectionService{
		httpClient: downloader.NewHttpClient(TimeOut),
	}
}

// ParseCollection 解析合集URL，返回文章URL列表和合集名称
func (s *CollectionService) ParseCollection(collectionURL string) ([]CollectionResult, error) {
	if strings.Contains(collectionURL, "appmsgalbum") {
		// 标签合集
		result, err := s.parseAlbum(collectionURL)
		if err != nil {
			return nil, fmt.Errorf("解析标签合集失败: %w", err)
		}
		return []CollectionResult{result}, nil
	} else if strings.Contains(collectionURL, "homepage") {
		// 首页合集
		results, err := s.parseHome(collectionURL)
		if err != nil {
			return nil, fmt.Errorf("解析首页合集失败: %w", err)
		}
		return results, nil
	}
	return nil, fmt.Errorf("不支持的合集URL类型")
}

// parseAlbum 解析标签合集（appmsgalbum）
func (s *CollectionService) parseAlbum(urlStr string) (CollectionResult, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return CollectionResult{}, fmt.Errorf("解析URL失败: %w", err)
	}
	params := parsedURL.Query()

	biz := params.Get("__biz")
	albumId := params.Get("album_id")

	// 1. 解析首页
	urls, title := s.parseAlbumPage(urlStr)
	title = sanitizeFilename(title)

	// 2. 获取下页需要的参数
	if len(urls) == 0 {
		return CollectionResult{Name: title, URLs: urls}, nil
	}

	lastURL := urls[len(urls)-1]
	lastParsedURL, err := url.Parse(lastURL)
	if err != nil {
		logger.L().Warn("collection_last_article_url_parse_failed", "err", err)
		return CollectionResult{Name: title, URLs: urls}, nil
	}
	lastParams := lastParsedURL.Query()

	mid := lastParams.Get("mid")
	idx := lastParams.Get("idx")

	logger.L().Debug("collection_pagination_begin", "biz", biz, "album_id", albumId, "mid", mid, "idx", idx)

	// 3. 分页加载
	continueFlag := "1"
	for continueFlag == "1" {
		result := s.listPageAlbum(biz, albumId, mid, idx)
		if result == nil {
			break
		}

		resp, ok := result["getalbum_resp"].(map[string]interface{})
		if !ok {
			break
		}

		continueFlag = resp["continue_flag"].(string)

		// 解析文章列表
		var pageURLs []string
		articleList, ok := resp["article_list"].([]interface{})
		if ok {
			// 数组格式
			for _, article := range articleList {
				articleMap := article.(map[string]interface{})
				mid = articleMap["msgid"].(string)
				idx = articleMap["itemidx"].(string)
				articleURL := articleMap["url"].(string)
				pageURLs = append(pageURLs, articleURL)
			}
		} else {
			// 单个对象格式
			articleMap, ok := resp["article_list"].(map[string]interface{})
			if ok {
				mid = articleMap["msgid"].(string)
				idx = articleMap["itemidx"].(string)
				articleURL := articleMap["url"].(string)
				pageURLs = append(pageURLs, articleURL)
			}
		}

		urls = append(urls, pageURLs...)

		if continueFlag == "0" {
			break
		}
	}

	logger.L().Info("collection_parsed", "title", title, "count", len(urls))
	return CollectionResult{Name: title, URLs: filterURLs(urls)}, nil
}

// parseAlbumPage 解析合集页面DOM
func (s *CollectionService) parseAlbumPage(httpUrl string) ([]string, string) {
	logger.L().Debug("collection_page_parse_begin", "url", httpUrl)

	response, err := s.httpClient.Request("GET", httpUrl, nil, nil)
	if err != nil {
		logger.L().Warn("collection_page_request_failed", "err", err)
		return nil, ""
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(response))
	if err != nil {
		logger.L().Warn("collection_page_html_parse_failed", "err", err)
		return nil, ""
	}

	// 视频合集标识
	flagVideo := false

	text := doc.Find("#js_tag_name").Text()
	authorName := doc.Find(".album__author-name").First().Text()
	if len(authorName) == 0 {
		authorName = doc.Find(".video-album_account-name").First().Text()
		if len(authorName) > 0 {
			flagVideo = true
		}
	}
	title := fmt.Sprintf("%s_%s", authorName, text)
	var urls []string

	logger.L().Debug("collection_dom_article_urls_parse")
	doc.Find(".js_album_list li").Each(func(i int, selection *goquery.Selection) {
		attr, exists := selection.Attr("data-link")
		if exists {
			urls = append(urls, attr)
		} else {
			// 标签合集下载异常列表取值 data-url 而非 data-link
			attr, exists = selection.Attr("data-url")
			if exists {
				urls = append(urls, attr)
			}
		}
	})

	// 正则匹配，解析视频合集
	if flagVideo {
		logger.L().Debug("collection_video_urls_parse")
		compile := regexp.MustCompile(`https?://[^'\s"]+`)
		doc.Find("script").Each(func(i int, child *goquery.Selection) {
			script := child.Text()
			if strings.Contains(script, "videoList") {
				findString := compile.FindAllString(script, -1)
				for _, s := range findString {
					if strings.Contains(s, "__biz") {
						attr := strings.ReplaceAll(s, "&amp;amp;", "&")
						urls = append(urls, attr)
						logger.L().Debug("collection_video_article_found", "url", attr)
					}
				}
			}
		})
	}

	return urls, title
}

// listPageAlbum 分页加载标签合集
func (s *CollectionService) listPageAlbum(biz, albumId, mid, idx string) map[string]interface{} {
	params := make(map[string]string)
	params["__biz"] = biz
	params["action"] = "getalbum"
	params["album_id"] = albumId
	params["count"] = "10"
	params["begin_msgid"] = mid
	params["begin_itemidx"] = idx
	params["devicetype"] = "Windows;10;x64"
	params["clientversion"] = "63090a13"
	params["x5"] = "0"
	params["f"] = "json"

	httpUrl := buildURL(CollectAlbumUrl, params)
	logger.L().Debug("collection_page_request", "url", httpUrl)

	response, err := s.httpClient.Request("GET", httpUrl, nil, nil)
	if err != nil {
		logger.L().Warn("collection_page_request_failed", "err", err)
		return nil
	}

	result := make(map[string]interface{})
	err = json.Unmarshal(response, &result)
	if err != nil {
		logger.L().Warn("collection_json_unmarshal_failed", "err", err)
		return nil
	}

	return result
}

// parseHome 解析首页合集（homepage）
func (s *CollectionService) parseHome(urlStr string) ([]CollectionResult, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("解析URL失败: %w", err)
	}
	params := parsedURL.Query()

	biz := params.Get("__biz")
	sessionUs := params.Get("session_us")
	hid := params.Get("hid")
	sn := params.Get("sn")

	// 1. 解析首页
	album, title := s.parseHomePage(urlStr)
	var category []string
	var categoryList []string

	// tab 二级分类
	cateList, ok := album["cate_list"].([]interface{})
	if !ok || len(cateList) == 0 {
		// 首页合集无分类问题
		category = append(category, "default")
	} else {
		for _, key := range cateList {
			item := key.(map[string]interface{})
			cname := item["cname"].(string)
			category = append(category, cname)
			appmsgList := item["appmsg_list"].([]interface{})
			for _, app := range appmsgList {
				appMsg := app.(map[string]interface{})
				url := appMsg["link"].(string)
				categoryList = append(categoryList, url)
			}
		}
	}

	var results []CollectionResult

	// 2. 开始分页加载数据
	begin := 0   // 开始数组长度
	hasMore := 1 // 0结束 1继续

	for i, name := range category {
		logger.L().Debug("collection_category_begin", "index", i, "name", name)

		// 公众号-集合-分类
		jsName := fmt.Sprintf("%s_%s", title, name)
		collect := CollectionResult{Name: jsName}

		// 默认分类
		if i == 0 {
			begin += len(categoryList)
			collect.URLs = append(collect.URLs, categoryList...)
		}

		logger.L().Debug("collection_category_begin_offset", "begin", begin)

		for {
			// 分页加载
			result := s.listPageHome(biz, strconv.Itoa(i), sn, sessionUs, hid, begin)
			if result != nil {
				articleList := result["appmsg_list"].([]interface{}) // 文章列表
				hasMore = int(result["has_more"].(float64))          // 结束标识 0结束 1继续
				for _, article := range articleList {
					articleMap, ok := article.(map[string]interface{})
					if !ok {
						logger.L().Warn("collection_article_format_invalid")
						continue
					}
					collect.URLs = append(collect.URLs, articleMap["link"].(string))
				}
				// 增加分页数
				begin += len(articleList)
			}
			if hasMore == 0 {
				begin = 0 // 重置开始下标
				logger.L().Info("collection_category_done", "name", name, "count", len(collect.URLs))
				break
			}
		}

		results = append(results, CollectionResult{
			Name: collect.Name,
			URLs: filterURLs(collect.URLs),
		})
	}

	return results, nil
}

// parseHomePage 解析首页第一页内容
func (s *CollectionService) parseHomePage(httpUrl string) (map[string]interface{}, string) {
	response, err := s.httpClient.Request("GET", httpUrl, nil, nil)
	if err != nil {
		logger.L().Warn("collection_home_request_failed", "err", err)
		return nil, ""
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(response))
	if err != nil {
		logger.L().Warn("collection_home_html_parse_failed", "err", err)
		return nil, ""
	}

	collectionName := doc.Find("h2").Text() // 集合名称
	var authorName string                   // 公众号名称
	var list string                         // 文章列表
	var scripts []string                    // JavaScript 名称

	doc.Find("script").Each(func(i int, child *goquery.Selection) {
		scripts = append(scripts, child.Text())
	})

	// 拆分行数组
	rowsArrays := strings.Split(strings.Join(scripts, "\n"), "\n")
	for _, text := range rowsArrays {
		if strings.Contains(text, "html(false)") && strings.Contains(text, "nickname") {
			parts := strings.Split(text, "\"")
			if len(parts) > 1 {
				authorName = parts[1]
			}
			continue
		}
		if strings.Contains(text, "cgiData.appmsg_list =") {
			start := len("cgiData.appmsg_list =")
			end := len(text) - len(".appmsg_list;")
			if end > start {
				list = text[start:end]
			}
			break
		}
	}

	dataMap := make(map[string]interface{})
	err = json.Unmarshal([]byte(list), &dataMap)
	if err != nil {
		logger.L().Warn("collection_home_list_parse_failed", "err", err)
	}

	title := fmt.Sprintf("%s_%s", authorName, collectionName)
	return dataMap, title
}

// listPageHome 分页加载首页合集
func (s *CollectionService) listPageHome(biz, cid, sn, sessionUs, hid string, begin int) map[string]interface{} {
	f := rand.Float64()
	params := make(map[string]string)
	params["r"] = strconv.FormatFloat(f, 'f', -1, 64) // 随机数
	params["cid"] = cid                                // 分类 id
	params["scene"] = "18"                            // 场景值
	params["version"] = "63090a13"                    // 客户端版本
	params["__biz"] = biz                             // 公众号 id
	params["begin"] = strconv.Itoa(begin)             // 开始下标
	params["f"] = "json"                              // 返回数据格式
	params["sn"] = sn                                 // 签名或随机字符
	params["session_us"] = sessionUs                  // 公众原始 id
	params["action"] = "appmsg_list"                  // 操作 获取消息列表
	params["hid"] = hid                               //
	params["devicetype"] = "Windows+10+x64"           // 设备类型
	params["ascene"] = "0"
	params["lang"] = "zh_CN" // 语言
	params["count"] = "5"    // 数量

	httpUrl := buildURL(CollectHomeUrl, params)

	response, err := s.httpClient.Request("POST", httpUrl, nil, nil)
	if err != nil {
		logger.L().Warn("collection_home_page_request_failed", "err", err)
		return nil
	}

	result := make(map[string]interface{})
	err = json.Unmarshal(response, &result)
	if err != nil {
		logger.L().Warn("collection_home_json_unmarshal_failed", "err", err)
		return nil
	}

	return result
}

// buildURL 构建URL
func buildURL(baseURL string, params map[string]string) string {
	var parts []string
	for k, v := range params {
		parts = append(parts, fmt.Sprintf("%s=%s", k, v))
	}
	return baseURL + "?" + strings.Join(parts, "&")
}

// sanitizeFilename 清理文件名
func sanitizeFilename(filename string) string {
	invalidChars := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|", "\r", "\n"}
	result := filename
	for _, char := range invalidChars {
		result = strings.ReplaceAll(result, char, "")
	}
	// 移除表情符号
	emojiRegex := regexp.MustCompile("[\U0001F600-\U0001F64F\U0001F300-\U0001F5FF\U0001F680-\U0001F6FF\u2600-\u26FF\u2700-\u27BF\U0001F900-\U0001F9FF\U0001FA70-\U0001FAFF]")
	result = emojiRegex.ReplaceAllString(result, "")
	return strings.TrimSpace(result)
}

// filterURLs 过滤URL列表
func filterURLs(urls []string) []string {
	var res []string
	seen := make(map[string]bool)
	for _, u := range urls {
		if len(u) > 0 && strings.Contains(u, "mp.weixin.qq.com") {
			// 处理特殊字符
			if strings.Contains(u, "&amp;") {
				u = strings.ReplaceAll(u, "&amp;", "&")
			}
			// 去重
			if !seen[u] {
				seen[u] = true
				res = append(res, u)
			}
		}
	}
	return res
}

