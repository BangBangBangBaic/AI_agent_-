package AI_tool

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

const workspaceDir = "./workspace"

type ToolHandler func(args map[string]string) string

func init() {
	os.Mkdir(workspaceDir, 0766)
}

// AI写文件
func WriteFile(fileName string, content string) string {
	path := filepath.Join(workspaceDir, fileName)
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		slog.Error("读写文件失败：", slog.String("error", err.Error()))
		return fmt.Sprintf("读取文件失败: %v", err)
	}
	return "成功写入文件，请检查是否正确"
}

// AI读文件
func ReadFile(fileName string) string {
	path := filepath.Join(workspaceDir, fileName)
	data, err := os.ReadFile(path)
	if err != nil {
		slog.Error("读取文件失败：", slog.String("error", err.Error()))
		return "读取文件失败，重新读取"
	}
	return string(data)
}
