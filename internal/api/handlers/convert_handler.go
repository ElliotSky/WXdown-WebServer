package handlers

import (
	"context"
	"net/http"
	"strconv"
	"wxdown-webserver-v3/internal/api/middleware"
	"wxdown-webserver-v3/internal/api/response"
	"wxdown-webserver-v3/internal/service/download"

	"github.com/gin-gonic/gin"
)

// ConvertHandler 转换处理器
type ConvertHandler struct {
	converterService *download.ConverterService
}

// NewConvertHandler 创建转换处理器
func NewConvertHandler(converterService *download.ConverterService) *ConvertHandler {
	return &ConvertHandler{
		converterService: converterService,
	}
}

// ConvertRequest 转换请求
type ConvertRequest struct {
	Type string `json:"type" binding:"required"` // pdf 或 word
}

// ConvertArticle 转换文章格式
func (h *ConvertHandler) ConvertArticle(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的文章ID",
		})
		return
	}

	var req ConvertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误", "convert_bad_request", err, "user_id", userID, "article_id", id)
		return
	}

	if req.Type != "pdf" && req.Type != "word" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "不支持的转换类型，支持: pdf, word",
		})
		return
	}

	// 异步执行转换（使用独立 context，不受 HTTP 请求生命周期影响）
	go func() {
		if err := h.converterService.ConvertArticle(context.Background(), userID, uint(id), req.Type); err != nil {
			// 错误已在任务中记录
			return
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "转换任务已创建",
	})
}

