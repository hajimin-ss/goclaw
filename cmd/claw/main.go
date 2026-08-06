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

	ReadFileTool := tools.NewReadFileTool(workDir)
	registry := tools.NewRegistry()
	registry.Register(ReadFileTool)

	eng := engine.NewAgentEngine(llmProvider, registry, workDir, true)

	prompt := "请调用工具读取一下当前工作区目录下 hello.txt 文件的内容，它是中文内容，并用一句话向我总结它说了什么"
	err := eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("引擎运行崩溃: %v", err)
	}

}
