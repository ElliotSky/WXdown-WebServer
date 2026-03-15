package downloader

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// HttpClient HTTP客户端封装
type HttpClient struct {
	client *http.Client
}

// NewHttpClient 创建新的HTTP客户端
func NewHttpClient(timeout time.Duration) *HttpClient {
	return &HttpClient{
		client: &http.Client{
			Timeout: timeout,
			// 允许重定向（微信公众号可能会重定向）
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// 最多允许10次重定向
				if len(via) >= 10 {
					return fmt.Errorf("stopped after 10 redirects")
				}
				return nil
			},
		},
	}
}

// Request 执行HTTP请求
func (hc *HttpClient) Request(method, url string, headers map[string]string, body []byte) ([]byte, error) {
	var req *http.Request
	var err error
	
	if body != nil {
		req, err = http.NewRequest(method, url, bytes.NewBuffer(body))
	} else {
		req, err = http.NewRequest(method, url, nil)
	}
	if err != nil {
		return nil, err
	}

	// 设置默认User-Agent（与旧版保持一致，只设置User-Agent，不添加其他请求头）
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	
	// 添加自定义请求头（会覆盖默认值）
	if headers != nil {
		for key, value := range headers {
			req.Header.Set(key, value)
		}
	}

	// 执行请求
	resp, err := hc.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应体（支持gzip压缩，Go的http.Client会自动处理）
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 检查响应状态码
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP request failed with status code %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// DownloadFile 下载文件到指定路径
func (hc *HttpClient) DownloadFile(url, filePath string, headers map[string]string) error {
	data, err := hc.Request("GET", url, headers, nil)
	if err != nil {
		return err
	}

	// 创建目录
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

