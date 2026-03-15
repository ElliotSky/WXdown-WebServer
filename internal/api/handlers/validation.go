package handlers

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	MaxURLLength      = 2048
	MaxBatchURLs      = 250
	MaxFolderLength   = 255
	WeChatDomain      = "mp.weixin.qq.com"
)

// ValidateURL 验证URL格式和内容
func ValidateURL(urlStr string) error {
	if len(urlStr) > MaxURLLength {
		return fmt.Errorf("URL长度超过限制（最大%d字符）", MaxURLLength)
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("无效的URL格式: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL必须使用http或https协议")
	}

	// 验证是否为微信公众号文章URL或合集URL
	if !strings.Contains(parsedURL.Host, WeChatDomain) {
		return fmt.Errorf("仅支持微信公众号文章URL或合集URL（%s）", WeChatDomain)
	}

	// 检查是否为合集URL
	if strings.Contains(urlStr, "appmsgalbum") || strings.Contains(urlStr, "homepage") {
		// 合集URL需要包含必要的参数
		if strings.Contains(urlStr, "appmsgalbum") {
			if !strings.Contains(urlStr, "__biz") || !strings.Contains(urlStr, "album_id") {
				return fmt.Errorf("标签合集URL必须包含__biz和album_id参数")
			}
		} else if strings.Contains(urlStr, "homepage") {
			if !strings.Contains(urlStr, "__biz") {
				return fmt.Errorf("首页合集URL必须包含__biz参数")
			}
		}
	}

	return nil
}

// ValidateFolder 验证文件夹名称，防止路径遍历攻击
func ValidateFolder(folder string) error {
	if len(folder) > MaxFolderLength {
		return fmt.Errorf("文件夹名称长度超过限制（最大%d字符）", MaxFolderLength)
	}

	// 检查路径遍历攻击
	if strings.Contains(folder, "..") {
		return fmt.Errorf("文件夹名称不能包含路径遍历字符（..）")
	}

	// 检查其他危险字符
	dangerousChars := []string{"/", "\\", "\x00"}
	for _, char := range dangerousChars {
		if strings.Contains(folder, char) {
			return fmt.Errorf("文件夹名称包含非法字符")
		}
	}

	return nil
}

// ValidateBatchURLs 验证批量URL列表
func ValidateBatchURLs(urls []string) error {
	if len(urls) == 0 {
		return fmt.Errorf("URL列表不能为空")
	}

	if len(urls) > MaxBatchURLs {
		return fmt.Errorf("批量下载数量超过限制（最多%d个）", MaxBatchURLs)
	}

	for i, urlStr := range urls {
		if err := ValidateURL(urlStr); err != nil {
			return fmt.Errorf("第%d个URL无效: %w", i+1, err)
		}
	}

	return nil
}

