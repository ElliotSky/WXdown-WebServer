package converter

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"wxdown-webserver-v3/pkg/logger"
)

// ToWord HTML转Word
// inputPath 输入HTML文件路径
// outputPath 输出Word文件路径
// pandocPath pandoc可执行文件路径（留空使用系统PATH）
// options 额外选项
func ToWord(inputPath, outputPath, pandocPath string, options []string) error {
	// 解析 pandoc 可执行文件路径
	// 配置中允许两种形式：
	// 1) 目录路径: /usr/bin  -> /usr/bin/pandoc
	// 2) 完整可执行文件路径: /usr/bin/pandoc
	// 为空时则直接使用系统 PATH 中的 pandoc
	cmdPath := "pandoc"
	if pandocPath != "" {
		// 如果配置的是存在的目录，则拼接 pandoc
		if fi, err := os.Stat(pandocPath); err == nil && fi.IsDir() {
			cmdPath = filepath.Join(pandocPath, "pandoc")
		} else {
			// 否则按完整可执行路径使用（可能是 /usr/bin/pandoc 或其它别名）
			cmdPath = pandocPath
		}
	}

	// 构建参数
	args := []string{
		inputPath,
		"-o", outputPath,
	}

	// 添加图片资源路径（从images目录检索）
	imagesDir := filepath.Join(filepath.Dir(outputPath), "..", "images")
	args = append(args, fmt.Sprintf("--resource-path=%s", imagesDir))

	// 添加自定义选项
	if len(options) > 0 {
		args = append(args, options...)
	}

	// 执行命令（5分钟超时）
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cmdExec := exec.CommandContext(ctx, cmdPath, args...)
	err := cmdExec.Run()

	if err != nil {
		return fmt.Errorf("Word转换失败: %w", err)
	}

	// 检查Word文件是否成功生成
	if _, err := os.Stat(outputPath); err != nil {
		return fmt.Errorf("Word转换失败：文件未生成 - %w", err)
	}

	logger.L().Info("word_convert_success", "output_path", outputPath)
	return nil
}

