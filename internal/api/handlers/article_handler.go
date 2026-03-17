package handlers

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"wxdown-webserver-v3/internal/api/middleware"
	"wxdown-webserver-v3/internal/api/response"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/pkg/logger"

	"github.com/gin-gonic/gin"
)

// ArticleHandler 文章处理器
type ArticleHandler struct {
	articleRepo *repository.ArticleRepository
}

// NewArticleHandler 创建文章处理器
func NewArticleHandler(articleRepo *repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{
		articleRepo: articleRepo,
	}
}

// GetArticles 获取文章列表
func (h *ArticleHandler) GetArticles(c *gin.Context) {
	userID := middleware.GetUserID(c)

	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	folder := c.Query("folder")
	keyword := c.Query("keyword")
	archived, err := strconv.ParseBool(c.DefaultQuery("archived", "false"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "archived 参数无效",
		})
		return
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	articles, total, err := h.articleRepo.GetByUserID(userID, page, pageSize, folder, keyword, archived)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "获取文章列表失败", "article_list_failed", err, "user_id", userID, "page", page, "page_size", pageSize)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"list":      articles,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetArticle 获取文章详情
func (h *ArticleHandler) GetArticle(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的文章ID",
		})
		return
	}

	article, err := h.articleRepo.GetByID(userID, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "文章不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": article,
	})
}

// DeleteArticle 删除文章
func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}

	userID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		l.Warn("article_delete_bad_id", "user_id", userID, "id", c.Param("id"), "err", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的文章ID",
		})
		return
	}

	l.Info("article_delete_begin", "user_id", userID, "article_id", id)

	// 先获取文章信息，用于删除本地文件
	article, err := h.articleRepo.GetByID(userID, uint(id))
	if err != nil {
		l.Warn("article_delete_not_found", "user_id", userID, "article_id", id, "err", err)
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "文章不存在",
		})
		return
	}

	// 删除本地 HTML / PDF / Word 文件（如果存在）
	htmlPath := article.LocalPath
	if htmlPath != "" {
		if err := os.Remove(htmlPath); err != nil && !os.IsNotExist(err) {
			l.Debug("article_delete_file_failed", "user_id", userID, "article_id", id, "type", "html", "path", htmlPath, "err", err)
		}
	}

	// 计算同名 PDF / Word 文件路径（与 ConverterService 保持一致）
	htmlDir := filepath.Dir(htmlPath)
	baseName := filepath.Base(htmlPath)
	baseNameWithoutExt := baseName[:len(baseName)-len(filepath.Ext(baseName))]

	// PDF 文件
	pdfPath := filepath.Join(htmlDir, "..", "pdf", baseNameWithoutExt+".pdf")
	if _, err := os.Stat(pdfPath); err == nil {
		if err := os.Remove(pdfPath); err != nil && !os.IsNotExist(err) {
			l.Debug("article_delete_file_failed", "user_id", userID, "article_id", id, "type", "pdf", "path", pdfPath, "err", err)
		}
	}

	// Word 文件
	wordPath := filepath.Join(htmlDir, "..", "word", baseNameWithoutExt+".docx")
	if _, err := os.Stat(wordPath); err == nil {
		if err := os.Remove(wordPath); err != nil && !os.IsNotExist(err) {
			l.Debug("article_delete_file_failed", "user_id", userID, "article_id", id, "type", "word", "path", wordPath, "err", err)
		}
	}
	
	if err := h.articleRepo.Delete(userID, uint(id)); err != nil {
		l.Error("article_delete_db_failed", "user_id", userID, "article_id", id, "err", err)
		response.Error(c, http.StatusInternalServerError, "删除文章失败", "article_delete_db_failed", err, "user_id", userID, "article_id", id)
		return
	}

	// 如果该用户在该公众号文件夹下已无其他文章，则删除整个公众号文件夹（含图片等资源）
	folder := article.Folder
	if folder != "" {
		hasArticles, err := h.articleRepo.HasArticlesInFolder(userID, folder)
		if err != nil {
			l.Debug("article_delete_folder_check_failed", "user_id", userID, "folder", folder, "err", err)
		} else if !hasArticles {
			// 公众号文件夹路径：.../<username>/<folder>
			// 当前 htmlDir 为 .../<username>/<folder>/html
			articleRoot := filepath.Dir(htmlDir) // 去掉 html
			if articleRoot != "" {
				if err := os.RemoveAll(articleRoot); err != nil {
					l.Debug("article_delete_folder_remove_failed", "user_id", userID, "folder", folder, "path", articleRoot, "err", err)
				}
			}
		}
	}

	l.Info("article_delete_success", "user_id", userID, "article_id", id)
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

// GetFolders 获取文件夹列表
func (h *ArticleHandler) GetFolders(c *gin.Context) {
	userID := middleware.GetUserID(c)
	archived, err := strconv.ParseBool(c.DefaultQuery("archived", "false"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "archived 参数无效",
		})
		return
	}

	folders, err := h.articleRepo.GetFolders(userID, archived)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "获取文件夹列表失败", "article_folders_failed", err, "user_id", userID, "archived", archived)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"folders": folders,
		},
	})
}

// ArchiveArticle 归档文章
func (h *ArticleHandler) ArchiveArticle(c *gin.Context) {
	h.updateArchiveStatus(c, true)
}

// UnarchiveArticle 取消归档文章
func (h *ArticleHandler) UnarchiveArticle(c *gin.Context) {
	h.updateArchiveStatus(c, false)
}

func (h *ArticleHandler) updateArchiveStatus(c *gin.Context, archived bool) {
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的文章ID",
		})
		return
	}

	if _, err := h.articleRepo.GetByID(userID, uint(id)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "文章不存在",
		})
		return
	}

	if err := h.articleRepo.UpdateArchiveStatus(userID, uint(id), archived); err != nil {
		response.Error(c, http.StatusInternalServerError, "更新文章归档状态失败", "article_archive_update_failed", err, "user_id", userID, "article_id", id, "archived", archived)
		return
	}

	message := "文章已归档"
	if !archived {
		message = "文章已恢复"
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": message,
	})
}

// PreviewArticle 预览文章HTML
func (h *ArticleHandler) PreviewArticle(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的文章ID",
		})
		return
	}

	article, err := h.articleRepo.GetByID(userID, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "文章不存在",
		})
		return
	}

	// 读取HTML文件
	htmlContent, err := os.ReadFile(article.LocalPath)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "读取HTML文件失败", "article_preview_read_failed", err, "user_id", userID, "article_id", id)
		return
	}

	// 预览时重写相对资源路径，确保在 /api/v1/articles/:id/preview 下可访问
	rewritten := rewritePreviewHTMLPaths(string(htmlContent), uint(id), c.Query("token"))

	// CSP：禁止脚本执行，允许本站和微信图床的图片/样式/媒体
	// 注意：iframe sandbox="" 会把 origin 设为 null，'self' 匹配不了 localhost，所以用显式 origin
	scheme := "http"
	host := c.Request.Host // 例如 localhost:8080
	origin := scheme + "://" + host
	c.Header("Content-Security-Policy",
		"default-src 'none'; "+
			"img-src "+origin+" data: blob: https://mmbiz.qpic.cn https://mmbiz.qlogo.cn; "+
			"style-src "+origin+" 'unsafe-inline'; "+
			"font-src "+origin+" data:; "+
			"media-src "+origin+" blob:;")

	// 设置Content-Type为HTML
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(rewritten))
}

// PreviewArticleAsset 提供文章预览所需的本地资源（images/audios/videos）
func (h *ArticleHandler) PreviewArticleAsset(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的文章ID"})
		return
	}

	article, err := h.articleRepo.GetByID(userID, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "文章不存在"})
		return
	}

	assetPath := strings.TrimPrefix(c.Param("filepath"), "/")
	if assetPath == "" || strings.Contains(assetPath, "..") {
		c.String(http.StatusBadRequest, "Invalid asset path")
		return
	}
	if !(strings.HasPrefix(assetPath, "images/") || strings.HasPrefix(assetPath, "audios/") || strings.HasPrefix(assetPath, "videos/")) {
		c.String(http.StatusBadRequest, "Unsupported asset type")
		return
	}

	articleRoot := filepath.Dir(filepath.Dir(article.LocalPath)) // .../<folder>/html/file.html -> .../<folder>
	directPath := filepath.Clean(filepath.Join(articleRoot, assetPath))
	if strings.HasPrefix(directPath, articleRoot+string(os.PathSeparator)) {
		if _, err := os.Stat(directPath); err == nil {
			c.File(directPath)
			return
		}
	}

	// 兼容历史下载：部分资源可能落在 images/... 的嵌套目录，按文件名兜底查找
	baseDir := filepath.Join(articleRoot, strings.Split(assetPath, "/")[0])
	fileName := filepath.Base(assetPath)
	if fallback, ok := findAssetByName(baseDir, fileName); ok {
		c.File(fallback)
		return
	}

	c.String(http.StatusNotFound, "Asset not found")
}

func rewritePreviewHTMLPaths(html string, articleID uint, token string) string {
	prefix := "/api/v1/articles/" + strconv.FormatUint(uint64(articleID), 10)

	// 重写本地资源路径
	html = strings.ReplaceAll(html, `src="../images/`, `src="`+prefix+`/assets/images/`)
	html = strings.ReplaceAll(html, `data-src="../images/`, `data-src="`+prefix+`/assets/images/`)
	html = strings.ReplaceAll(html, `src="../audios/`, `src="`+prefix+`/assets/audios/`)
	html = strings.ReplaceAll(html, `src="../videos/`, `src="`+prefix+`/assets/videos/`)

	// 全局 CSS 放在 data/css，映射到已有 /wx/css 静态路由
	html = strings.ReplaceAll(html, `href="../../css/`, `href="/wx/css/`)

	// 给本站资源追加 token
	html = appendTokenToPreviewAssets(html, token)

	// 清理脚本和外站 link
	html = sanitizePreviewHTML(html)

	// 把 data-src 转成 src，让图片不依赖 JS 懒加载就能显示
	dataSrcRe := regexp.MustCompile(`(<img\b[^>]*?)\bdata-src=`)
	html = dataSrcRe.ReplaceAllString(html, `${1}src=`)

	// 移除图片内联样式中的固定宽度，确保响应式缩放
	html = removeFixedWidthFromImages(html)

	// 注入样式：强制所有图片最大宽度不超过容器（677px），保持比例
	previewStyle := `<style>
		img { max-width: 100% !important; height: auto !important; width: auto !important; }
		body { max-width: 677px; margin: 0 auto; padding: 0 16px; }
	</style>`
	// 在 </head> 之前插入样式
	headCloseRe := regexp.MustCompile(`(?i)</head>`)
	if headCloseRe.MatchString(html) {
		html = headCloseRe.ReplaceAllString(html, previewStyle+`</head>`)
	} else {
		// 如果没有 </head>，在 <body> 之前插入
		bodyOpenRe := regexp.MustCompile(`(?i)<body`)
		if bodyOpenRe.MatchString(html) {
			html = bodyOpenRe.ReplaceAllString(html, previewStyle+`<body`)
		}
	}

	return html
}

func appendTokenToPreviewAssets(html, token string) string {
	if token == "" {
		return html
	}
	escapedToken := url.QueryEscape(token)
	re := regexp.MustCompile(`(src|data-src)=["'](/api/v1/articles/\d+/assets/[^"'?]+)["']`)
	return re.ReplaceAllString(html, `$1="$2?token=`+escapedToken+`"`)
}

func sanitizePreviewHTML(html string) string {
	// 预览只需要展示内容，不需要执行原页面脚本和外站资源。
	// 1. 移除 <script>...</script>、自闭合 <script ... /> 以及 <noscript>...</noscript>
	scriptTagRe := regexp.MustCompile(`(?is)<script\b[^>]*>[\s\S]*?</script\s*>`)
	html = scriptTagRe.ReplaceAllString(html, "")
	selfClosingRe := regexp.MustCompile(`(?i)<script\b[^>]*/\s*>`)
	html = selfClosingRe.ReplaceAllString(html, "")
	noscriptRe := regexp.MustCompile(`(?is)<noscript\b[^>]*>[\s\S]*?</noscript\s*>`)
	html = noscriptRe.ReplaceAllString(html, "")
	// 2. 移除预加载/预获取外站JS的 <link> 标签（modulepreload、preload、prefetch 指向 .js）
	linkJsRe := regexp.MustCompile(`(?i)<link\b[^>]*\brel=["'](?:modulepreload|preload|prefetch)["'][^>]*\.js["'][^>]*/?>`)
	html = linkJsRe.ReplaceAllString(html, "")
	// 兜底：href 在 rel 之前的变体
	linkJsRe2 := regexp.MustCompile(`(?i)<link\b[^>]*\.js["'][^>]*\brel=["'](?:modulepreload|preload|prefetch)["'][^>]*/?>`)
	html = linkJsRe2.ReplaceAllString(html, "")
	// 3. 移除指向外站的 <link>（//res.wx.qq.com 等非本站资源）
	linkExtRe := regexp.MustCompile(`(?i)<link\b[^>]*\bhref=["'](?:https?:)?//[^"']+["'][^>]*/?>`)
	html = linkExtRe.ReplaceAllString(html, "")
	return html
}

// removeFixedWidthFromImages 移除图片内联样式中的固定宽度，确保响应式缩放
func removeFixedWidthFromImages(html string) string {
	// 匹配 <img> 标签中的 style 属性，移除 width: XXXpx
	// 处理 style="width: 1080px;" 或 style="height: auto !important;width: 1080px;" 等情况
	imgStyleRe := regexp.MustCompile(`(<img\b[^>]*?\bstyle=["'])([^"']*?)(["'][^>]*?>)`)
	return imgStyleRe.ReplaceAllStringFunc(html, func(match string) string {
		parts := imgStyleRe.FindStringSubmatch(match)
		if len(parts) < 4 {
			return match
		}
		prefix := parts[1]  // <img ... style="
		styleValue := parts[2] // style 的值
		suffix := parts[3]  // " ...>

		// 移除 width: XXXpx 或 width:XXXpx（包括 !important）
		widthRe := regexp.MustCompile(`(?i)\s*width\s*:\s*\d+px\s*(!important)?\s*;?\s*`)
		styleValue = widthRe.ReplaceAllString(styleValue, "")

		// 清理多余的分号和空格
		styleValue = regexp.MustCompile(`\s*;\s*;+`).ReplaceAllString(styleValue, ";")
		styleValue = strings.Trim(styleValue, " ;")

		// 如果 style 属性为空，移除整个 style 属性
		if styleValue == "" {
			// 移除 style="..." 部分，保留其他属性
			// prefix 是 "<img ... style="，suffix 是 " ...>"
			// 需要移除 style=" 和 " 部分
			beforeStyle := strings.TrimSuffix(prefix, `style="`)
			afterStyle := strings.TrimPrefix(suffix, `"`)
			return beforeStyle + afterStyle
		}

		return prefix + styleValue + suffix
	})
}

func findAssetByName(rootDir, fileName string) (string, bool) {
	var found string
	_ = filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if filepath.Base(path) == fileName {
			found = path
			return filepath.SkipDir
		}
		return nil
	})
	return found, found != ""
}

