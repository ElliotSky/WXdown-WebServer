package converter

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"wxdown-webserver-v3/pkg/logger"
)

// ToPDF HTML转PDF
// outputPath 输出PDF文件路径
// htmlURL HTML文件的HTTP访问URL（wkhtmltopdf通过URL访问）
// wkhtmltopdfPath wkhtmltopdf可执行文件路径（留空使用系统PATH）
func ToPDF(outputPath, htmlURL, wkhtmltopdfPath string, options []string) error {
	var cmd string

	// 确定wkhtmltopdf命令路径
	if len(wkhtmltopdfPath) > 0 {
		if !strings.HasSuffix(wkhtmltopdfPath, string(os.PathSeparator)) {
			wkhtmltopdfPath = wkhtmltopdfPath + string(os.PathSeparator)
		}
		cmd = filepath.Join(wkhtmltopdfPath, "wkhtmltopdf")
		// 检查文件是否存在
		if _, err := os.Stat(cmd); os.IsNotExist(err) {
			logger.L().Warn("wkhtmltopdf_not_found_in_config_path", "path", cmd)
			cmd = "wkhtmltopdf"
		}
	} else {
		cmd = "wkhtmltopdf"
	}

	// 构建参数
	// 注意：使用长参数格式以确保兼容性
	// --disable-javascript: 禁用 JavaScript，加快转换速度并避免渲染问题
	// --load-error-handling ignore: 忽略加载错误
	// --load-media-error-handling ignore: 忽略媒体加载错误
	// --quiet: 减少输出
	// --page-size A4: 使用 A4 页面大小
	// --encoding UTF-8: 使用 UTF-8 编码
	args := []string{
		"--disable-javascript",
		"--load-error-handling", "ignore",
		"--load-media-error-handling", "ignore",
		"--quiet",
		"--page-size", "A4",
		"--encoding", "UTF-8",
		"--margin-top", "10mm",
		"--margin-bottom", "10mm",
		"--margin-left", "10mm",
		"--margin-right", "10mm",
	}

	// 添加自定义选项
	if len(options) > 0 {
		args = append(args, options...)
	}

	// 添加URL和输出路径
	args = append(args, htmlURL, outputPath)

	// 执行命令（5分钟超时）
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cmdExec := exec.CommandContext(ctx, cmd, args...)
	
	// 捕获标准错误输出，用于调试
	var stderr strings.Builder
	cmdExec.Stderr = &stderr
	
	err := cmdExec.Run()

	// 即使命令返回错误，也检查PDF文件是否成功生成
	// wkhtmltopdf可能会因为某些资源加载失败而返回错误，但PDF可能已经生成
	if err != nil {
		if _, statErr := os.Stat(outputPath); statErr == nil {
			// PDF文件存在，说明转换成功（即使有资源加载错误）
			logger.L().Warn("pdf_convert_completed_with_warnings", "output_path", outputPath)
			return nil
		}
		// PDF文件不存在，说明转换失败
		errMsg := stderr.String()
		if errMsg != "" {
			return fmt.Errorf("PDF转换失败: %w (stderr: %s)", err, errMsg)
		}
		return fmt.Errorf("PDF转换失败: %w", err)
	}

	// 检查PDF文件是否成功生成
	if _, err := os.Stat(outputPath); err != nil {
		return fmt.Errorf("PDF转换失败：文件未生成 - %w", err)
	}

	logger.L().Info("pdf_convert_success", "output_path", outputPath)
	return nil
}

