package main

import (
	"context"
	"log"
	"os"

	"github.com/hajimin-ss/internal/engine"
	"github.com/hajimin-ss/internal/provider"
	"github.com/hajimin-ss/internal/tools"
)

func main() {
	// 确保已设置 ZHIPU_API_KEY
	if os.Getenv("OPENAI_KEY") == "" {
		log.Fatal("请先导出 OPENAI_KEY 环境变量")
	}

	workDir, _ := os.Getwd()

	// 1. 初始化真实的 Provider大脑 (指向智谱 GLM-4.5)
	// 这里你可以任意切换 NewZhipuClaudeProvider 或 NewZhipuOpenAIProvider，效果完全一致！
	llmProvider := provider.NewOpenAIProvider("gpt-5.4")

	registry := tools.NewRegistry()

	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))

	registry.Register(tools.NewEditFileTool(workDir))

	// 实例化核心引擎，关闭慢思考阶段，享受 YOLO 急速模式
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, false)

	// 发起一个需要连贯物理动作的任务
	prompt := `
    我当前目录下有一个 test.go 文件。
    请帮我把里面 "TODO: 增加鉴权逻辑" 下面的那个 if 语句，整个替换为：
    if user == nil {
        fmt.Println("Forbidden!")
        return
    }
    `

	err := eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("引擎运行崩溃: %v", err)
	}

}
